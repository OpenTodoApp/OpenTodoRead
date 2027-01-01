package server

import (
	"context"
	"net/http"

	"github.com/OpenTodoApp/OpenTodoRead/internal/starters"
)

// starter is a selection of sources on one subject, to begin with (OpenSpec: sources, "A selection to start from").
type starter struct {
	ID string `json:"id"`
	// Name is the subject in the person's language, and the folder proposed for its sources.
	Name    string          `json:"name"`
	Sources []starterSource `json:"sources"`
}

type starterSource struct {
	starters.Source
	Following bool `json:"following,omitempty"`
}

func (s *Server) startersFor(ctx context.Context, lang string) ([]starter, error) {
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, sub := range subs {
		known[sub.URL] = true
	}
	var out []starter
	for _, subject := range starters.For(lang) {
		v := starter{ID: subject.ID, Name: subject.Name}
		for _, src := range subject.Sources {
			v.Sources = append(v.Sources, starterSource{src, known[src.URL]})
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Server) listStarters(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.startersFor(r.Context(), r.URL.Query().Get("lang"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"subjects": list})
	return nil
}
