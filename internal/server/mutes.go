package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Subjects a person does not want to see for a while (OpenSpec change mute-a-subject).
func (s *Server) muteRoutes() {
	s.handle("GET /api/v1/mutes", signedIn, s.mutes)
	s.handle("POST /api/v1/mutes", signedIn, s.addMute)
	s.handle("POST /api/v1/mutes/preview", signedIn, s.previewMute)
	s.handle("DELETE /api/v1/mutes/{id}", signedIn, s.endMute)
}

var errMute = &failure{http.StatusBadRequest, "mute", "Muting needs words to look for, and for how long: day, week, month or always."}

type muteView struct {
	ID    string `json:"id"`
	Words string `json:"words"`
	// Until is when it ends by itself; empty: when the person ends it.
	Until string `json:"until,omitempty"`
	// Hidden is how many articles it keeps out of the lists now.
	Hidden int `json:"hidden"`
}

func muteOf(m store.Mute) muteView {
	v := muteView{ID: m.ID, Words: m.Words, Hidden: m.Hidden}
	if !m.Until.IsZero() {
		v.Until = m.Until.UTC().Format(time.RFC3339)
	}
	return v
}

// muteIn is a subject to mute, and for how long.
type muteIn struct {
	Words string `json:"words"`
	For   string `json:"for"`
}

// until is when a mute made at now ends; zero for always.
func (in muteIn) until(now time.Time) (time.Time, error) {
	switch in.For {
	case "day":
		return now.AddDate(0, 0, 1), nil
	case "week":
		return now.AddDate(0, 0, 7), nil
	case "month":
		return now.AddDate(0, 1, 0), nil
	case "always":
		return time.Time{}, nil
	}
	return time.Time{}, errMute
}

// muteErr says a store error about a mute as the API says it.
func muteErr(err error) error {
	switch {
	case errors.Is(err, store.ErrMute):
		return errMute
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	}
	return err
}

// mute mutes a subject; when that empties a place of the five, the next best take it.
func (s *Server) mute(ctx context.Context, in muteIn, l string) (muteView, error) {
	until, err := in.until(s.Now())
	if err != nil {
		return muteView{}, err
	}
	m, picked, err := s.Store.AddMute(ctx, in.Words, until, s.Now())
	if err != nil {
		return muteView{}, muteErr(err)
	}
	if picked {
		if err := s.fillMuted(ctx, l); err != nil {
			return muteView{}, err
		}
	}
	return muteOf(m), nil
}

// fillMuted gives the places that a mute emptied in the five to the next best, when the signals chose them. The choice
// keeps its hour, so that tomorrow's is not late.
func (s *Server) fillMuted(ctx context.Context, l string) error {
	left, err := s.Store.Picks(ctx)
	if err != nil || len(left) == 0 || left[0].By != "rules" { // with none left, the next look chooses anew
		return err
	}
	_, err = s.fillPicks(ctx, left, l, left[0].PickedAt)
	return err
}

func (s *Server) mutedNow(ctx context.Context) ([]muteView, error) {
	list, err := s.Store.Mutes(ctx, s.Now())
	views := make([]muteView, len(list))
	for i, m := range list {
		views[i] = muteOf(m)
	}
	return views, err
}

func (s *Server) mutes(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.mutedNow(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"mutes": list})
	return nil
}

func (s *Server) addMute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in muteIn
	if err := read(r, &in); err != nil {
		return err
	}
	m, err := s.mute(r.Context(), in, lang(r.URL.Query().Get("lang")))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"mute": m})
	return nil
}

// previewMute says what would leave the lists, before anything is muted.
func (s *Server) previewMute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Words string `json:"words"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	n, sample, err := s.Store.PreviewMute(r.Context(), in.Words, s.Now(), 5)
	if err != nil {
		return muteErr(err)
	}
	views := make([]itemView, len(sample))
	for i := range sample {
		views[i] = itemOf(&sample[i])
	}
	s.answer(w, http.StatusOK, map[string]any{"matches": n, "items": views})
	return nil
}

func (s *Server) endMute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	back, err := s.Store.EndMute(r.Context(), r.PathValue("id"))
	if err != nil {
		return muteErr(err)
	}
	s.answer(w, http.StatusOK, map[string]any{"back": back})
	return nil
}
