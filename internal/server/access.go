package server

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Who may read an article (OpenSpec: reading, "Articles for those who pay"). Sites with a paywall say on each page whether
// the article is free, for search engines. Read notes it whenever it reads a page, and looks at the pages a rule waits for. It is what the site
// declares: nothing is tried to get around it.
const (
	// looksMost is how many pages are looked at when the person tries a rule, in looksWait at most.
	looksMost = 10
	looksWait = 25 * time.Second
)

// articlePage asks for an article's page, and notes what it says of who may read it. settled is as getPage's.
func (s *Server) articlePage(ctx context.Context, it *store.Item, login *outbound.Login) (a *outbound.Answer, settled bool, err error) {
	a, settled, err = s.getPage(ctx, it.URL, login, it.Page.Proxy)
	if ctx.Err() != nil {
		return nil, false, ctx.Err() // stopped: nothing was found
	}
	if err != nil {
		return nil, settled, errors.Join(err, s.Store.NoAccess(ctx, it.ID, settled, s.Now()))
	}
	return a, false, s.Store.SetAccess(ctx, it.ID, content.Access(a.Body), s.Now())
}

// pageless says whether an item has no page that could say who may read it.
func pageless(it *store.Item) bool {
	return !strings.HasPrefix(it.URL, "http") || content.VideoID(it.URL) != "" ||
		strings.HasPrefix(it.EnclosureType, "audio/") || strings.HasPrefix(it.EnclosureType, "video/")
}

// lookAccess finds who may read an article, and says whether its site was asked.
func (s *Server) lookAccess(ctx context.Context, it *store.Item) (asked bool, err error) {
	if pageless(it) {
		return false, s.Store.TakeAccess(ctx, it.ID, store.AccessShut, s.Now())
	}
	if quiet, err := s.Store.QuietAccess(ctx, it.SourceID, s.Now()); err != nil {
		return false, err
	} else if quiet != "" {
		return false, s.Store.TakeAccess(ctx, it.ID, quiet, s.Now())
	}
	login, err := s.Store.SourceLogin(it.SourceID)
	if err != nil {
		return false, err
	}
	_, _, err = s.articlePage(ctx, it, login)
	var f *failure
	if errors.As(err, &f) { // the page does not open, which is noted
		err = nil
	}
	return true, err
}

// looksPass looks at the pages that rules wait for, one at a time, with a pause between two of the same site, and says how
// many it asked for.
func (s *Server) looksPass(ctx context.Context, pause time.Duration) (int, error) {
	ids, err := s.Store.ToLook(ctx, s.Now(), pagesMost)
	if err != nil {
		return 0, err
	}
	done, last := 0, ""
	for _, id := range ids {
		it, err := s.Store.Item(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return done, err
		}
		site := hostOf(it.URL)
		if site == last {
			select {
			case <-ctx.Done():
				return done, ctx.Err()
			case <-time.After(pause):
			}
		}
		asked, err := s.lookAccess(ctx, it)
		if err != nil {
			return done, err
		}
		last = ""
		if asked {
			last = site
			done++
		}
	}
	if len(ids) == pagesMost {
		s.wakePages() // more are waiting: the next pass starts at once
	}
	return done, nil
}

// lookNow looks at the pages of a few articles while the person waits: those of one site one after the other, the sites
// together. What does not answer in time is left for another try.
func (s *Server) lookNow(ctx context.Context, ids []int64) error {
	sites := map[string][]*store.Item{}
	for _, id := range ids {
		it, err := s.Store.Item(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return err
		}
		sites[hostOf(it.URL)] = append(sites[hostOf(it.URL)], it)
	}
	in, cancel := context.WithTimeout(ctx, looksWait)
	defer cancel()
	var all sync.WaitGroup
	var mu sync.Mutex
	var failed error
	for _, items := range sites {
		all.Go(func() {
			for _, it := range items {
				if _, err := s.lookAccess(in, it); in.Err() != nil {
					return
				} else if err != nil {
					mu.Lock()
					failed = errors.Join(failed, err)
					mu.Unlock()
					return
				}
			}
		})
	}
	all.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return failed
}
