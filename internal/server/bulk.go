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

// undos are the last changes made to many articles or to collections, to take them back: the last one first, as each
// was made on what the one before it left.
type undos struct {
	sync.Mutex
	last []undoable
}

type undoable struct {
	name string
	back func(context.Context) error
}

// undoMost is how many changes can be taken back, one after the other.
const undoMost = 20

var (
	errBulkItems = &failure{http.StatusBadRequest, "bulk", "Give 1 to 5000 article ids and what to do: read, new, later, skip, keep, label or unlabel. What is kept is named by its own ids in kept, for label, unlabel and forget."}
	errKeepMost  = &failure{http.StatusBadRequest, "keep", fmt.Sprintf("At most %d articles can be kept at once.", keepMost)}
	errUndoOver  = &failure{http.StatusNotFound, "undo", "This can no longer be undone."}
)

// itemsChange is one change to many articles.
type itemsChange struct {
	IDs []int64 `json:"ids"`
	// Kept are kept things by their own id, for label, unlabel and forget.
	Kept []int64 `json:"kept"`
	Do   string  `json:"do"`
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
	b.Kept = slices.Compact(slices.Sorted(slices.Values(in.Kept)))
	if n := len(b.IDs) + len(b.Kept); n == 0 || n > markMost {
		return out, errBulkItems
	}
	files := in.Do == store.DoLabel || in.Do == store.DoUnlabel
	if len(b.Kept) > 0 && !files && in.Do != store.DoForget || len(b.IDs) > 0 && in.Do == store.DoForget {
		return out, errBulkItems
	}
	now := s.Now()
	switch in.Do {
	case store.DoLater:
		if _, b.Until, err = laterOf(cmp.Or(in.Until, "someday"), now); err != nil {
			return out, err
		}
	case store.DoLabel, store.DoUnlabel:
		if clean, err := store.CleanLabel(b.Label); len(b.Kept) > 0 && (err != nil || clean != b.Label) {
			return out, errLabelName
		}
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
		out = itemsChanged{Changed: n, Kept: kept, Undo: s.canUndo(s.restoring(undo))}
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

// restoring takes back a change of many articles.
func (s *Server) restoring(undo *store.Undo) func(context.Context) error {
	return func(ctx context.Context) error { return s.Store.Restore(ctx, undo) }
}

// canUndo keeps how to take a change back, and gives the name that does it.
func (s *Server) canUndo(back func(context.Context) error) string {
	s.undos.Lock()
	defer s.undos.Unlock()
	u := undoable{rand.Text(), back}
	s.undos.last = append(s.undos.last, u)
	if more := len(s.undos.last) - undoMost; more > 0 {
		s.undos.last = slices.Delete(s.undos.last, 0, more)
	}
	return u.name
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

// takeBack undoes the last change of many articles or of collections, once; then the one before it can be.
func (s *Server) takeBack(ctx context.Context, name string) error {
	s.undos.Lock()
	defer s.undos.Unlock()
	at := len(s.undos.last) - 1
	if at < 0 || s.undos.last[at].name != name {
		return errUndoOver
	}
	if err := s.undos.last[at].back(ctx); err != nil {
		return err
	}
	s.undos.last = slices.Delete(s.undos.last, at, at+1)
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
		Kept    []int64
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
	if len(in.Kept) > 0 && len(in.IDs) == 0 && in.In == nil {
		if in.Preview {
			return map[string]any{"articles": len(in.Kept)}, nil
		}
		return s.changeItems(ctx, itemsChange{Kept: in.Kept, Do: in.Do, Label: in.To})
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
	return s.changeItems(ctx, itemsChange{IDs: ids, Kept: in.Kept, Do: in.Do, Until: in.Until, Label: in.To, Category: in.To})
}
