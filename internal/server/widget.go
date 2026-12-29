package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The home-screen widget of the phone apps asks for today's five itself, so that they are today's before the app is
// opened. It has a key of its own, which opens only these routes and ends with the phone's sign-in (OpenSpec: phone-app,
// "The widget asks by itself").

// widgetKey opens a route to a phone's widget with its key and nothing else: neither the app's cookie nor a token.
var widgetKey = policy{kind: "widget key"}

var errWidgetKey = &failure{http.StatusUnauthorized, "widget_key", "This key opens nothing any more. Open Read on the phone."}

func (s *Server) widgetRoutes() {
	s.handle("POST /api/v1/widget/key", signedIn.demoDenied().humansOnly(), s.widgetMake)
	s.handle("GET /api/v1/widget/today", widgetKey, s.widgetToday)
	s.handle("DELETE /api/v1/widget/key", widgetKey, s.widgetEnd)
}

func (s *Server) widgetVisitor(r *http.Request) (*visitor, error) {
	key, _ := bearerToken(r)
	if err := s.Store.UseWidgetKey(r.Context(), key, s.Now()); errors.Is(err, store.ErrNotFound) {
		return nil, errWidgetKey
	} else if err != nil {
		return nil, err
	}
	return &visitor{token: true}, nil
}

func (s *Server) widgetMake(w http.ResponseWriter, r *http.Request, v *visitor) error {
	key, err := s.Store.WidgetKey(r.Context(), v.session, s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"key": key})
	return nil
}

func (s *Server) widgetEnd(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	key, _ := bearerToken(r)
	if err := s.Store.EndWidgetKey(r.Context(), key); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// widgetPick is all a widget shows of an article.
type widgetPick struct {
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Minutes int    `json:"minutes"`
	Read    bool   `json:"read"`
}

func (s *Server) widgetToday(w http.ResponseWriter, r *http.Request, v *visitor) error {
	// The first to ask in the day has the five chosen. A phone gives its widget a few seconds, and what was chosen, which
	// may have been paid for, is there the next time it asks.
	t, err := s.todayOf(context.WithoutCancel(r.Context()), v, lang(r.URL.Query().Get("lang")), false)
	if err != nil {
		return err
	}
	picks := make([]widgetPick, len(t.Picks))
	for i, p := range t.Picks {
		picks[i] = widgetPick{ID: p.ID, Title: p.Title, Source: p.SourceName, Minutes: p.Minutes, Read: p.Read}
	}
	s.answer(w, http.StatusOK, map[string]any{"picks": picks})
	return nil
}
