package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The routes a person carries (OpenSpec change routes): what they think now, and the kept articles and earlier
// thoughts that led there. What could continue one is found by the search model; no AI is needed.
func (s *Server) carriedRoutes() {
	s.handle("GET /api/v1/routes", signedIn, s.listRoutes)
	s.handle("POST /api/v1/routes", signedIn, s.addRoute)
	s.handle("GET /api/v1/routes/{id}", signedIn, s.oneRoute)
	s.handle("PATCH /api/v1/routes/{id}", signedIn, s.changeRoute)
	s.handle("DELETE /api/v1/routes/{id}", signedIn, s.removeRoute)
	s.handle("POST /api/v1/routes/{id}/steps", signedIn, s.addStep)
	s.handle("PATCH /api/v1/steps/{id}", signedIn, s.changeStep)
	s.handle("DELETE /api/v1/steps/{id}", signedIn, s.removeStep)
	s.handle("GET /api/v1/memory/{id}/routes", signedIn, s.routesOfKept)
}

// nextMost is how many kept things a route suggests.
const nextMost = 3

var (
	errCarried = &failure{http.StatusBadRequest, "route",
		"A title has 1 to 200 characters; a thought or a why at most 4000; an article supports, deepens or contradicts it."}
	errTwice = &failure{http.StatusConflict, "twice", "This article is already in the route."}
)

func routeErr(err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	case errors.Is(err, store.ErrRoute):
		return errCarried
	case errors.Is(err, store.ErrTwice):
		return errTwice
	}
	return err
}

// routeView is a route read on its own.
type routeView struct {
	Route *store.Route `json:"route"`
	Steps []store.Step `json:"steps"`
	// Next are kept things that could continue it, best first.
	Next []store.Kept `json:"next"`
}

func (s *Server) routeOf(ctx context.Context, id int64) (*routeView, error) {
	q, steps, err := s.Store.RouteOne(ctx, id)
	if err != nil {
		return nil, routeErr(err)
	}
	next, err := s.continues(ctx, q, steps)
	if err != nil {
		return nil, err
	}
	return &routeView{q, steps, next}, nil
}

// continues finds kept things that could continue a route: those that speak of its words, and those closest to the
// articles in it. A route crosses subjects, so neither is enough alone.
func (s *Server) continues(ctx context.Context, q *store.Route, steps []store.Step) ([]store.Kept, error) {
	in := map[int64]bool{}
	for _, st := range steps {
		if st.Kept != nil {
			in[st.Kept.ID] = true
		}
	}
	byWords, err := s.findKept(ctx, q.Title, nextMost+len(in))
	if err != nil {
		return nil, err
	}
	var byArticles []int64
	if len(in) > 0 {
		e := s.embedder(ctx)
		kept, err := s.Store.KeptVectors(ctx, e.Name())
		if err != nil {
			return nil, err
		}
		var mine [][]float32
		for _, k := range kept {
			if in[k.ID] {
				mine = append(mine, embed.Decode(k.Vec))
			}
		}
		score := map[int64]float32{}
		for _, k := range kept {
			if best := closest(embed.Decode(k.Vec), mine); !in[k.ID] && best >= near(e) {
				score[k.ID] = best
				byArticles = append(byArticles, k.ID)
			}
		}
		sort.SliceStable(byArticles, func(i, j int) bool { return score[byArticles[i]] > score[byArticles[j]] })
	}
	ids := slices.DeleteFunc(fuseIDs(len(byWords)+len(byArticles), byWords, byArticles), func(id int64) bool { return in[id] })
	next := []store.Kept{}
	for _, id := range ids[:min(nextMost, len(ids))] {
		k, err := s.Store.KeptOne(ctx, id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		k.Content, k.Marks = "", []store.Mark{}
		next = append(next, *k)
	}
	return next, nil
}

// closest is how close a vector is to the closest of others.
func closest(v []float32, others [][]float32) float32 {
	var best float32
	for _, o := range others {
		best = max(best, embed.Dot(v, o))
	}
	return best
}

// routeFor is a route beside a kept thing: whether the thing is already in it.
type routeFor struct {
	store.Route
	In bool `json:"in"`
}

// routesFor lists the routes, those whose articles are closest to a kept thing first, then the last changed.
func (s *Server) routesFor(ctx context.Context, keptID int64) ([]routeFor, error) {
	k, err := s.Store.KeptOne(ctx, keptID)
	if err != nil {
		return nil, routeErr(err)
	}
	all, err := s.Store.Routes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]routeFor, len(all))
	if len(all) == 0 {
		return out, nil
	}
	articles, err := s.Store.RouteArticles(ctx)
	if err != nil {
		return nil, err
	}
	model := s.embedder(ctx).Name()
	kept, err := s.Store.KeptVectors(ctx, model)
	if err != nil {
		return nil, err
	}
	vecs := map[int64][]float32{}
	for _, v := range kept {
		vecs[v.ID] = embed.Decode(v.Vec)
	}
	if vecs[keptID] == nil { // just kept: its article has a vector already
		err := s.Store.VectorsOf(ctx, model, []int64{k.ItemID}, func(_ int64, vec, _ []byte) { vecs[keptID] = embed.Decode(vec) })
		if err != nil {
			return nil, err
		}
	}
	score := map[int64]float32{}
	for i, q := range all {
		out[i] = routeFor{q, slices.Contains(articles[q.ID], keptID)}
		if me := vecs[keptID]; me != nil {
			var theirs [][]float32
			for _, id := range articles[q.ID] {
				if v := vecs[id]; v != nil {
					theirs = append(theirs, v)
				}
			}
			score[q.ID] = closest(me, theirs)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i].ID] > score[out[j].ID] })
	return out, nil
}

func (s *Server) listRoutes(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	all, err := s.Store.Routes(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"routes": all})
	return nil
}

func (s *Server) routesOfKept(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	all, err := s.routesFor(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"routes": all})
	return nil
}

func (s *Server) addRoute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Title  string `json:"title"`
		Answer string `json:"answer"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	id, err := s.Store.AddRoute(r.Context(), in.Title, in.Answer, "", s.Now())
	if err != nil {
		return routeErr(err)
	}
	return s.answerRoute(w, r, http.StatusCreated, id)
}

func (s *Server) answerRoute(w http.ResponseWriter, r *http.Request, status int, id int64) error {
	q, err := s.routeOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, status, q)
	return nil
}

func (s *Server) oneRoute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	return s.answerRoute(w, r, http.StatusOK, id)
}

func (s *Server) changeRoute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Title string `json:"title"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ChangeRoute(r.Context(), id, in.Title, s.Now()); err != nil {
		return routeErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeRoute(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.RemoveRoute(r.Context(), id); err != nil {
		return routeErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) addStep(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		KeptID int64  `json:"keptId"`
		Bond   string `json:"bond"`
		Text   string `json:"text"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.AddStep(r.Context(), id, in.KeptID, in.Bond, in.Text, "", s.Now()); err != nil {
		return routeErr(err)
	}
	return s.answerRoute(w, r, http.StatusCreated, id)
}

func (s *Server) changeStep(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var in struct {
		Bond *string `json:"bond"`
		Text *string `json:"text"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ChangeStep(r.Context(), id, in.Bond, in.Text, "", s.Now()); err != nil {
		return routeErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeStep(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.Store.RemoveStep(r.Context(), id, s.Now()); err != nil {
		return routeErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
