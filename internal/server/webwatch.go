package server

import (
	"cmp"
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/discover"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Watching the web (OpenSpec: watchers, "Watching the web"): a watcher told to asks the owner's search engine for the
// pages of the last week, three times a day, and those that are articles with its words come in as articles.
const (
	// webEvery is the time between two searches of one watcher: each is one of the owner's.
	webEvery = 8 * time.Hour
	webTick  = 5 * time.Minute
	// webMostDay is how many searches all watchers make in a day at most: twice what they need, since new words, or
	// turning the web off and on, ask for one at once.
	webMostDay = 60
	// webMost is how many articles one search brings at most, and webAtOnce how many pages are read together.
	webMost   = 10
	webAtOnce = 4
	// webAge is how old an article found may be: an engine finds some days after they are out, and dates some by their
	// last change.
	webAge = 14 * 24 * time.Hour
	// webForget is when a page that was turned down is forgotten: no search for the last week gives it any more.
	webForget = 60 * 24 * time.Hour
)

// webSourceName is what the source of what is found is called until the person names it.
var webSourceName = map[string]string{"": "From the web", "it": "Dal web", "uk": "З інтернету", "ru": "Из интернета"}

func (s *Server) wakeWeb() {
	select {
	case s.webWake <- struct{}{}:
	default:
	}
}

func (s *Server) webWatcher(ctx context.Context) {
	if s.Demo {
		return
	}
	tick := time.NewTicker(webTick)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobWeb, s.webPass); err != nil && ctx.Err() == nil {
			s.Log.Warn("watching the web", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.webWake:
		}
	}
}

// webPass has every watcher whose time has come look on the web.
func (s *Server) webPass(ctx context.Context) error {
	list, err := s.Store.WatchersOfWeb(ctx, s.Now().Add(-webEvery))
	if err != nil || len(list) == 0 {
		return err
	}
	if err := s.Store.ForgetWebSeen(ctx, s.Now().Add(-webForget)); err != nil {
		return err
	}
	for i := range list {
		if !s.webDay.allow("web", s.Now()) || !s.webLimit.allow("web", s.Now()) {
			return nil // the next pass goes on
		}
		if err := s.lookOnWeb(ctx, &list[i]); err != nil {
			return err
		}
	}
	return nil
}

// lookOnWeb makes one search for a watcher and brings in what it finds.
func (s *Server) lookOnWeb(ctx context.Context, w *store.Watcher) error {
	s.webNow.Store(w.ID, true)
	defer s.webNow.Delete(w.ID)
	now := s.Now()
	c, ok, err := s.engine(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return s.Store.LookedOnWeb(ctx, w.ID, errNoEngine.Code, now)
	}
	// Noted before it is made: a server that stops halfway does not make it again and again.
	if err := s.Store.LookedOnWeb(ctx, w.ID, "", now); err != nil {
		return err
	}
	asked := words.Parse(w.Words)
	lang := w.Lang
	if now.Unix()/int64(webEvery/time.Second)%2 == 1 {
		lang = "" // every other time as the engine likes: a subject is written about in other languages too
	}
	results, err := c.Latest(ctx, s.ModelHTTP, webQuery(asked), lang, now)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		s.Log.Warn("watching the web", "error", err)
		return s.Store.LookedOnWeb(ctx, w.ID, engineFailure(err).Code, now)
	}
	known, err := s.knownSites(ctx)
	if err != nil {
		return err
	}
	var fresh []discover.Result
	for _, r := range results {
		address, ok := store.CleanAddress(r.URL)
		if !ok || !webPlace(address, known) {
			continue
		}
		if seen, err := s.Store.WebSeen(ctx, w.ID, address); err != nil {
			return err
		} else if !seen {
			r.URL = address
			fresh = append(fresh, r)
		}
	}
	return s.bringFromWeb(ctx, w, asked, fresh, known, now)
}

// webQuery is what the engine is asked: the words to look for. What must not be there is looked at in the pages.
func webQuery(q words.Query) string {
	var ask []string
	for _, t := range q {
		switch {
		case t.Not || t.Filter != nil:
		case len(t.Words) > 1:
			ask = append(ask, `"`+t.Phrase()+`"`)
		default:
			ask = append(ask, t.Phrase())
		}
	}
	return strings.Join(ask, " ")
}

// webPlace says whether an address may be of an article to bring in: not the first page of a site, nor on one that the
// person follows, whose feed brings it, or refused, nor on a network or in a shop.
func webPlace(address string, known map[string]bool) bool {
	u, err := url.Parse(address)
	return err == nil && strings.Trim(u.Path, "/") != "" && !discover.Elsewhere(address) && !known[address] && !known[discover.SiteKey(address)]
}

// bringFromWeb reads the pages found, a few at once, and adds those that are articles on what w looks for, in the order
// of the engine.
func (s *Server) bringFromWeb(ctx context.Context, w *store.Watcher, asked words.Query, found []discover.Result, known map[string]bool, now time.Time) error {
	pages, settled := make([]*store.Page, len(found)), make([]bool, len(found))
	var wg sync.WaitGroup
	turn := make(chan struct{}, webAtOnce)
	for i, r := range found {
		wg.Go(func() {
			turn <- struct{}{}
			defer func() { <-turn }()
			var p store.Page
			sure := true // a page Read trips on is not read again
			err := observe.Safely(func() (err error) {
				p, sure, err = s.readWebPage(ctx, r.URL, r.Title)
				return err
			})
			if err != nil {
				settled[i] = sure
				return
			}
			settled[i] = true
			if p.Published.IsZero() {
				p.Published = r.Published
			}
			if p.Published.Before(now.Add(-webAge)) || !webPlace(p.URL, known) || !store.WebFind(asked, p.Title, p.Author, p.Text, p.URL) {
				return
			}
			pages[i] = &p
		})
	}
	wg.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	added := 0
	for i, r := range found {
		p := pages[i]
		if p == nil {
			if settled[i] { // one that did not answer may another time
				if err := s.Store.SeeWeb(ctx, w.ID, r.URL, 0, now); err != nil {
					return err
				}
			}
			continue
		}
		if added == webMost {
			break // the rest is found again next time
		}
		id, err := s.addFromWeb(ctx, *p, w.Lang, now)
		if err != nil {
			return err
		}
		if id > 0 {
			added++
		}
		if err := s.Store.SeeWeb(ctx, w.ID, r.URL, id, now); err != nil {
			return err
		}
	}
	if added > 0 {
		s.Added()
	}
	return nil
}

// addFromWeb makes a page an article of the source of what is found on the web, unless it is one already of another: then
// it is 0.
func (s *Server) addFromWeb(ctx context.Context, p store.Page, lang string, now time.Time) (int64, error) {
	src, err := s.Store.WebSource(ctx, cmp.Or(webSourceName[lang], webSourceName[""]), now)
	if err != nil {
		return 0, err
	}
	if id, err := s.Store.ItemOf(ctx, src.ID, p.URL); err == nil || !errors.Is(err, store.ErrNotFound) {
		return id, err // another watcher found it
	}
	if id, err := s.itemAt(ctx, p.URL); err != nil || id != 0 {
		return 0, err
	}
	if _, err := s.Store.AddItems(ctx, src.ID, []store.NewItem{{GUID: p.URL, URL: p.URL, Title: p.Title, Author: p.Author, Content: p.Content,
		Summary: content.Shorten(p.Text, 280), Text: p.Text, Published: p.Published, Picture: content.Picture(p.Content)}}, now); err != nil {
		return 0, err
	}
	id, err := s.Store.ItemOf(ctx, src.ID, p.URL)
	if errors.Is(err, store.ErrNotFound) { // older than all that the source keeps: there was no room for it
		return 0, nil
	}
	return id, err
}
