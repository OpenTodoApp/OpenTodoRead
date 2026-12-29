package server

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The home-screen widget of the phone apps asks for today's five itself, so that they are today's before the app is
// opened. The app asks the same way for its notifications. They have a key of their own, which opens only these routes and ends with the phone's sign-in (OpenSpec: phone-app,
// "The widget asks by itself" and "The apps notify").

// widgetKey opens a route to a phone's widget with its key and nothing else: neither the app's cookie nor a token.
var widgetKey = policy{kind: "widget key"}

var errWidgetKey = &failure{http.StatusUnauthorized, "widget_key", "This key opens nothing any more. Open Read on the phone."}

func (s *Server) widgetRoutes() {
	s.handle("POST /api/v1/widget/key", signedIn.demoDenied().humansOnly(), s.widgetMake)
	s.handle("GET /api/v1/widget/today", widgetKey, s.widgetToday)
	s.handle("GET /api/v1/widget/news", widgetKey, s.widgetNews)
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

// phoneNews is one notification for a phone app to show, as a browser receives it, and the name under which a newer one takes
// its place.
type phoneNews struct {
	pushed
	Tag string `json:"tag"`
}

// widgetNews is what to notify on the phone whose app the person allowed, after the last it was told of (after; without it,
// nothing but where to start from). On is false when they did not allow it, or removed it since: the app stops asking.
func (s *Server) widgetNews(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	key, _ := bearerToken(r)
	device, err := s.Store.WidgetDevice(r.Context(), key)
	if errors.Is(err, store.ErrNotFound) {
		s.answer(w, http.StatusOK, map[string]any{"on": false, "upTo": 0, "news": []phoneNews{}})
		return nil
	} else if err != nil {
		return err
	}
	after, err := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	if err != nil {
		after = math.MaxInt64
	}
	list, upTo, err := s.Store.Notices(r.Context(), after)
	if err != nil {
		return err
	}
	news := make([]phoneNews, len(list))
	for i := range list {
		news[i].pushed, news[i].Tag = messageOf(&list[i])
	}
	if len(news) > 0 {
		if err := s.Store.DeviceSent(r.Context(), device, "", s.Now()); err != nil {
			return err
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"on": true, "upTo": upTo, "news": news})
	return nil
}
