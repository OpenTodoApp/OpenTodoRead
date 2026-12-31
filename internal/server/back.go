package server

import (
	"cmp"
	"context"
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
	// Back after days away, what they were reading before they left is still offered.
	left := now
	if gone, err := s.away(ctx); err != nil {
		return nil, err
	} else if gone != nil {
		left = gone.from
	}
	return s.Store.Halfway(ctx, left.AddDate(0, 0, -halfwayDays), now, halfwayMost)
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

// marksOfToday are n of the person's highlights, of a category when one is given. Up to half are those they want to be
// asked and that rested enough; then those older than a week, shuffled anew every day, so that the same ones come back
// all day and others tomorrow. What rests, by their word, is not among them: there is no pile of what was missed.
func (s *Server) marksOfToday(ctx context.Context, n int, category string) ([]store.Mark, error) {
	if n < 1 || n > givenBackMost {
		return nil, errUnclear
	}
	now := s.Now()
	refs, err := s.Store.MarkRefs(ctx, category, now)
	if err != nil {
		return nil, err
	}
	draw := drawOf(now)
	recent := func(m store.MarkRef) int {
		if now.Sub(m.When) < givenBackAge {
			return 1
		}
		return 0
	}
	slices.SortFunc(refs, func(a, b store.MarkRef) int {
		return cmp.Or(cmp.Compare(recent(a), recent(b)), cmp.Compare(draw(strconv.FormatInt(a.ID, 10)), draw(strconv.FormatInt(b.ID, 10))))
	})
	asked := []store.MarkRef{}
	others := refs[:0:0]
	for _, m := range refs {
		if m.Asked && m.Due && len(asked) < (n+1)/2 {
			asked = append(asked, m)
		} else {
			others = append(others, m)
		}
	}
	refs = append(asked, others...)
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
	marks, err := s.marksOfToday(r.Context(), n, r.URL.Query().Get("category"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"marks": marks})
	return nil
}
