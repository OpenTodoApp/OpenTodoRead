package server

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Trying what the person asks of the AI that chooses their five (OpenSpec change try-your-words): the five it would
// choose today, with why, and what would change. Nothing is saved.

// triedFor is how long what was tried is what "choose again" takes for the same request, so the person gets the five
// they saw and the AI is not paid for twice.
const triedFor = 10 * time.Minute

var errNoPrompt = &failure{http.StatusBadRequest, "prompt", "Say first what you want to read."}

type triedPick struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
	Why    string `json:"why"`
	// Now is whether it is among today's five already.
	Now bool `json:"now"`
}

type leavingPick struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

type triedView struct {
	Picks []triedPick `json:"picks"`
	// Leaving are those of today, still to read, that it would not choose.
	Leaving []leavingPick `json:"leaving"`
}

// lastTried is the last request tried and what the AI chose by it.
type lastTried struct {
	mu           sync.Mutex
	prompt, lang string
	picks        []store.Pick
	at           time.Time
}

func (t *lastTried) keep(prompt, l string, picks []store.Pick, at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prompt, t.lang, t.picks, t.at = prompt, l, picks, at
}

// take gives what was just tried with this request, once; nil when it was another one, some time ago, or when one of
// its articles is no longer a candidate (read or refused since).
func (t *lastTried) take(prompt, l string, all []candidate, now time.Time) []store.Pick {
	t.mu.Lock()
	defer t.mu.Unlock()
	picks := t.picks
	if picks == nil || t.prompt != prompt || t.lang != l || now.Sub(t.at) > triedFor {
		return nil
	}
	t.picks = nil
	for _, p := range picks {
		if !slices.ContainsFunc(all, func(c candidate) bool { return c.item.ID == p.ItemID }) {
			return nil
		}
	}
	return picks
}

func (s *Server) tryTodayPrompt(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Prompt string `json:"prompt"`
		Lang   string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.tryPrompt(r.Context(), v, in.Prompt, lang(in.Lang))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// tryPrompt is what the AI would choose now by this request, or by the saved one when it is empty.
func (s *Server) tryPrompt(ctx context.Context, v *visitor, prompt, l string) (triedView, error) {
	out := triedView{Picks: []triedPick{}, Leaving: []leavingPick{}}
	prompt = strings.TrimSpace(prompt)
	if len([]rune(prompt)) > store.MaxPickPrompt {
		return out, errQuestion
	}
	if prompt == "" {
		saved, err := s.Store.PickPrompt(ctx)
		if err != nil {
			return out, err
		}
		if prompt = saved; prompt == "" {
			return out, errNoPrompt
		}
	}
	all, err := s.candidates(ctx, l)
	if err != nil || len(all) == 0 {
		return out, err
	}
	picks, err := s.chooseByAI(ctx, v, l, prompt, all[:min(len(all), pickPool)])
	if err != nil {
		return out, err
	}
	if len(picks) == 0 {
		return out, errAI
	}
	s.tried.keep(prompt, l, picks, s.Now())
	today, err := s.Store.Picks(ctx)
	if err != nil {
		return out, err
	}
	among := func(list []store.Pick, id int64) bool {
		return slices.ContainsFunc(list, func(p store.Pick) bool { return p.ItemID == id })
	}
	byID := map[int64]store.Item{}
	for _, c := range all {
		byID[c.item.ID] = c.item
	}
	for _, p := range picks {
		it := byID[p.ItemID]
		out.Picks = append(out.Picks, triedPick{it.ID, it.Title, it.SourceName, p.Why, among(today, it.ID)})
	}
	for _, p := range today {
		// One read or put off is no candidate: it has been dealt with, and does not leave.
		if it, open := byID[p.ItemID]; open && !among(picks, p.ItemID) {
			out.Leaving = append(out.Leaving, leavingPick{it.ID, it.Title, it.SourceName})
		}
	}
	return out, nil
}
