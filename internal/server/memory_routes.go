package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"time"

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
	errWays  = &failure{http.StatusBadRequest, "ways", "ways is how many kept things to suggest, 0 to 100."}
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
	// Next are kept things that could come next, from the closest to the farthest.
	Next []store.StepKept `json:"next"`
}

// Ways on are a few over the whole memory, so that an agent sees near and far; the app asks for more, for its slider.
const (
	someWays = 9
	mostWays = 100
)

// routeOf reads a route, with as many ways on as asked.
func (s *Server) routeOf(ctx context.Context, id int64, ways int) (*routeView, error) {
	q, steps, err := s.Store.RouteOne(ctx, id)
	if err != nil {
		return nil, routeErr(err)
	}
	next, err := s.waysOn(ctx, q, steps, ways)
	if err != nil {
		return nil, err
	}
	return &routeView{q, steps, next}, nil
}

// waysOn finds what could come next in a route: n kept things from the closest to the farthest, finer near the start,
// where the choice matters. First what speaks of its words or is close to an article in it (a route crosses subjects,
// so neither is enough alone); then all the others by how close they are to its last articles, or to its words when it
// has none.
func (s *Server) waysOn(ctx context.Context, q *store.Route, steps []store.Step, n int) ([]store.StepKept, error) {
	in := map[int64]bool{}
	var articles []int64
	for _, st := range steps {
		if st.Kept != nil {
			in[st.Kept.ID] = true
			articles = append(articles, st.Kept.ID)
		}
	}
	first, err := s.findKept(ctx, q.Title, 30+len(in))
	if err != nil {
		return nil, err
	}
	e := s.embedder(ctx)
	kept, err := s.Store.KeptVectors(ctx, e.Name())
	if err != nil {
		return nil, err
	}
	vecs := make(map[int64][]float32, len(kept))
	for _, k := range kept {
		vecs[k.ID] = embed.Decode(k.Vec)
	}
	var mine, from [][]float32
	for i, id := range articles {
		if v := vecs[id]; v != nil {
			mine = append(mine, v)
			if i >= len(articles)-3 {
				from = append(from, v)
			}
		}
	}
	if len(from) == 0 {
		// Without a model that answers, what the words found is all there is.
		ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		if v, err := e.Embed(ectx, []string{q.Title}); err == nil && len(v) == 1 {
			from = v
		}
	}
	toRoute, toHere := map[int64]float32{}, map[int64]float32{}
	var close, rest []int64
	for _, k := range kept {
		if in[k.ID] {
			continue
		}
		v := vecs[k.ID]
		if best := closest(v, mine); best >= near(e) {
			toRoute[k.ID] = best
			close = append(close, k.ID)
		}
		if len(from) > 0 {
			for i, f := range from {
				toHere[k.ID] += embed.Dot(v, f) * float32(i+1) // the last says most of where the route is going
			}
			rest = append(rest, k.ID)
		}
	}
	sort.SliceStable(close, func(i, j int) bool { return toRoute[close[i]] > toRoute[close[j]] })
	sort.SliceStable(rest, func(i, j int) bool { return toHere[rest[i]] > toHere[rest[j]] })
	var all []int64
	seen := map[int64]bool{}
	for _, id := range slices.Concat(fuseIDs(len(first)+len(close), first, close), rest) {
		if !in[id] && !seen[id] {
			seen[id] = true
			all = append(all, id)
		}
	}
	return s.Store.KeptBrief(ctx, spread(all, n))
}

// spread takes n of a ranked list, the first and the last included: one after the other at the start, then farther
// and farther apart.
func spread(ids []int64, n int) []int64 {
	if len(ids) <= n {
		return ids
	}
	out := make([]int64, 0, n)
	last := -1
	for i := range n {
		way := float64(i) / float64(max(1, n-1))
		// Never the same twice, and room left for those still to come.
		at := min(max(int(way*way*way*float64(len(ids)-1)), last+1), len(ids)-(n-i))
		out, last = append(out, ids[at]), at
	}
	return out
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
	if _, err := waysAsked(r); err != nil {
		return err
	}
	id, err := s.Store.AddRoute(r.Context(), in.Title, in.Answer, "", s.Now())
	if err != nil {
		return routeErr(err)
	}
	return s.answerRoute(w, r, http.StatusCreated, id)
}

// waysAsked is how many ways on a request asks for. A change that answers with the route takes it too.
func waysAsked(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("ways")
	if raw == "" {
		return someWays, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > mostWays {
		return 0, errWays
	}
	return n, nil
}

func (s *Server) answerRoute(w http.ResponseWriter, r *http.Request, status int, id int64) error {
	ways, err := waysAsked(r)
	if err != nil {
		return err
	}
	q, err := s.routeOf(r.Context(), id, ways)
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
		Place  *int   `json:"place"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if _, err := waysAsked(r); err != nil {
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
