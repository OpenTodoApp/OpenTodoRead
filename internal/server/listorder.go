package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The orders of a list of articles. orderChosen is the one the person chose for the source or folder listed.
const (
	orderNewest = "newest"
	orderOldest = "oldest"
	orderChosen = "chosen"
)

var errOrder = &failure{http.StatusBadRequest, "order", "order is newest or oldest, or chosen for a list: the one remembered for its source or folder."}

// putInOrder sets the order of q as asked, newest first when nothing was, and answers which one it is.
func (s *Server) putInOrder(ctx context.Context, q *store.Query, asked string) (string, error) {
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

// rememberOrder keeps the order the person wants for the list of a source or of a folder, one of the two.
func (s *Server) rememberOrder(ctx context.Context, source, folder, order string) error {
	if (source == "") == (folder == "") {
		return errUnclear
	}
	if order != orderNewest && order != orderOldest {
		return errOrder
	}
	err := s.Store.SetOldestFirst(ctx, source, folder, order == orderOldest)
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	}
	return err
}

func (s *Server) setListOrder(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Source string `json:"source"`
		Folder string `json:"folder"`
		Order  string `json:"order"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.rememberOrder(r.Context(), in.Source, in.Folder, in.Order); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
