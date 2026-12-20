// Package fetch keeps sources up to date: it asks each feed when its time comes, politely (conditional requests,
// longer waits after failures), and stores what is new.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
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
	wake  chan struct{}
	once  sync.Once
}

const accept = "application/rss+xml, application/atom+xml, application/feed+json, application/xml;q=0.9, text/xml;q=0.9, text/html;q=0.5, */*;q=0.1"

// MaxWait is the longest wait between two fetches of a failing source.
const MaxWait = 24 * time.Hour

// Found is a feed found from an address a person gave.
type Found struct {
	URL, Title, SiteURL string
	Feed                *feed.Feed
}

// ErrNoFeed says that the address is neither a feed nor a page that names one.
var ErrNoFeed = errors.New("no feed at this address")

// Find reads the address a person gave: a feed, or a page that names one in its head.
func (f *Fetcher) Find(ctx context.Context, address string) (*Found, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	for attempt := 0; attempt < 2; attempt++ {
		a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: accept})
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
			return &Found{URL: a.URL.String(), Title: titleOr(parsed.Title, a.URL), SiteURL: parsed.SiteURL, Feed: parsed}, nil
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

// Keep keeps the items of a feed that was just read.
func (f *Fetcher) Keep(ctx context.Context, sourceID string, parsed *feed.Feed, base *url.URL) (int, error) {
	items := make([]store.NewItem, 0, len(parsed.Items))
	for _, it := range parsed.Items {
		u, _ := url.Parse(it.URL)
		if u == nil {
			u = base
		}
		safe, text := content.Clean(it.Content, u, f.Signer)
		items = append(items, store.NewItem{GUID: it.GUID, URL: it.URL, Title: it.Title, Author: it.Author, Content: safe,
			Summary: content.Shorten(text, 280), Text: text, Published: it.Published, EnclosureURL: it.EnclosureURL, EnclosureType: it.EnclosureType})
	}
	added, err := f.Store.AddItems(ctx, sourceID, items, f.Now())
	if added > 0 && err == nil && f.Added != nil {
		f.Added()
	}
	return added, err
}

// One fetches one source now and records what happened.
func (f *Fetcher) One(ctx context.Context, src store.Source) error {
	now := f.Now()
	src.LastFetch = now
	if every, err := f.Store.WantedEvery(ctx, src.ID); err == nil {
		src.Every = every
	} else if src.Every <= 0 {
		src.Every = store.DefaultEvery
	}
	err := f.fetch(ctx, &src)
	if err != nil {
		src.Failures++
		src.LastError = err.Error()
		wait := src.Every << min(src.Failures, 8)
		src.NextFetch = now.Add(min(wait, MaxWait))
	} else {
		src.Failures, src.LastError = 0, ""
		src.NextFetch = now.Add(src.Every)
	}
	if serr := f.Store.Fetched(ctx, &src); serr != nil {
		return serr
	}
	return err
}

func (f *Fetcher) fetch(ctx context.Context, src *store.Source) error {
	a, err := f.Client.Get(ctx, outbound.Request{URL: src.URL, ETag: src.ETag, LastModified: src.LastModified, Accept: accept})
	if err != nil {
		return err
	}
	switch {
	case a.Status == 304:
		return nil
	case a.Status == 429 || a.Status >= 500:
		return fmt.Errorf("the server answered %d", a.Status)
	case a.Status != 200:
		return fmt.Errorf("the server answered %d", a.Status)
	}
	parsed, err := feed.Parse(a.Body, a.URL)
	if err != nil {
		return err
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
	return err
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

// Run fetches due sources until ctx ends.
func (f *Fetcher) Run(ctx context.Context) {
	f.init()
	every, parallel := f.Every, f.Parallel
	if every <= 0 {
		every = 30 * time.Second
	}
	if parallel <= 0 {
		parallel = 4
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		f.round(ctx, parallel)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-f.wake:
		}
	}
}

func (f *Fetcher) round(ctx context.Context, parallel int) {
	due, err := f.Store.DueSources(ctx, f.Now(), parallel*4)
	if err != nil {
		f.Log.Error("due sources", "error", err)
		return
	}
	work := make(chan store.Source)
	var wg sync.WaitGroup
	for range parallel {
		wg.Go(func() {
			for src := range work {
				if err := f.One(ctx, src); err != nil && ctx.Err() == nil {
					f.Log.Info("fetch failed", "source", src.URL, "error", err)
				}
			}
		})
	}
	for _, src := range due {
		work <- src
	}
	close(work)
	wg.Wait()
}
