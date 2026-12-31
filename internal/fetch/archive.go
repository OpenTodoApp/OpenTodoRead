package fetch

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/social"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The whole archive of a source (OpenSpec: sources, "The whole archive of a source"): the older pages of its feed, read
// one at a time in the background. A page names the next one (RFC 5005, JSON Feed) or, when the feed names none, the
// address of the feed is asked with a page number, as WordPress and others answer it. Most feeds have neither: then the
// site's map names its articles (archive_map.go), and each is read from its own page.

// ArchiveJob is the name of the archive reader among the background jobs.
const ArchiveJob = "archive"

const (
	// archiveEvery is how often the reader looks for an archive to go on with when nothing wakes it.
	archiveEvery = 5 * time.Minute
	// archivePause is the time between two pages of the same site.
	archivePause = 5 * time.Second
	// archivePages bounds a site whose pages never end.
	archivePages = 3000
	// archiveTries is how many times in a row a page may fail before the reader gives up: over about two hours.
	archiveTries = 7
	archiveRetry = time.Minute
)

// ways are the names of the page number that sites put in a feed's address.
var ways = []string{"paged", "page"}

// byMap is the way after them: the articles that a map of the site names.
const byMap = 3

// numbered is the address of page n of a feed, by the way-th of ways; empty when the address cannot be read.
func numbered(address string, way, n int) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set(ways[way-1], strconv.Itoa(n))
	u.RawQuery = q.Encode()
	return u.String()
}

// sum is a sum of what a page has: the same for the same items, in any order.
func sum(items []feed.Item) string {
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.GUID)
	}
	slices.Sort(ids)
	s := sha256.Sum256([]byte(strings.Join(ids, "\x00")))
	return hex.EncodeToString(s[:12])
}

// WakeArchives asks for a look at the archives now, as after a person wanted one.
func (f *Fetcher) WakeArchives() {
	f.init()
	select {
	case f.archiveWake <- struct{}{}:
	default:
	}
}

// RunArchives reads the archives wanted, one page at a time, until ctx ends.
func (f *Fetcher) RunArchives(ctx context.Context) {
	f.init()
	f.Observe.Expect(ArchiveJob, archiveEvery)
	for {
		wait := archiveEvery
		if err := f.Observe.Run(ctx, ArchiveJob, func(ctx context.Context) (err error) {
			wait, err = f.archives(ctx)
			return err
		}); err != nil && ctx.Err() == nil {
			f.Log.Error("reading an archive", "error", err)
			wait = archiveEvery
		}
		timer := time.NewTimer(min(wait, archiveEvery))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		case <-f.archiveWake:
			timer.Stop()
		}
	}
}

// archives reads one page of each archive whose time has come, and says how long to wait for the next.
func (f *Fetcher) archives(ctx context.Context) (time.Duration, error) {
	for {
		a, err := f.Store.NextArchive(ctx)
		if errors.Is(err, store.ErrNotFound) {
			return archiveEvery, nil
		} else if err != nil {
			return 0, err
		}
		if wait := a.NextAt.Sub(f.Now()); wait > 0 {
			return wait, nil
		}
		if err := f.archive(ctx, a); err != nil {
			return 0, err
		}
	}
}

// archive reads the next page of an archive and notes how it went: only a store that fails, or ctx ending, is an error.
func (f *Fetcher) archive(ctx context.Context, a *store.Archive) error {
	src, err := f.Store.Source(ctx, a.SourceID)
	if err != nil {
		return err
	}
	if src.LastFetch.IsZero() || !f.claim(src.ID) { // its first articles are still to come, or it is being fetched: in a moment
		a.NextAt = f.Now().Add(2 * time.Second)
		return f.Store.SetArchive(ctx, a)
	}
	defer f.release(src.ID)
	if f.Room != nil && !f.Room() {
		a.State, a.Error = store.ArchiveStopped, "the disk is nearly full"
		return f.Store.SetArchive(ctx, a)
	}
	read := f.older
	if a.Way == byMap && src.Watch == "" {
		read = f.mapped
	}
	var asked time.Duration
	err = observe.Safely(func() (err error) {
		asked, err = read(ctx, src, a)
		return err
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	pause := cmp.Or(f.ArchivePause, max(archivePause, a.Delay))
	var broken storeError
	switch {
	case errors.As(err, &broken):
		return broken.error
	case err != nil:
		a.Failures++
		a.Error = err.Error()
		if a.Failures >= archiveTries {
			a.State = store.ArchiveStopped
		}
		pause = max(archiveRetry<<(a.Failures-1), min(asked, MaxWait))
		f.Log.Info("archive page failed", "source", src.URL, "page", a.Pages+1, "error", err)
	default:
		a.Failures, a.Error = 0, ""
	}
	a.NextAt = f.Now().Add(pause)
	return f.Store.SetArchive(ctx, a)
}

// storeError is a failure of the store, which is not the site's.
type storeError struct{ error }

// older reads the page of the archive that comes next, keeps what it has, and moves a on. An error is the site's, or a
// storeError; asked is how long the site asked to wait.
func (f *Fetcher) older(ctx context.Context, src *store.Source, a *store.Archive) (asked time.Duration, err error) {
	at, err := url.Parse(src.URL)
	if err != nil || !strings.HasPrefix(at.Scheme, "http") || src.List != "" || src.Watch != "" || social.Network(at) != "" {
		// Newsletters, pages without a feed or watched, and accounts have no older pages to ask for. From now on all of it is kept.
		a.Pages, a.State = 1, store.ArchiveDone
		return 0, nil
	}
	login, err := f.Store.SourceLogin(src.ID)
	if err != nil {
		return 0, storeError{err}
	}
	first := a.Pages == 0
	// The first page by a number may well not be there: that is an answer, not a failure.
	guess := a.Way > 0 && a.Pages == 1
	got, err := f.Client.Get(ctx, outbound.Request{URL: cmp.Or(a.Next, src.URL), Accept: accept, Proxy: src.Proxy, Login: login, Limit: feedLimit})
	if err != nil {
		return 0, err
	}
	if err := asksLogin(got, login); err != nil && !guess {
		return 0, err
	}
	var parsed *feed.Feed
	switch {
	case got.Status == 429 || got.Status == 503:
		return outbound.RetryAfter(got.RetryAfter, f.Now()), fmt.Errorf("the server answered %d", got.Status)
	case got.Status == 404 || got.Status == 410 || guess && got.Status != 200:
		// After the last page.
	case got.Status != 200:
		return 0, fmt.Errorf("the server answered %d", got.Status)
	default:
		if parsed, err = feed.Parse(got.Body, got.URL); err != nil && first {
			return 0, err
		}
	}
	if first && parsed == nil {
		return 0, fmt.Errorf("the server answered %d", got.Status)
	}
	if parsed == nil || len(parsed.Items) == 0 || sum(parsed.Items) == a.Last {
		f.lastPage(src, a, guess)
		return 0, nil
	}
	signer := f.Signer
	if login != nil {
		signer = signer.Of(src.ID)
	}
	added, room, err := f.Store.AddArchive(ctx, src.ID, newItems(parsed, got.URL, signer), f.Now())
	if err != nil {
		return 0, storeError{err}
	}
	a.Pages, a.Added, a.Last = a.Pages+1, a.Added+added, sum(parsed.Items)
	if first && parsed.Next == "" {
		a.Way = 1
	}
	if a.Way > 0 {
		a.Next = numbered(src.URL, a.Way, a.Pages+1)
	} else {
		a.Next = parsed.Next
	}
	switch {
	case !room || a.Pages >= archivePages:
		a.State = store.ArchiveFull
	case a.Next == "":
		a.State = store.ArchiveDone
	}
	return 0, nil
}

// lastPage ends an archive, or tries the next way of numbering when the first page by this one was not there.
func (f *Fetcher) lastPage(src *store.Source, a *store.Archive, guess bool) {
	if guess {
		if a.Way++; a.Way != byMap {
			a.Next = numbered(src.URL, a.Way, 2)
		} else {
			a.Next = ""
		}
		return
	}
	a.State = store.ArchiveDone
	f.Log.Info("archive read", "source", src.URL, "pages", a.Pages, "articles", a.Added)
}
