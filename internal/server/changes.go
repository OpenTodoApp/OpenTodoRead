package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/OpenTodoApp/OpenTodoRead/internal/diff"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// editView is an old version of an article: what it said from Since until Until.
type editView struct {
	ID    int64  `json:"id"`
	Since string `json:"since"`
	Until string `json:"until"`
}

// changesView is what an article says now against one of its old versions, From.
type changesView struct {
	Versions []editView `json:"versions"`
	From     int64      `json:"from,omitempty"`
	// Title is there when the title changed.
	Title      []diff.Part      `json:"title,omitempty"`
	Paragraphs []diff.Paragraph `json:"paragraphs"`
}

// changed compares article id with its old version from; 0 is the first one.
func (s *Server) changed(ctx context.Context, id, from int64) (*changesView, error) {
	it, err := s.Store.Item(ctx, id)
	if err != nil {
		return nil, noArticle(err, id)
	}
	edits, err := s.Store.Edits(ctx, it)
	if err != nil {
		return nil, err
	}
	v := &changesView{Versions: []editView{}, Paragraphs: []diff.Paragraph{}}
	var base *store.Edit
	for i := range edits {
		e := &edits[i]
		v.Versions = append(v.Versions, editView{e.ID, stamp(e.Since), stamp(e.Until)})
		if e.ID == from || from == 0 && i == 0 {
			base = e
		}
	}
	if base == nil {
		if from != 0 {
			return nil, &failure{http.StatusNotFound, "not_found", "This article has no such version."}
		}
		return v, nil
	}
	v.From = base.ID
	if base.Title != "" && base.Title != it.Title {
		v.Title = diff.Words(base.Title, it.Title)
	}
	if found := diff.Between(base.Text, store.EditText(it.Content)); found != nil {
		v.Paragraphs = found
	}
	return v, nil
}

func (s *Server) itemChanges(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	var from int64
	if f := r.URL.Query().Get("from"); f != "" {
		if from, err = strconv.ParseInt(f, 10, 64); err != nil || from <= 0 {
			return errUnclear
		}
	}
	v, err := s.changed(r.Context(), id, from)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}
