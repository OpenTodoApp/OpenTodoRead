package server

import (
	"context"
	"errors"
	"net/http"
	"sort"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// How the five are chosen, said plainly and open to change (OpenSpec change five-explained): how much each signal
// weighs for the person, and what the reader learned from their corrections, source by source.
func (s *Server) howRoutes() {
	s.handle("GET /api/v1/today/how", signedIn, s.how)
	s.handle("PUT /api/v1/today/signals", signedIn, s.setSignals)
}

type signalWeight struct {
	Kind   string  `json:"kind"`
	Weight float64 `json:"weight"`
}

// learned is what the reader learned of a source: its weight in the five (from -2 to 2, set by the person or by a
// proposal they took), and how many times they said more or less of its articles in the last 30 days.
type learned struct {
	SourceID string  `json:"sourceId"`
	Source   string  `json:"source"`
	Weight   int     `json:"weight"`
	More     int     `json:"more"`
	Less     int     `json:"less"`
	Effect   float64 `json:"effect"`
}

type howView struct {
	Signals []signalWeight `json:"signals"`
	Learned []learned      `json:"learned"`
	Prompt  string         `json:"prompt"`
	AI      bool           `json:"ai"`
}

func (s *Server) howOf(ctx context.Context, userID string) (howView, error) {
	out := howView{Signals: []signalWeight{}, Learned: []learned{}}
	mult, err := s.Store.PickSignals(ctx, userID)
	if err != nil {
		return out, err
	}
	for _, k := range store.SignalKinds {
		out.Signals = append(out.Signals, signalWeight{k, mult[k]})
	}
	subs, err := s.Store.Subscriptions(ctx, userID)
	if err != nil {
		return out, err
	}
	weights, err := s.Store.PickWeights(ctx, userID)
	if err != nil {
		return out, err
	}
	fb, err := s.Store.Feedbacks(ctx, userID, s.Now().Add(-feedbackWindow))
	if err != nil {
		return out, err
	}
	more, less := map[string]int{}, map[string]int{}
	for _, f := range fb {
		if f.More {
			more[f.SourceID]++
		} else {
			less[f.SourceID]++
		}
	}
	for _, sub := range subs {
		w := weights[sub.ID].N
		if w == 0 && more[sub.ID] == 0 && less[sub.ID] == 0 {
			continue
		}
		said := max(-2, min(2, 0.5*float64(more[sub.ID]-less[sub.ID])))
		out.Learned = append(out.Learned, learned{sub.ID, sub.Name, w, more[sub.ID], less[sub.ID], 3*float64(w) + said})
	}
	sort.SliceStable(out.Learned, func(i, j int) bool { return out.Learned[i].Effect > out.Learned[j].Effect })
	if out.Prompt, err = s.Store.PickPrompt(ctx, userID); err != nil {
		return out, err
	}
	_, out.AI, err = s.loadAI(ctx)
	return out, err
}

func (s *Server) how(w http.ResponseWriter, r *http.Request, v *visitor) error {
	out, err := s.howOf(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

var errSignal = &failure{http.StatusBadRequest, "signal", "A signal is one of covered, echo, taste, rule, recent, weighing from 0 (off) to 2 (twice)."}

func (s *Server) weigh(ctx context.Context, userID string, in map[string]float64) (howView, error) {
	if err := s.Store.SetPickSignals(ctx, userID, in); errors.Is(err, store.ErrSignal) {
		return howView{}, errSignal
	} else if err != nil {
		return howView{}, err
	}
	return s.howOf(ctx, userID)
}

func (s *Server) setSignals(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in map[string]float64
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.weigh(r.Context(), v.user.ID, in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}
