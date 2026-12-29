package server

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What is lined up to hear, episodes and articles together (OpenSpec: listening, "A queue"). The server keeps the order;
// what is playing is each device's own, and says what comes next to it.
func (s *Server) queueRoutes() {
	s.handle("GET /api/v1/queue", signedIn, s.getQueue)
	s.handle("POST /api/v1/queue", signedIn, s.addToQueue)
	s.handle("PUT /api/v1/queue", signedIn, s.putQueue)
	s.handle("DELETE /api/v1/queue/{id}", signedIn, s.leaveQueue)
	s.handle("POST /api/v1/queue/fill", signedIn, s.fillQueue)
}

var (
	errQueue     = &failure{http.StatusBadRequest, "queue", "Give the ids of articles, or a number of minutes from 5 to 600."}
	errQueueItem = &failure{http.StatusNotFound, "queue_item", "One of these is not here, or has nothing to hear. Nothing was added."}
	errQueueFull = &failure{http.StatusUnprocessableEntity, "queue_full", "The queue holds " + strconv.Itoa(store.QueueMost) + " at most."}
)

// queueIn is what goes in the queue: after the item After, at the start with 0, at the end without it. What is there
// already moves.
type queueIn struct {
	IDs   []int64 `json:"ids"`
	After *int64  `json:"after"`
}

// changeQueue changes the ids in the queue, and answers what is then in it.
func (s *Server) changeQueue(ctx context.Context, change func([]int64) []int64) ([]store.Item, error) {
	err := s.Store.ChangeQueue(ctx, s.Now(), change)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, errQueueItem
	case errors.Is(err, store.ErrTooMany):
		return nil, errQueueFull
	case err != nil:
		return nil, err
	}
	return s.Store.Queue(ctx)
}

// once are the ids without those said twice; false when there is none, or too many.
func once(ids []int64) ([]int64, bool) {
	out := make([]int64, 0, min(len(ids), store.QueueMost))
	seen := map[int64]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out, len(out) > 0 && len(out) <= store.QueueMost
}

func (s *Server) lineUp(ctx context.Context, in queueIn) ([]store.Item, error) {
	ids, ok := once(in.IDs)
	if !ok {
		return nil, errQueue
	}
	return s.changeQueue(ctx, func(was []int64) []int64 {
		rest := slices.DeleteFunc(slices.Clone(was), func(id int64) bool { return slices.Contains(ids, id) })
		at := len(rest)
		if in.After != nil {
			// After what is not there, or is itself being moved: at the start.
			at = slices.Index(rest, *in.After) + 1
		}
		return slices.Insert(rest, at, ids...)
	})
}

// fill lines up, after the others, episodes that fit in some minutes: those half heard, then the newest nobody started.
func (s *Server) fill(ctx context.Context, minutes int) ([]store.Item, error) {
	if minutes < 5 || minutes > 600 {
		return nil, errQueue
	}
	half, err := s.Store.Items(ctx, store.Query{Now: s.Now(), Heard: true, Limit: 200})
	if err != nil {
		return nil, err
	}
	fresh, err := s.Store.Items(ctx, store.Query{Now: s.Now(), Unread: true, Episodes: true, Limit: 200})
	if err != nil {
		return nil, err
	}
	return s.changeQueue(ctx, func(was []int64) []int64 {
		left := minutes * 60
		for _, it := range append(half, fresh...) {
			long := it.Seconds - it.Heard
			if it.Seconds > 0 && long <= left && len(was) < store.QueueMost && !slices.Contains(was, it.ID) {
				was, left = append(was, it.ID), left-long
			}
		}
		return was
	})
}

func (s *Server) answerQueue(w http.ResponseWriter, list []store.Item, err error) error {
	if err != nil {
		return err
	}
	views := make([]itemView, len(list))
	for i := range list {
		views[i] = itemOf(&list[i])
	}
	s.answer(w, http.StatusOK, map[string]any{"items": views})
	return nil
}

func (s *Server) getQueue(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	list, err := s.Store.Queue(r.Context())
	return s.answerQueue(w, list, err)
}

func (s *Server) addToQueue(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in queueIn
	if err := read(r, &in); err != nil {
		return err
	}
	list, err := s.lineUp(r.Context(), in)
	return s.answerQueue(w, list, err)
}

// putQueue makes the queue these ids, in this order; none empties it.
func (s *Server) putQueue(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ids, ok := once(in.IDs)
	if in.IDs == nil || !ok && len(ids) > 0 {
		return errQueue
	}
	list, err := s.changeQueue(r.Context(), func([]int64) []int64 { return ids })
	return s.answerQueue(w, list, err)
}

// leaveQueue takes one out. It is neither heard nor read for that, and one that is not there is no mistake.
func (s *Server) leaveQueue(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	list, err := s.changeQueue(r.Context(), without(id))
	return s.answerQueue(w, list, err)
}

func without(ids ...int64) func([]int64) []int64 {
	return func(was []int64) []int64 {
		return slices.DeleteFunc(was, func(id int64) bool { return slices.Contains(ids, id) })
	}
}

func (s *Server) fillQueue(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Minutes int `json:"minutes"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	list, err := s.fill(r.Context(), in.Minutes)
	return s.answerQueue(w, list, err)
}

// queueForMCP is what the tool change_queue does, one thing at a time.
func (s *Server) queueForMCP(ctx context.Context, in struct {
	Add, Remove, Set []int64
	After            *int64
	Fill             int
}) ([]store.Item, error) {
	asked := 0
	for _, on := range []bool{in.Add != nil, in.Remove != nil, in.Set != nil, in.Fill != 0} {
		if on {
			asked++
		}
	}
	if asked != 1 {
		return nil, errQueue
	}
	switch {
	case in.Add != nil:
		return s.lineUp(ctx, queueIn{IDs: in.Add, After: in.After})
	case in.Remove != nil:
		return s.changeQueue(ctx, without(in.Remove...))
	case in.Fill != 0:
		return s.fill(ctx, in.Fill)
	}
	ids, ok := once(in.Set)
	if !ok && len(ids) > 0 {
		return nil, errQueue
	}
	return s.changeQueue(ctx, func([]int64) []int64 { return ids })
}
