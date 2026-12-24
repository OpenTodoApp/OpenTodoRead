package server

import (
	"cmp"
	"context"
	"encoding/binary"
	"hash/fnv"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What comes back to the person by itself, without a search (OpenSpec change calm-reading): what they left halfway, and
// a few of the things they highlighted, others every day.
func (s *Server) backRoutes() {
	s.handle("GET /api/v1/halfway", signedIn, s.halfway)
	s.handle("GET /api/v1/memory/given-back", signedIn, s.givenBack)
}

const (
	// halfwayDays is how long something left halfway is offered: after that the person has let it go.
	halfwayDays = 14
	halfwayMost = 10
	// givenBackAge is how old a highlight is before it comes back ahead of the others: a newer one is still fresh in mind.
	givenBackAge  = 7 * 24 * time.Hour
	givenBackMost = 20
)

func (s *Server) halfwayItems(ctx context.Context) ([]store.Item, error) {
	now := s.Now()
	return s.Store.Halfway(ctx, now.AddDate(0, 0, -halfwayDays), now, halfwayMost)
}

func (s *Server) halfway(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.halfwayItems(r.Context())
	if err != nil {
		return err
	}
	out := make([]itemView, len(list))
	for i := range list {
		out[i] = itemOf(&list[i])
	}
	s.answer(w, http.StatusOK, map[string]any{"items": out})
	return nil
}

// marksOfToday are n of the person's highlights: those older than a week first, shuffled anew every day, so that the
// same ones come back all day and others tomorrow.
func (s *Server) marksOfToday(ctx context.Context, n int) ([]store.Mark, error) {
	if n < 1 || n > givenBackMost {
		return nil, errUnclear
	}
	refs, err := s.Store.MarkRefs(ctx)
	if err != nil {
		return nil, err
	}
	now := s.Now()
	day := now.UTC().Format(time.DateOnly)
	draw := func(id int64) uint64 {
		h := fnv.New64a()
		_, _ = h.Write(binary.BigEndian.AppendUint64([]byte(day), uint64(id))) // #nosec G115 -- an id is positive
		return h.Sum64()
	}
	recent := func(m store.MarkRef) int {
		if now.Sub(m.When) < givenBackAge {
			return 1
		}
		return 0
	}
	slices.SortFunc(refs, func(a, b store.MarkRef) int {
		return cmp.Or(cmp.Compare(recent(a), recent(b)), cmp.Compare(draw(a.ID), draw(b.ID)))
	})
	ids := []int64{}
	for _, m := range refs[:min(n, len(refs))] {
		ids = append(ids, m.ID)
	}
	return s.Store.MarksByID(ctx, ids)
}

func (s *Server) givenBack(w http.ResponseWriter, r *http.Request, v *visitor) error {
	n := 5
	if l := r.URL.Query().Get("limit"); l != "" {
		var err error
		if n, err = strconv.Atoi(l); err != nil {
			return errUnclear
		}
	}
	marks, err := s.marksOfToday(r.Context(), n)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"marks": marks})
	return nil
}
