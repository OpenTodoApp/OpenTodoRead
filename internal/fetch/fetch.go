// Package fetch keeps sources up to date: it asks each feed when its time comes, politely (conditional requests,
// longer waits after failures), and stores what is new.
package fetch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Fetcher fetches sources.
type Fetcher struct {
	Store  *store.Store
	Client *outbound.Client
	Signer content.Signer
	Log    *slog.Logger
	Now    func() time.Time
	// Every is how often the fetcher looks for sources that are due.
	Every time.Duration
	// Parallel is how many sources are fetched at once.
	Parallel int
	// Added, when set, is called after a fetch kept new items, so that what reads them need not wait for its turn.
	Added func()
	// Spread, when set, is added to each wait, so that sources added or failing together are not fetched together
	// for ever (RandomSpread). Tests leave it out.
	Spread func(every time.Duration) time.Duration
	// LookWait is how long after a watched page changed it is asked for again; 0 is betweenLooks.
	LookWait time.Duration
	// Observe is told of every fetch; nil listens to nothing.
	Observe *observe.Observer
	wake    chan struct{}
	once    sync.Once
	// busy holds the sources being fetched now: the background round and a person's "Refresh" never fetch one twice.
	mu   sync.Mutex
	busy map[string]bool
	// Room says whether the disk has room for more of an archive; nil: it has.
	Room func() bool
	// ArchivePause is the time between two pages of a source's archive; 0 is archivePause.
	ArchivePause time.Duration
	archiveWake  chan struct{}
}

// RandomSpread is up to a tenth of every, at random.
func RandomSpread(every time.Duration) time.Duration {
	if every < 10 {
		return 0
	}
	return rand.N(every / 10) // #nosec G404 -- spreading fetches over time needs no secret
}

// errGone says that the source told us it is gone for good (410).
var errGone = errors.New("the server says this feed is gone for good (410)")

// LoginError says that a site wants a name and a password: it was given none, or (Refused) does not accept those it was
// given. Its text is also what a source that fails for it keeps as its error.
type LoginError struct {
	// URL is the address that asked, after redirects.
	URL     string
	Refused bool
}

func (e *LoginError) Error() string {
	if e.Refused {
		return LoginRefused
	}
	return LoginWanted
}

// The errors of a source that wants a name and a password.
const (
	LoginWanted  = "the site asks for a name and a password"
	LoginRefused = "the site does not accept the name and password"
)

// asksLogin is the LoginError of an answer, or nil.
func asksLogin(a *outbound.Answer, login *outbound.Login) error {
	if !a.WantsLogin() {
		return nil
	}
	return &LoginError{URL: a.URL.String(), Refused: login.For(a.URL)}
}

const accept = "application/rss+xml, application/atom+xml, application/feed+json, application/xml;q=0.9, text/xml;q=0.9, text/html;q=0.5, */*;q=0.1"

// MaxWait is the longest wait between two fetches of a failing source.
const MaxWait = 24 * time.Hour

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// aboutLimit is how much of a source's description is read at most.
const aboutLimit = 4000

// Keep keeps the items of a feed that was just read, and what the feed shows of itself.
func (f *Fetcher) Keep(ctx context.Context, sourceID string, parsed *feed.Feed, base *url.URL) (int, error) {
	signer := f.Signer
	if login, err := f.Store.SourceLogin(sourceID); err != nil {
		return 0, err
	} else if login != nil {
		signer = signer.Of(sourceID)
	}
	face := ""
	if parsed.Picture != "" {
		face = signer.ImagePath(parsed.Picture)
	}
	if err := f.Store.SetFace(ctx, sourceID, face, content.Shorten(content.Text(parsed.Description, aboutLimit), 600)); err != nil {
		return 0, err
	}
	items := newItems(parsed, base, signer)
	slices.Reverse(items) // the newest comes first in a feed or a page, and of those without a date the last stored is the newest
	added, err := f.Store.AddItems(ctx, sourceID, items, f.Now())
	f.Observe.Added(added)
	if added > 0 && err == nil && f.Added != nil {
		f.Added()
	}
	return added, err
}

// newItems are the items of a feed as they are stored: their markup cleaned, addresses read against base.
func newItems(parsed *feed.Feed, base *url.URL, signer content.Signer) []store.NewItem {
	items := make([]store.NewItem, 0, len(parsed.Items))
	for _, it := range parsed.Items {
		u, _ := url.Parse(firstNonEmpty(it.Base, it.URL))
		if u == nil || !u.IsAbs() {
			u = base
		}
		safe, text := content.Clean(it.Content, u, signer)
		picture := content.Picture(safe)
		if it.Picture != "" {
			picture = signer.ImagePath(it.Picture)
		}
		items = append(items, store.NewItem{GUID: it.GUID, URL: it.URL, Title: it.Title, Author: it.Author, Content: safe,
			Summary: content.Shorten(text, 280), Text: text, Published: it.Published, EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType, Seconds: it.Seconds,
			TranscriptURL: it.TranscriptURL, Picture: picture})
	}
	return items
}

// undatedAtFirst is how many articles without a date a page brings when it is followed: it may list all it ever
// published, and none of that is new.
const undatedAtFirst = 10

// KeepPage keeps the articles of a page without a feed: those whose address was not on it before. The page's order
// tells the newest of those without a date.
func (f *Fetcher) KeepPage(ctx context.Context, sourceID string, parsed *feed.Feed, base *url.URL) (int, error) {
	seen, err := f.Store.PageLinks(ctx, sourceID)
	if err != nil {
		return 0, err
	}
	fresh := *parsed
	fresh.Items = nil
	addresses := make([]string, 0, len(parsed.Items))
	undated := 0
	for _, it := range parsed.Items {
		addresses = append(addresses, it.URL)
		if seen[it.URL] {
			continue
		}
		if it.Published.IsZero() {
			if undated++; len(seen) == 0 && undated > undatedAtFirst {
				continue
			}
		}
		fresh.Items = append(fresh.Items, it)
	}
	added, err := f.Keep(ctx, sourceID, &fresh, base)
	if err != nil {
		return added, err
	}
	return added, f.Store.SeePageLinks(ctx, sourceID, addresses)
}

// readList reads the list the source follows on a page. When the page changed shape and the path selects nothing, or
// only links never seen, the list is looked for again: it is the one with most of the articles already seen. Without
// two of them it is not known to be the same, and the person is asked, unless the path still leads to a list of
// articles: then all of it is new, as after a long time without a fetch.
func (f *Fetcher) readList(ctx context.Context, src *store.Source, a *outbound.Answer) (*feed.Feed, error) {
	parsed, err := feed.ParsePage(a.Body, a.ContentType, a.URL, src.List)
	if err != nil && !errors.Is(err, feed.ErrNoList) {
		return nil, err
	}
	seen, err := f.Store.PageLinks(ctx, src.ID)
	if err != nil {
		return nil, err
	}
	known := func(f *feed.Feed) (n int) {
		for _, it := range f.Items {
			if seen[it.URL] {
				n++
			}
		}
		return n
	}
	if parsed != nil && (len(seen) == 0 || known(parsed) > 0) {
		return parsed, nil
	}
	lists, err := feed.Lists(a.Body, a.ContentType, a.URL)
	if err != nil {
		return nil, err
	}
	var best *feed.List
	most := 1
	for i, l := range lists {
		if n := known(l.Feed); n > most {
			best, most = &lists[i], n
		}
	}
	if best == nil {
		if slices.ContainsFunc(lists, func(l feed.List) bool { return l.Path == src.List }) {
			return parsed, nil
		}
		return nil, feed.ErrNoList
	}
	f.Log.Info("page changed shape", "source", src.URL, "was", src.List, "now", best.Path)
	src.List = best.Path
	return best.Feed, f.Store.MoveList(ctx, src.ID, best.Path)
}

// Try asks for a source with a login, and says what is wrong with it: nothing is kept.
func (f *Fetcher) Try(ctx context.Context, src store.Source, login *outbound.Login) error {
	a, err := f.Client.Get(ctx, outbound.Request{URL: src.URL, Accept: accept, Proxy: src.Proxy, Login: login, Limit: feedLimit})
	if err != nil {
		return err
	}
	if err := asksLogin(a, login); err != nil {
		return err
	}
	if a.Status != 200 {
		return fmt.Errorf("the server answered %d", a.Status)
	}
	return nil
}

// One fetches one source now and records what happened. When the source is being fetched already, it waits for
// nothing and records nothing. A fetch stopped by ctx records nothing either: it did not fail.
func (f *Fetcher) One(ctx context.Context, src store.Source) error {
	if !f.claim(src.ID) {
		return nil
	}
	defer f.release(src.ID)
	return f.one(ctx, src)
}

// one fetches a source that the caller claimed.
func (f *Fetcher) one(ctx context.Context, src store.Source) error {
	now := f.Now()
	src.LastFetch = now
	if every, err := f.Store.WantedEvery(ctx, src.ID); err == nil {
		src.Every = every
	} else if src.Every <= 0 {
		src.Every = store.DefaultEvery
	}
	var asked time.Duration
	var same bool
	err := observe.Safely(func() (err error) {
		asked, same, err = f.fetch(ctx, &src)
		return err
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	result := "ok"
	if err != nil {
		result = "error"
	} else if same {
		result = "not_modified"
	}
	f.Observe.Fetch(result, f.Now().Sub(now))
	var wait time.Duration
	switch {
	case errors.Is(err, errGone):
		src.Failures++
		wait = MaxWait
	case err != nil:
		src.Failures++
		wait = min(src.Every<<min(src.Failures, 8), MaxWait)
	default:
		src.Failures = 0
		wait = src.Every
	}
	// The server asked for a wait (429, 503): at least that, up to a day.
	wait = max(wait, min(asked, MaxWait))
	if f.Spread != nil {
		wait += f.Spread(wait)
	}
	src.LastError = ""
	if err != nil {
		src.LastError = err.Error()
	}
	src.NextFetch = now.Add(wait)
	if serr := f.Store.Fetched(ctx, &src); serr != nil {
		return serr
	}
	return err
}

func (f *Fetcher) claim(id string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.busy[id] {
		return false
	}
	if f.busy == nil {
		f.busy = map[string]bool{}
	}
	f.busy[id] = true
	return true
}

func (f *Fetcher) release(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.busy, id)
}

// fetch reads the source and keeps what is new. It returns how long the server asked to wait, if it did, and whether
// it said that nothing changed (304).
func (f *Fetcher) fetch(ctx context.Context, src *store.Source) (wait time.Duration, same bool, err error) {
	ctx, span := f.Observe.Trace(ctx, "fetch", observe.Client)
	defer func() { span.End(err) }()
	login, err := f.Store.SourceLogin(src.ID)
	if err != nil {
		return 0, false, err
	}
	if src.Watch != "" {
		return f.fetchWatched(ctx, src, login)
	}
	if chosen, err := f.chosen(ctx, src.URL, src.Proxy); chosen != nil || err != nil {
		if err != nil {
			return 0, false, err
		}
		src.Title = cmp.Or(chosen.Title, src.Title)
		_, err = f.Keep(ctx, src.ID, chosen, nil)
		return 0, false, err
	}
	a, wait, err := f.ask(ctx, src, login, accept, feedLimit)
	if err != nil || a.Status == 304 {
		return wait, err == nil, err
	}
	var parsed *feed.Feed
	if src.List == "" {
		if parsed, err = feed.Parse(a.Body, a.URL); err == nil && login == nil {
			f.posts(ctx, a.URL, parsed, src.Proxy)
		}
	} else {
		parsed, err = f.readList(ctx, src, a)
	}
	if err != nil {
		return 0, false, err
	}
	src.ETag, src.LastModified = a.ETag, a.LastModified
	if parsed.Title != "" {
		src.Title = parsed.Title
	}
	if parsed.SiteURL != "" {
		src.SiteURL = parsed.SiteURL
	}
	keep := f.Keep
	if src.List != "" {
		keep = f.KeepPage
	}
	added, err := keep(ctx, src.ID, parsed, a.URL)
	if err == nil && added > 0 {
		f.Log.Debug("fetched", "source", src.URL, "new", added)
	}
	return 0, false, err
}

// ask asks for the source's address, and follows it where it moved for good. The answer is 200 or 304 when err is nil; wait
// is how long the server asked to wait, if it did.
func (f *Fetcher) ask(ctx context.Context, src *store.Source, login *outbound.Login, accept string, limit int64) (a *outbound.Answer, wait time.Duration, err error) {
	a, err = f.Client.Get(ctx, outbound.Request{URL: src.URL, ETag: src.ETag, LastModified: src.LastModified, Accept: accept, Proxy: src.Proxy, Login: login, Limit: limit})
	if err != nil {
		return nil, 0, err
	}
	asks := asksLogin(a, login)
	if a.Moved && (a.Status < 400 || asks != nil) { // it moved for good: ask the new address from now on
		src.URL = a.URL.String()
	}
	if asks != nil {
		return nil, 0, asks
	}
	switch {
	case a.Status == 200 || a.Status == 304:
		return a, 0, nil
	case a.Status == 410:
		return nil, 0, errGone
	case a.Status == 429 || a.Status == 503:
		return nil, outbound.RetryAfter(a.RetryAfter, f.Now()), fmt.Errorf("the server answered %d", a.Status)
	}
	return nil, 0, fmt.Errorf("the server answered %d", a.Status)
}

func (f *Fetcher) fetchWatched(ctx context.Context, src *store.Source, login *outbound.Login) (wait time.Duration, same bool, err error) {
	a, wait, err := f.ask(ctx, src, login, watchAccept, watchLimit)
	if err != nil || a.Status == 304 {
		return wait, err == nil, err
	}
	return 0, false, f.watched(ctx, src, a, login)
}

// Wake asks for a look now, as after a source was added.
func (f *Fetcher) Wake() {
	f.init()
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

func (f *Fetcher) init() {
	f.once.Do(func() { f.wake, f.archiveWake = make(chan struct{}, 1), make(chan struct{}, 1) })
}

// Run fetches due sources until ctx ends. Parallel workers fetch; a source goes to the first worker that is free, so
// a slow feed holds one worker, never the others (rounds that waited for their slowest feed were finding S2 of
// docs/review/2026-12-21-architecture-review.md). Every Every, and when woken, it hands out the sources that are due.
func (f *Fetcher) Run(ctx context.Context) {
	f.init()
	every, parallel := f.Every, f.Parallel
	if every <= 0 {
		every = 30 * time.Second
	}
	f.Observe.Expect(Job, every)
	if parallel <= 0 {
		parallel = 4
	}
	work := make(chan store.Source)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer close(work)
	for range parallel {
		workers.Go(func() {
			for src := range work {
				if err := f.one(ctx, src); err != nil && ctx.Err() == nil {
					f.Log.Info("fetch failed", "source", src.URL, "error", err)
				}
				f.release(src.ID)
			}
		})
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		more := false
		_ = f.Observe.Run(ctx, Job, func(ctx context.Context) (err error) {
			more, err = f.handOut(ctx, work, parallel*4)
			return err
		})
		if more { // a full batch: more may be due
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-f.wake:
		}
	}
}

// Job is the name of the fetcher among the background jobs.
const Job = "fetch"

// handOut gives work up to batch due sources that are not being fetched, as workers become free, and says whether it
// gave a full batch. A source is claimed before it is handed out, so it is never queued twice.
func (f *Fetcher) handOut(ctx context.Context, work chan<- store.Source, batch int) (bool, error) {
	f.mu.Lock()
	busy := len(f.busy)
	f.mu.Unlock()
	due, err := f.Store.DueSources(ctx, f.Now(), batch+busy)
	if err != nil {
		f.Log.Error("due sources", "error", err)
		return false, err
	}
	given := 0
	for _, src := range due {
		if given == batch {
			break
		}
		if !f.claim(src.ID) {
			continue
		}
		select {
		case work <- src:
			given++
		case <-ctx.Done():
			f.release(src.ID)
			return false, nil
		}
	}
	return given == batch, nil
}
