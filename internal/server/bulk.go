package server

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Deciding on many articles at once (OpenSpec change many-at-once).
func (s *Server) bulkRoutes() {
	s.handle("GET /api/v1/items/ids", signedIn, s.listIDs)
	s.handle("POST /api/v1/items/bulk", signedIn, s.bulkItems)
	s.handle("POST /api/v1/items/bulk/undo", signedIn, s.undoBulk)
}

// keepMost is how many articles are kept at once, each a whole copy that is then read, placed and sent on.
const keepMost = 500

// lastBulk is the last change made to many articles, to take it back.
type lastBulk struct {
	sync.Mutex
	name string
	undo *store.Undo
}

var (
	errBulkItems = &failure{http.StatusBadRequest, "bulk", "Give 1 to 5000 article ids and what to do: read, new, later, skip, keep, label or unlabel."}
	errKeepMost  = &failure{http.StatusBadRequest, "keep", fmt.Sprintf("At most %d articles can be kept at once.", keepMost)}
	errUndoOver  = &failure{http.StatusNotFound, "undo", "This can no longer be undone."}
)

// itemsChange is one change to many articles.
type itemsChange struct {
	IDs []int64 `json:"ids"`
	Do  string  `json:"do"`
	// Until is for later: a time, or "someday", also when left out.
	Until    string `json:"until"`
	Label    string `json:"label"`
	Category string `json:"category"`
}

// itemsChanged is what a change did: how many articles, what each is kept as, and the name that takes it back.
type itemsChanged struct {
	Changed int             `json:"changed"`
	Kept    map[int64]int64 `json:"kept,omitempty"`
	Undo    string          `json:"undo,omitempty"`
}

// listIDs answers with the ids of a whole list, which takes the filters of GET /api/v1/items.
func (s *Server) listIDs(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q, err := s.listed(r, v)
	if err != nil {
		return err
	}
	if _, err := s.putInOrder(r.Context(), &q, r.URL.Query().Get("order")); err != nil {
		return err
	}
	if err := fromMonth(r, &q); err != nil {
		return err
	}
	ids, err := s.idsOf(r.Context(), q)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"ids": ids})
	return nil
}

func (s *Server) idsOf(ctx context.Context, q store.Query) (ids []int64, err error) {
	if q.Once, err = s.newsOnce(ctx); err != nil {
		return nil, err
	}
	return s.Store.ListIDs(ctx, q, markMost)
}

func (s *Server) changeItems(ctx context.Context, in itemsChange) (out itemsChanged, err error) {
	b := store.Bulk{Do: in.Do, Label: strings.TrimSpace(in.Label), Category: in.Category}
	seen := make(map[int64]bool, len(in.IDs))
	for _, id := range in.IDs {
		if !seen[id] {
			seen[id], b.IDs = true, append(b.IDs, id)
		}
	}
	if len(b.IDs) == 0 || len(b.IDs) > markMost {
		return out, errBulkItems
	}
	now := s.Now()
	switch in.Do {
	case store.DoLater:
		if _, b.Until, err = laterOf(cmp.Or(in.Until, "someday"), now); err != nil {
			return out, err
		}
	case store.DoLabel, store.DoUnlabel:
		if b.Label == "" || utf8.RuneCountInString(b.Label) > labelMost {
			return out, errLabel
		}
	case store.DoKeep:
		if len(b.IDs) > keepMost {
			return out, errKeepMost
		}
	}
	if b.Once, err = s.newsOnce(ctx); err != nil {
		return out, err
	}
	n, kept, undo, err := s.Store.ChangeItems(ctx, b, now)
	if undo != nil && n > 0 {
		out = itemsChanged{Changed: n, Kept: kept, Undo: s.canUndo(undo)}
	}
	switch {
	case errors.Is(err, store.ErrState):
		return out, errBulkItems
	case err != nil:
		return out, memoryErr(err)
	}
	if n > 0 {
		s.changedMany(in.Do)
	}
	return out, nil
}

// canUndo keeps how to take the last change back, and gives the name that does it.
func (s *Server) canUndo(undo *store.Undo) string {
	s.lastBulk.Lock()
	defer s.lastBulk.Unlock()
	s.lastBulk.name, s.lastBulk.undo = rand.Text(), undo
	return s.lastBulk.name
}

// changedMany has done what follows a change of many articles, as after one.
func (s *Server) changedMany(do string) {
	switch do {
	case store.DoKeep:
		s.wakeVectors()
		s.wakePages()
	case store.DoLater:
		s.wakePages() // whole when they come back to it, with or without a network
	}
	s.wakeLinker()
}

func (s *Server) bulkItems(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in itemsChange
	if err := read(r, &in); err != nil {
		return err
	}
	// Whoever asked may go on to something else: what was begun is done, and can be taken back.
	out, err := s.changeItems(context.WithoutCancel(r.Context()), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// takeBack undoes the last change of many articles, once.
func (s *Server) takeBack(ctx context.Context, name string) error {
	s.lastBulk.Lock()
	defer s.lastBulk.Unlock()
	if name == "" || s.lastBulk.undo == nil || s.lastBulk.name != name {
		return errUndoOver
	}
	if err := s.Store.Restore(ctx, s.lastBulk.undo); err != nil {
		return err
	}
	s.lastBulk.undo = nil
	s.wakeLinker()
	return nil
}

func (s *Server) undoBulk(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Undo string `json:"undo"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.takeBack(context.WithoutCancel(r.Context()), in.Undo); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// listArgs name a list, as list_articles does.
type listArgs struct{ Show, Source, Folder, Label, Query string }

// toolQuery is the list an agent names.
func toolQuery(in listArgs, now time.Time) (store.Query, error) {
	q := store.Query{Now: now, SourceID: in.Source, Folder: in.Folder, Label: in.Label, Search: in.Query}
	switch in.Show {
	case "", "unread":
		q.Unread = true
	case "later":
		q.Later = true
	case "listening":
		q.Heard = true
	case "episodes":
		q.Unread, q.Episodes = true, true
	case "all":
	default:
		if q.Shelf = in.Show; !slices.Contains(store.Shelves, q.Shelf) {
			return q, &failure{http.StatusBadRequest, "show", "show is unread, all, later, listening, episodes, recent, toread, read or new; what is kept is in search_memory."}
		}
	}
	return q, nil
}

var errNoArticles = &failure{http.StatusBadRequest, "ids", "Give ids, or a list to change: in, with at least one of show, source, folder, label and query."}

// toolChange is what change_articles does.
func (s *Server) toolChange(ctx context.Context, decode func(any) error) (any, error) {
	var in struct {
		IDs     []int64
		In      *listArgs
		Except  []int64
		Preview bool
		Undo    string
		Do      string
		Until   string
		// To is the label or the category.
		To string
	}
	if err := decode(&in); err != nil {
		return nil, err
	}
	if in.Undo != "" {
		if err := s.takeBack(ctx, in.Undo); err != nil {
			return nil, err
		}
		return map[string]any{"undone": true}, nil
	}
	if (len(in.IDs) == 0) == (in.In == nil || *in.In == listArgs{}) {
		return nil, errNoArticles
	}
	ids := in.IDs
	if in.In != nil {
		q, err := toolQuery(*in.In, s.Now())
		if err != nil {
			return nil, err
		}
		if ids, err = s.idsOf(ctx, q); err != nil {
			return nil, err
		}
	}
	ids = slices.DeleteFunc(slices.Clone(ids), func(id int64) bool { return slices.Contains(in.Except, id) })
	if in.Preview {
		return map[string]any{"articles": len(ids)}, nil
	}
	if len(ids) == 0 {
		return itemsChanged{}, nil
	}
	return s.changeItems(ctx, itemsChange{IDs: ids, Do: in.Do, Until: in.Until, Label: in.To, Category: in.To})
}
