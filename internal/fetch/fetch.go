// Package fetch keeps sources up to date: it asks each feed when its time comes, politely (conditional requests,
// longer waits after failures), and stores what is new.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/url"
	"strings"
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
	// Observe is told of every fetch; nil listens to nothing.
	Observe *observe.Observer
	wake    chan struct{}
	once    sync.Once
	// busy holds the sources being fetched now: the background round and a person's "Refresh" never fetch one twice.
	mu   sync.Mutex
	busy map[string]bool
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

const accept = "application/rss+xml, application/atom+xml, application/feed+json, application/xml;q=0.9, text/xml;q=0.9, text/html;q=0.5, */*;q=0.1"

// MaxWait is the longest wait between two fetches of a failing source.
const MaxWait = 24 * time.Hour

// Found is a feed found from an address a person gave.
type Found struct {
	URL, Title, SiteURL string
	Feed                *feed.Feed
	// Proxy says that the site answered only through the owner's proxy.
	Proxy bool
}

// ErrNoFeed says that the address is neither a feed nor a page that names one.
var ErrNoFeed = errors.New("no feed at this address")

// ErrNoAddress says that what was written is not an address.
var ErrNoAddress = errors.New("not an address")

// Find reads the address a person gave: a feed, or a page that names one in its head. A site that does not answer this
// server, or refuses it, is asked again through the owner's proxy, when there is one.
func (f *Fetcher) Find(ctx context.Context, address string) (*Found, error) {
	found, err := f.find(ctx, address, false)
	if err == nil || !f.Client.HasProxy() || ctx.Err() != nil || errors.Is(err, outbound.ErrRefused) ||
		errors.Is(err, ErrNoFeed) || errors.Is(err, ErrNoAddress) {
		return found, err
	}
	return f.find(ctx, address, true)
}

func (f *Fetcher) find(ctx context.Context, address string, proxy bool) (*Found, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	if u, err := url.Parse(address); err != nil || u.Hostname() == "" {
		return nil, ErrNoAddress
	}
	for attempt := 0; attempt < 2; attempt++ {
		a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: accept, Proxy: proxy})
		if err != nil {
			return nil, err
		}
		if a.Status == 404 || a.Status == 410 {
			return nil, ErrNoFeed
		}
		if a.Status != 200 {
			return nil, fmt.Errorf("the server answered %d", a.Status)
		}
		if parsed, err := feed.Parse(a.Body, a.URL); err == nil {
			return &Found{URL: a.URL.String(), Title: titleOr(parsed.Title, a.URL), SiteURL: parsed.SiteURL, Feed: parsed, Proxy: proxy}, nil
		}
		feeds, _ := feed.Discover(a.Body, a.URL)
		if len(feeds) == 0 || attempt == 1 {
			break
		}
		address = feeds[0]
	}
	return nil, ErrNoFeed
}

func titleOr(title string, u *url.URL) string {
	if title != "" {
		return title
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Keep keeps the items of a feed that was just read.
func (f *Fetcher) Keep(ctx context.Context, sourceID string, parsed *feed.Feed, base *url.URL) (int, error) {
	items := make([]store.NewItem, 0, len(parsed.Items))
	for _, it := range parsed.Items {
		u, _ := url.Parse(firstNonEmpty(it.Base, it.URL))
		if u == nil || !u.IsAbs() {
			u = base
		}
		safe, text := content.Clean(it.Content, u, f.Signer)
		items = append(items, store.NewItem{GUID: it.GUID, URL: it.URL, Title: it.Title, Author: it.Author, Content: safe,
			Summary: content.Shorten(text, 280), Text: text, Published: it.Published, EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType, Seconds: it.Seconds})
	}
	added, err := f.Store.AddItems(ctx, sourceID, items, f.Now())
	f.Observe.Added(added)
	if added > 0 && err == nil && f.Added != nil {
		f.Added()
	}
	return added, err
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
	asked, same, err := f.fetch(ctx, &src)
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
	a, err := f.Client.Get(ctx, outbound.Request{URL: src.URL, ETag: src.ETag, LastModified: src.LastModified, Accept: accept, Proxy: src.Proxy})
	if err != nil {
		return 0, false, err
	}
	if a.Moved && a.Status < 400 { // the feed moved for good: ask the new address from now on
		src.URL = a.URL.String()
	}
	switch {
	case a.Status == 304:
		return 0, true, nil
	case a.Status == 410:
		return 0, false, errGone
	case a.Status == 429 || a.Status == 503:
		return outbound.RetryAfter(a.RetryAfter, f.Now()), false, fmt.Errorf("the server answered %d", a.Status)
	case a.Status != 200:
		return 0, false, fmt.Errorf("the server answered %d", a.Status)
	}
	parsed, err := feed.Parse(a.Body, a.URL)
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
	added, err := f.Keep(ctx, src.ID, parsed, a.URL)
	if err == nil && added > 0 {
		f.Log.Debug("fetched", "source", src.URL, "new", added)
	}
	return 0, false, err
}

// Wake asks for a look now, as after a source was added.
func (f *Fetcher) Wake() {
	f.init()
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

func (f *Fetcher) init() { f.once.Do(func() { f.wake = make(chan struct{}, 1) }) }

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
