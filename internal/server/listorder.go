package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The orders of a list of articles. orderChosen is the one the person chose for the source or folder listed, and
// orderOwn the one of a collection whose articles have a place, which is only answered.
const (
	orderNewest = "newest"
	orderOldest = "oldest"
	orderChosen = "chosen"
	orderOwn    = "own"
)

var errOrder = &failure{http.StatusBadRequest, "order", "order is newest or oldest, or chosen for a list: the one remembered for its source or folder, or a collection's own."}

// putInOrder sets the order of q as asked, or a collection's own or newest first when nothing was, and answers which one
// it is.
func (s *Server) putInOrder(ctx context.Context, q *store.Query, asked string) (string, error) {
	if q.Label != "" && (asked == "" || asked == orderChosen) {
		own, err := s.Store.OwnOrder(ctx, q.Label)
		if err != nil {
			return "", err
		}
		if own {
			q.ByPlace = true
			return orderOwn, nil
		}
	}
	switch asked {
	case "", orderNewest:
	case orderOldest:
		q.Oldest = true
	case orderChosen:
		oldest, err := s.Store.OldestFirst(ctx, q.SourceID, q.Folder)
		if err != nil {
			return "", err
		}
		q.Oldest = oldest
	default:
		return "", errOrder
	}
	if q.Oldest {
		return orderOldest, nil
	}
	return orderNewest, nil
}

// remembered is what the app keeps of the list of a source or of a folder, one of the two: its order, what it shows, or
// both.
type remembered struct {
	Source string `json:"source"`
	Folder string `json:"folder"`
	Order  string `json:"order"`
	Show   string `json:"show"`
}

var errShows = &failure{http.StatusBadRequest, "show", "A list shows unread, all or read."}

func (s *Server) remember(ctx context.Context, in remembered) error {
	if (in.Source == "") == (in.Folder == "") || in.Order == "" && in.Show == "" {
		return errUnclear
	}
	if in.Order != "" && in.Order != orderNewest && in.Order != orderOldest {
		return errOrder
	}
	if in.Show != "" && !slices.Contains(store.Shows, in.Show) {
		return errShows
	}
	var err error
	if in.Order != "" {
		err = s.Store.SetOldestFirst(ctx, in.Source, in.Folder, in.Order == orderOldest)
	}
	if err == nil && in.Show != "" {
		err = s.Store.SetShows(ctx, in.Source, in.Folder, in.Show)
	}
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	return err
}

func (s *Server) setListOrder(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in remembered
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.remember(r.Context(), in); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

var errArrange = &failure{http.StatusBadRequest, "arrange", "Give each folder once, with a name of at most 60 characters, and each source once, by its id."}

// arrange puts the folders and the sources in the person's own order.
func (s *Server) arrange(ctx context.Context, folders []store.Folder) error {
	names, ids := map[string]bool{}, map[string]bool{}
	for i := range folders {
		f := &folders[i]
		f.Name = strings.TrimSpace(f.Name)
		if names[f.Name] || utf8.RuneCountInString(f.Name) > 60 {
			return errArrange
		}
		names[f.Name] = true
		for _, id := range f.Sources {
			if ids[id] {
				return errArrange
			}
			ids[id] = true
		}
	}
	err := s.Store.Arrange(ctx, folders)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	return err
}

func (s *Server) arrangeSources(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Folders []store.Folder `json:"folders"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.arrange(r.Context(), in.Folders); err != nil {
		return err
	}
	return s.sources(w, r, v)
}
