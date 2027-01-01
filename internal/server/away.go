package server

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"slices"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Coming back after days away (OpenSpec change welcome-back): the five are chosen from the whole time the person was not
// there, and the rest can be skipped at once.

const (
	// awayAfter is how long the person has to be away: no longer than the days the five look back at anyway.
	awayAfter = pickWindow
	// hereEvery is how often it is written down that the person is here.
	hereEvery = time.Hour
	// mostAwayDays is the longest time that can be asked for.
	mostAwayDays = 365

	presenceSetting    = "presence"
	welcomeBackSetting = "welcome_back" // on
)

var (
	errAwayDays = &failure{http.StatusBadRequest, "days", "days is how many days to look back at, from 1 to 365."}
	errNotAway  = &failure{http.StatusConflict, "not_away", "There are no days away to skip the rest of. Give days to choose the five from the last ones."}
)

// presence is when the person was last here, and the time they were away before they came back, in Unix seconds.
type presence struct {
	Seen int64 `json:"seen"`
	From int64 `json:"from,omitempty"`
	To   int64 `json:"to,omitempty"`
	// Asked is whether they, or an agent, named the days: then it holds also with the switch off.
	Asked bool `json:"asked,omitempty"`
}

// absence is the time the person was away.
type absence struct{ from, to time.Time }

// awayView is what the app says of it. Rest is how many articles of that time skipping the rest would skip.
type awayView struct {
	Since string `json:"since"`
	Until string `json:"until"`
	Days  int    `json:"days"`
	Rest  int    `json:"rest"`
}

func (a *absence) view(rest int) *awayView {
	return &awayView{Since: a.from.UTC().Format(time.RFC3339), Until: a.to.UTC().Format(time.RFC3339),
		Days: int(math.Round(a.to.Sub(a.from).Hours() / 24)), Rest: rest}
}

func (s *Server) presence(ctx context.Context) (p presence, err error) {
	raw, err := s.Store.Setting(ctx, presenceSetting)
	if errors.Is(err, store.ErrNotFound) {
		return p, nil
	} else if err != nil {
		return p, err
	}
	_ = json.Unmarshal(raw, &p) // a broken value is a person never seen
	return p, nil
}

func (s *Server) setPresence(ctx context.Context, p presence) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, presenceSetting, raw)
}

// isHere notes that the person opened Today, and, when they were away for days, how long. What they did with an article
// elsewhere, such as in another reading app, counts as being here.
func (s *Server) isHere(ctx context.Context) error {
	p, err := s.presence(ctx)
	if err != nil {
		return err
	}
	now := s.Now()
	last := time.Unix(p.Seen, 0)
	if now.Sub(last) < hereEvery {
		return nil
	}
	if now.Sub(last) > awayAfter {
		touched, err := s.Store.LastTouched(ctx)
		if err != nil {
			return err
		}
		if touched.After(last) {
			last = touched
		}
		// Someone never seen did not come back.
		if last.Unix() > 0 && now.Sub(last) > awayAfter {
			p.From, p.To, p.Asked = last.Unix(), now.Unix(), false
		}
	}
	p.Seen = now.Unix()
	return s.setPresence(ctx, p)
}

// lookBack takes the last days as time away, whether the person was here or not.
func (s *Server) lookBack(ctx context.Context, days int) error {
	if days < 1 || days > mostAwayDays {
		return errAwayDays
	}
	p, err := s.presence(ctx)
	if err != nil {
		return err
	}
	now := s.Now()
	p.From, p.To, p.Asked = now.AddDate(0, 0, -days).Unix(), now.Unix(), true
	return s.setPresence(ctx, p)
}

// away is the time the person was away, for as long as a choice of the day stands after they came back; nil on any other
// day.
func (s *Server) away(ctx context.Context) (*absence, error) {
	p, err := s.presence(ctx)
	if err != nil || p.To == 0 || s.Now().Sub(time.Unix(p.To, 0)) > pickFresh {
		return nil, err
	}
	if !p.Asked {
		if on, err := s.shows(ctx, welcomeBackSetting, true); err != nil || !on {
			return nil, err
		}
	}
	return &absence{time.Unix(p.From, 0), time.Unix(p.To, 0)}, nil
}

// bestOfAway are the ids of the best articles that arrived since the person left, one for each piece of news. There can be
// thousands: all are rated by the little that takes, and only these are read whole.
func (s *Server) bestOfAway(ctx context.Context, r *rater) ([]int64, error) {
	once, err := s.newsOnce(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.Store.Arrivals(ctx, store.Query{Unread: true, Unopened: true, Once: once, Now: r.now, Fetched: r.away.from})
	if err != nil {
		return nil, err
	}
	var ids []int64
	told := map[int64]bool{}
	for _, c := range r.rate(list) {
		if story := c.item.Story(); story != 0 {
			if told[story] {
				continue
			}
			told[story] = true
		}
		if ids = append(ids, c.item.ID); len(ids) == candidatePool {
			break
		}
	}
	return ids, nil
}

// nextOfAway leaves out of the candidates what was chosen since the person came back, so that five more are others; all of
// them when nothing else is left.
func (s *Server) nextOfAway(ctx context.Context, all []candidate) ([]candidate, error) {
	gone, err := s.away(ctx)
	if err != nil || gone == nil {
		return all, err
	}
	picks, err := s.Store.Picks(ctx)
	if err != nil || len(picks) == 0 || picks[0].PickedAt.Before(gone.to) {
		return all, err
	}
	chosen := idsOfPicks(picks)
	next := slices.DeleteFunc(slices.Clone(all), func(c candidate) bool { return onNewsOf(&c.item, chosen) })
	if len(next) == 0 {
		return all, nil
	}
	return next, nil
}

func idsOfPicks(picks []store.Pick) map[int64]bool {
	ids := map[int64]bool{}
	for _, p := range picks {
		ids[p.ItemID] = true
	}
	return ids
}

// restOf are the articles that arrived while the person was away and nobody touched, but the five and what is on their
// news. Podcasts have a place of their own, and their episodes stay.
func (s *Server) restOf(ctx context.Context, gone *absence) ([]int64, error) {
	ids, err := s.Store.ListIDs(ctx, store.Query{Unread: true, Untouched: true, Now: s.Now(), Fetched: gone.from, Until: gone.to}, math.MaxInt)
	if err != nil {
		return nil, err
	}
	picks, err := s.Store.Picks(ctx)
	if err != nil {
		return nil, err
	}
	chosen := idsOfPicks(picks)
	stay := make([]int64, 0, len(chosen))
	for id := range chosen {
		stay = append(stay, id)
	}
	if stay, err = s.Store.SameNews(ctx, stay); err != nil {
		return nil, err
	}
	for _, id := range stay {
		chosen[id] = true
	}
	return slices.DeleteFunc(ids, func(id int64) bool { return chosen[id] }), nil
}

// skipRest skips the rest, which can be taken back as any change to many articles.
func (s *Server) skipRest(ctx context.Context) (out itemsChanged, err error) {
	gone, err := s.away(ctx)
	if err != nil {
		return out, err
	}
	if gone == nil {
		return out, errNotAway
	}
	ids, err := s.restOf(ctx, gone)
	if err != nil || len(ids) == 0 {
		return out, err
	}
	n, _, undo, err := s.Store.ChangeItems(ctx, store.Bulk{IDs: ids, Do: store.DoSkip}, s.Now())
	if err != nil {
		return out, err
	}
	out = itemsChanged{Changed: n, Undo: s.canUndo(s.restoring(undo))}
	s.changedMany(store.DoSkip)
	return out, nil
}

func (s *Server) skipRestOf(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	// Whoever asked may go on to something else: what was begun is done, and can be taken back.
	out, err := s.skipRest(context.WithoutCancel(r.Context()))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}
