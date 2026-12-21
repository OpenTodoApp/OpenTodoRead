package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"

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
	// Next are the ways on from its last article: kept things that could come next.
	Next []wayOn `json:"next"`
}

// wayOn is a kept thing that could continue a route: near (close to it), side (close to its last article, in another
// category) or far (little in common with its last article).
type wayOn struct {
	Kind string     `json:"kind"`
	Kept store.Kept `json:"kept"`
}

// routeOf reads a route; turn asks for other ways on than the first ones.
func (s *Server) routeOf(ctx context.Context, id int64, turn int) (*routeView, error) {
	q, steps, err := s.Store.RouteOne(ctx, id)
	if err != nil {
		return nil, routeErr(err)
	}
	next, err := s.waysOn(ctx, q, steps, turn)
	if err != nil {
		return nil, err
	}
	return &routeView{q, steps, next}, nil
}

// The ways on turn among this many of the best of each kind.
const wayTurns = 5

// waysOn finds what could come next in a route. What is near speaks of its words or is close to the articles in it
// (a route crosses subjects, so neither is enough alone); a route without articles has only such ways.
func (s *Server) waysOn(ctx context.Context, q *store.Route, steps []store.Step, turn int) ([]wayOn, error) {
	in := map[int64]bool{}
	var last *store.StepKept
	for _, st := range steps {
		if st.Kept != nil {
			in[st.Kept.ID], last = true, st.Kept
		}
	}
	byWords, err := s.findKept(ctx, q.Title, 3*wayTurns+len(in))
	if err != nil {
		return nil, err
	}
	var byArticles, byLast []int64
	if last != nil {
		e := s.embedder(ctx)
		kept, err := s.Store.KeptVectors(ctx, e.Name())
		if err != nil {
			return nil, err
		}
		var mine [][]float32
		var end []float32
		for _, k := range kept {
			if in[k.ID] {
				mine = append(mine, embed.Decode(k.Vec))
			}
			if k.ID == last.ID {
				end = embed.Decode(k.Vec)
			}
		}
		toRoute, toLast := map[int64]float32{}, map[int64]float32{}
		for _, k := range kept {
			if in[k.ID] {
				continue
			}
			v := embed.Decode(k.Vec)
			if best := closest(v, mine); best >= near(e) {
				toRoute[k.ID] = best
				byArticles = append(byArticles, k.ID)
			}
			if end != nil {
				toLast[k.ID] = embed.Dot(v, end)
				byLast = append(byLast, k.ID)
			}
		}
		sort.SliceStable(byArticles, func(i, j int) bool { return toRoute[byArticles[i]] > toRoute[byArticles[j]] })
		sort.SliceStable(byLast, func(i, j int) bool { return toLast[byLast[i]] > toLast[byLast[j]] })
	}
	byRoute := slices.DeleteFunc(fuseIDs(len(byWords)+len(byArticles), byWords, byArticles), func(id int64) bool { return in[id] })

	next := []wayOn{}
	// take adds one of the first few of ids that are not taken and fit, the turn-th.
	take := func(kind string, ids []int64, fits func(*store.Kept) bool) error {
		var few []*store.Kept
		for _, id := range ids {
			if len(few) == wayTurns {
				break
			}
			if slices.ContainsFunc(next, func(w wayOn) bool { return w.Kept.ID == id }) {
				continue
			}
			k, err := s.Store.KeptOne(ctx, id)
			if errors.Is(err, store.ErrNotFound) {
				continue // forgotten in the meantime
			} else if err != nil {
				return err
			}
			if fits == nil || fits(k) {
				few = append(few, k)
			}
		}
		if len(few) == 0 {
			return nil
		}
		k := few[turn%len(few)]
		k.Content = ""
		if len(k.Marks) > 1 {
			k.Marks = k.Marks[:1] // the first says what the person saw in it
		}
		next = append(next, wayOn{kind, *k})
		return nil
	}
	if last == nil {
		// Three at a time, so that a turn shows three others.
		for i := range 3 {
			if len(byRoute) == 0 {
				break
			}
			turn := (3*turn + i) % len(byRoute)
			if err := take("near", byRoute[turn:turn+1], nil); err != nil {
				return nil, err
			}
		}
		return next, nil
	}
	if err := take("near", byRoute, nil); err != nil {
		return nil, err
	}
	top := func(category string) string { root, _, _ := strings.Cut(category, "/"); return root }
	if err := take("side", byLast, func(k *store.Kept) bool { return top(k.Category) != top(last.Category) }); err != nil {
		return nil, err
	}
	slices.Reverse(byLast)
	return next, take("far", byLast, nil)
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
	q, err := s.routeOf(r.Context(), id, 0)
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
	turn := 0
	if raw := r.URL.Query().Get("turn"); raw != "" {
		if turn, err = strconv.Atoi(raw); err != nil || turn < 0 || turn > 1000 {
			return errCarried
		}
	}
	q, err := s.routeOf(r.Context(), id, turn)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, q)
	return nil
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
		Place  *int   `json:"place"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.AddStep(r.Context(), id, in.KeptID, in.Bond, in.Text, in.Place, "", s.Now()); err != nil {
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
		Bond  *string `json:"bond"`
		Text  *string `json:"text"`
		Place *int    `json:"place"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ChangeStep(r.Context(), id, store.StepChange{Bond: in.Bond, Text: in.Text, Place: in.Place}, "", s.Now()); err != nil {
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
