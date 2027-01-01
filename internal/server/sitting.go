package server

import (
	"context"
	"math"
	"net/http"
	"slices"
	"strconv"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What fits in the time a person has (OpenSpec: reading, "What fits in the time one has"): articles to read, episodes and
// articles to hear, one after the other. The server only chooses, and keeps nothing: the app goes through it.
func (s *Server) sittingRoutes() {
	s.handle("GET /api/v1/sitting", signedIn, s.sitting)
}

const (
	sittingLeast, sittingMost = 5, 180
	// sittingPool is how many of each list are looked at, and sittingOthers how many of each kind are given to choose from.
	sittingPool, sittingOthers = 60, 30
	// partWorth is what a minute of a part is worth against one of something whole.
	partWorth = 0.75
	// spokenPerMinute is how many characters a voice says in a minute, as the app's (web/src/player/speech.ts).
	spokenPerMinute = 15 * 60
)

var errSitting = &failure{http.StatusBadRequest, "sitting", "Say how many minutes, from 5 to 180, and for: read, listen or both. A speed is from 0.5 to 3."}

// What a piece is there for, the strongest first.
const (
	whyBegun = "begun"
	whyLined = "lined"
	whyLater = "later"
	whyToday = "today"
	whyNew   = "new"
)

// sittingAsk is how much time there is, and for what.
type sittingAsk struct {
	Minutes int
	For     string
	// Speed is that the person hears at; Voice whether articles can be said to them.
	Speed float64
	Voice bool
}

// piece is one thing of a sitting.
type piece struct {
	item *store.Item
	// As says what is done with it: read or listen.
	As string
	// Minutes it takes here, and Of how many are left of it when that is only a part.
	Minutes, Of int
	// Long says that a part of it makes sense.
	Long bool
	Why  string
	// worth is how much a minute of it is wanted; group keeps out a second new one from its source.
	worth float64
	group string
}

type pieceView struct {
	Item    itemView `json:"item"`
	As      string   `json:"as"`
	Minutes int      `json:"minutes"`
	Of      int      `json:"of,omitempty"`
	Long    bool     `json:"long,omitempty"`
	Why     string   `json:"why"`
}

type sittingView struct {
	// Minutes asked for, and how many the pieces take.
	Minutes int         `json:"minutes"`
	Takes   int         `json:"takes"`
	Pieces  []pieceView `json:"pieces"`
	// Others are what could take the place of a piece, the most wanted first.
	Others []pieceView `json:"others"`
}

func (s *Server) sitting(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	q := r.URL.Query()
	in := sittingAsk{For: q.Get("for"), Voice: q.Get("voice") == "true"}
	var err error
	if in.Minutes, err = strconv.Atoi(q.Get("minutes")); err != nil {
		return errSitting
	}
	if v := q.Get("speed"); v != "" {
		if in.Speed, err = strconv.ParseFloat(v, 64); err != nil {
			return errSitting
		}
	}
	pieces, others, err := s.fits(r.Context(), in)
	if err != nil {
		return err
	}
	out := sittingView{Minutes: in.Minutes, Pieces: viewPieces(pieces), Others: viewPieces(others)}
	for _, p := range pieces {
		out.Takes += p.Minutes
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func viewPieces(list []piece) []pieceView {
	out := make([]pieceView, len(list))
	for i, p := range list {
		out[i] = pieceView{Item: itemOf(p.item), As: p.As, Minutes: p.Minutes, Of: p.Of, Long: p.Long, Why: p.Why}
		out[i].Item.Content = ""
	}
	return out
}

// fits are the pieces that fit, in the order to go through them, and others that could take the place of one.
func (s *Server) fits(ctx context.Context, in sittingAsk) (pieces, others []piece, err error) {
	if in.For == "" {
		in.For = "both"
	}
	if in.Speed == 0 {
		in.Speed = 1
	}
	if in.Minutes < sittingLeast || in.Minutes > sittingMost || !slices.Contains([]string{"read", "listen", "both"}, in.For) ||
		!(in.Speed >= 0.5 && in.Speed <= 3) {
		return nil, nil, errSitting
	}
	articles, err := s.toReadNow(ctx)
	if err != nil {
		return nil, nil, err
	}
	var episodes []piece
	if in.For != "read" && !s.Demo {
		if episodes, err = s.toHearNow(ctx, in.Speed); err != nil {
			return nil, nil, err
		}
	}
	var spoken []piece
	// Of both, articles are read while there is an episode to hear.
	if in.Voice && (in.For == "listen" || in.For == "both" && len(episodes) == 0) {
		spoken = aloud(articles, in.Speed)
	}
	var read, heard []piece
	switch in.For {
	case "read":
		read = fill(articles, in.Minutes)
	case "listen":
		heard = fill(slices.Concat(episodes, spoken), in.Minutes)
	default:
		read = fill(articles, (in.Minutes+1)/2)
		heard = fill(slices.Concat(episodes, notAmong(spoken, read)), in.Minutes-takes(read))
		// What listening leaves is for reading, which then is chosen again whole.
		if left := in.Minutes - takes(heard); left > (in.Minutes+1)/2 {
			read = fill(notAmong(articles, heard), left)
		}
	}
	pieces = slices.Concat(read, heard)
	var pools [][]piece
	if in.For != "listen" {
		pools = append(pools, articles)
	}
	if in.For != "read" {
		hear := slices.Concat(episodes, spoken)
		slices.SortStableFunc(hear, byWorth)
		pools = append(pools, hear)
	}
	for _, pool := range pools {
		free := notAmong(pool, pieces)
		free = slices.DeleteFunc(free, func(p piece) bool { return p.Minutes > in.Minutes && !p.Long })
		others = append(others, free[:min(len(free), sittingOthers)]...)
	}
	return pieces, others, nil
}

func takes(list []piece) (n int) {
	for _, p := range list {
		n += p.Minutes
	}
	return n
}

// notAmong are those of list that are not among the others.
func notAmong(list, others []piece) []piece {
	return slices.DeleteFunc(slices.Clone(list), func(p piece) bool {
		return slices.ContainsFunc(others, func(o piece) bool { return o.item.ID == p.item.ID })
	})
}

func byWorth(a, b piece) int {
	switch {
	case a.worth > b.worth:
		return -1
	case a.worth < b.worth:
		return 1
	}
	return 0
}

// pool gathers pieces, each piece of news once.
type pool struct {
	list  []piece
	taken map[int64]bool
}

func (p *pool) add(it *store.Item, one piece) {
	if onNewsOf(it, p.taken) {
		return
	}
	p.taken[it.ID] = true
	one.item = it
	if one.group == "" {
		one.group = strconv.FormatInt(it.ID, 10)
	}
	p.list = append(p.list, one)
}

// toReadNow are the articles that could be read now, the most wanted first.
func (s *Server) toReadNow(ctx context.Context) ([]piece, error) {
	now := s.Now()
	all := pool{taken: map[int64]bool{}}
	// A minute of each is worth less the further down it was in its list.
	add := func(it *store.Item, why string, worth float64, at int) {
		if it.Read || it.Size == 0 || it.HasAudio() || content.VideoID(it.URL) != "" || it.LaterUntil.After(now) {
			return
		}
		v := itemOf(it)
		p := piece{As: "read", Minutes: v.Minutes, Why: why, worth: max(worth-0.03*float64(at), worth/2)}
		if v.Left > 0 {
			p.Minutes, p.Long = v.Left, true
		}
		if why == whyNew || why == whyToday {
			p.group = it.SourceID
			// A feed that gives two lines of an article says nothing of how long it is.
			if it.Size < 700 {
				p.worth /= 2
			}
		}
		all.add(it, p)
	}
	shelf, err := s.listOnce(ctx, store.Query{Shelf: store.ShelfToRead, Now: now, Limit: sittingPool})
	if err != nil {
		return nil, err
	}
	for i := range shelf {
		if it := &shelf[i]; it.Place > 0 {
			add(it, whyBegun, 3, i)
		} else if !it.LaterAt.IsZero() {
			add(it, whyLater, 2.4, i)
		}
	}
	picks, err := s.Store.Picks(ctx)
	if err != nil {
		return nil, err
	}
	for i, p := range picks {
		if s.Now().Sub(p.PickedAt) > pickFresh {
			break
		}
		if it, err := s.Store.Item(ctx, p.ItemID); err == nil {
			add(it, whyToday, 2.2, i)
		}
	}
	best, err := s.candidates(ctx, "en")
	if err != nil {
		return nil, err
	}
	for i := range best[:min(len(best), sittingPool)] {
		add(&best[i].item, whyNew, 1.8, i)
	}
	slices.SortStableFunc(all.list, byWorth)
	return all.list, nil
}

// toHearNow are the episodes that could be heard now, the most wanted first.
func (s *Server) toHearNow(ctx context.Context, speed float64) ([]piece, error) {
	now := s.Now()
	all := pool{taken: map[int64]bool{}}
	lined, err := s.Store.Queue(ctx)
	if err != nil {
		return nil, err
	}
	lists := []struct {
		why   string
		worth float64
		q     store.Query
	}{
		{whyBegun, 3, store.Query{Heard: true}},
		{whyLined, 2.6, store.Query{}},
		{whyLater, 2.4, store.Query{Later: true, Search: "kind:podcast"}},
		{whyNew, 1.6, store.Query{Unread: true, Episodes: true}},
	}
	for _, l := range lists {
		list := lined
		if l.why != whyLined {
			l.q.Now, l.q.Limit = now, sittingPool
			if list, err = s.Store.Items(ctx, l.q); err != nil {
				return nil, err
			}
		}
		for i := range list[:min(len(list), sittingPool)] {
			it := &list[i]
			left := it.Seconds - it.Heard
			if it.Read || !it.HasAudio() || left <= 0 || it.LaterUntil.After(now) {
				continue
			}
			p := piece{As: "listen", Minutes: listening(left, speed), Long: true, Why: l.why, worth: max(l.worth-0.03*float64(i), l.worth/2)}
			if l.why == whyNew {
				p.group = it.SourceID
			}
			all.add(it, p)
		}
	}
	slices.SortStableFunc(all.list, byWorth)
	return all.list, nil
}

// listening is how many minutes some seconds of sound take at a speed.
func listening(seconds int, speed float64) int {
	return max(1, int(math.Ceil(float64(seconds)/60/speed)))
}

// aloud are the articles as a voice says them, which who listens wants less than what was made to be heard.
func aloud(articles []piece, speed float64) []piece {
	out := slices.Clone(articles)
	for i := range out {
		p := &out[i]
		p.As, p.Long = "listen", false
		p.Minutes = listening(max(0, p.item.Size-p.item.Place)*60/spokenPerMinute, speed)
		p.worth *= 0.7
	}
	return out
}

// sittingPieces is how many pieces there may be in some minutes: few, so that the time is not made of crumbs.
func sittingPieces(minutes int) int { return 2 + minutes/10 }

// pieceWorth is what a piece is worth by its minutes: each costs a little, so that one of ten wins over ten of one.
func pieceWorth(minutes float64) float64 { return minutes - min(1.5, minutes/2) }

// fill is the best way to fill some minutes: the whole pieces whose minutes, each by its worth, come to most, at most one of
// a group, and one that is long for what is left when that is worth more. The first of list wins when two are alike.
func fill(list []piece, minutes int) []piece {
	var groups [][]piece
	at := map[string]int{}
	for _, p := range list {
		if p.Minutes > minutes {
			continue
		}
		g, known := at[p.group]
		if !known {
			g = len(groups)
			at[p.group] = g
			groups = append(groups, nil)
		}
		groups[g] = append(groups[g], p)
	}
	// worth[n][t] is the best that n pieces in t minutes come to; took[g][n][t] which of a group is in it, from 1.
	most := min(len(groups), sittingPieces(minutes))
	table := func() [][]int {
		out := make([][]int, most+1)
		for n := range out {
			out[n] = make([]int, minutes+1)
		}
		return out
	}
	worth := make([][]float64, most+1)
	for n := range worth {
		worth[n] = make([]float64, minutes+1)
	}
	took := make([][][]int, len(groups))
	for g, of := range groups {
		took[g] = table()
		for n := most; n > 0; n-- {
			for t := minutes; t > 0; t-- {
				for i, p := range of {
					if p.Minutes > t {
						continue
					}
					if w := worth[n-1][t-p.Minutes] + pieceWorth(p.worth*float64(p.Minutes)); w > worth[n][t]+1e-9 {
						worth[n][t], took[g][n][t] = w, i+1
					}
				}
			}
		}
	}
	chosen := func(n, t int) (out []piece) {
		for g := len(groups) - 1; g >= 0 && n > 0; g-- {
			if i := took[g][n][t]; i > 0 {
				out = append(out, groups[g][i-1])
				t -= groups[g][i-1].Minutes
				n--
			}
		}
		// What was begun comes first, then the most wanted.
		slices.Reverse(out)
		slices.SortStableFunc(out, func(a, b piece) int {
			if (a.Why == whyBegun) != (b.Why == whyBegun) {
				if a.Why == whyBegun {
					return -1
				}
				return 1
			}
			return byWorth(a, b)
		})
		return out
	}
	best, count, whole, part := worth[most][minutes], most, minutes, -1
	least := min(5, (minutes+1)/2)
	for i, p := range list {
		if !p.Long || p.Minutes <= minutes {
			continue
		}
		// With it there is one fewer of the others.
		n := min(most, sittingPieces(minutes)-1)
		for t := 0; t <= minutes-least; t++ {
			if w := worth[n][t] + pieceWorth(p.worth*partWorth*float64(minutes-t)); w > best+1e-9 {
				best, count, whole, part = w, n, t, i
			}
		}
	}
	out := chosen(count, whole)
	if part >= 0 {
		p := list[part]
		p.Of, p.Minutes = p.Minutes, minutes-takes(out)
		out = append(out, p)
	}
	return out
}

// sayPieces are the pieces as an agent is told of them.
func sayPieces(list []piece) []map[string]any {
	out := make([]map[string]any, len(list))
	for i, p := range list {
		out[i] = map[string]any{"id": p.item.ID, "title": p.item.Title, "source": p.item.SourceName, "as": p.As, "minutes": p.Minutes, "why": p.Why}
		if p.Of > 0 {
			out[i]["of"] = p.Of
		}
	}
	return out
}
