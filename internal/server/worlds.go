package server

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/galaxy"
	"github.com/OpenTodoApp/OpenTodoRead/internal/starters"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The sources on the galaxy (OpenSpec: galaxy, "The sources as worlds"): each is made of its articles and is near those
// that write about the same. From the same map come the sources that carry the same news, the subjects that few of them
// write about, and those no one does. All of it is counted from what the sources wrote and the person kept: of what
// none of them ever wrote about, Read can only name the subjects it has a selection for.
const (
	// worldsNews is over how long the news of two sources is compared, worldsWrote over how long who writes about a subject.
	worldsNews, worldsWrote = 30 * 24 * time.Hour, 90 * 24 * time.Hour
	// Two sources carry the same news when at least sameFewest articles of one, and sameShare of them, are in the other too.
	sameFewest = 3
	sameShare  = 0.25
	// worldThemes is how many themes of a source are named, the most written about first.
	worldThemes = 6
	// A subject is what at least leanFewest articles are about; it leans on the sources that together wrote leanShare of them.
	leanFewest = 8
	leanShare  = 0.8
	// filedFewest is how many articles a collection has to say what the person cares about.
	filedFewest = 3
	leanMost    = 12
	// reachTitles is how many titles of a source are compared with a subject, and reachNear how close they are, all
	// together, when it writes about it. Tried on 120 real sources: those on a subject were at 0.3 to 0.65, the others
	// under 0.2. Between the two Read says nothing.
	reachTitles = 60
	reachNear   = 0.25
)

// reach is the source closest to a subject, and how close it is.
type reach struct {
	Source string
	Near   float32
}

type worldsView struct {
	State   string      `json:"state"`
	Made    string      `json:"made,omitempty"`
	Needs   int         `json:"needs,omitempty"`
	Sources []worldView `json:"sources"`
	// Leaning are the subjects that few sources write about, those the person cares for most first.
	Leaning []leaningView `json:"leaning"`
	// Far are the subjects of Read's own selections that none of the sources seems to write about.
	Far []farView `json:"far"`
}

type worldView struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Folder string `json:"folder"`
	// X and Y are its middle and Size how far its edge is, where the whole map is 1 from its middle to its edge.
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Size float64 `json:"size"`
	// Articles are those on the map.
	Articles int `json:"articles"`
	// Themes are what it writes about most.
	Themes []worldTheme `json:"themes"`
	// Like are the sources that write about the same themes, the most alike first.
	Like []likeView `json:"like"`
	// Recent are its articles of the last 30 days on the map, Elsewhere those of them on news another source had too, and Same
	// the sources that had a good part of them.
	Recent    int        `json:"recent"`
	Elsewhere int        `json:"elsewhere"`
	Same      []sameView `json:"same"`
}

type worldTheme struct {
	ID       int      `json:"id"`
	Names    []string `json:"names"`
	Articles int      `json:"articles"`
}

type likeView struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Close float64 `json:"close"`
	// Themes are the ids of those both write about.
	Themes []int `json:"themes"`
}

type sameView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Articles int    `json:"articles"`
}

// leaningView is a collection of the person's, or the themes, that one or two sources write about, or none any more.
type leaningView struct {
	// Themes are the ids of the themes that lean on the same sources; none for a collection.
	Themes     []int    `json:"themes"`
	Collection string   `json:"collection,omitempty"`
	Names      []string `json:"names"`
	// Articles came out in the last 90 days; Kept are those the person kept or filed, of any time.
	Articles int `json:"articles"`
	Kept     int `json:"kept"`
	// Sources wrote most of them.
	Sources []worldRef `json:"sources"`
}

type worldRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type farView struct {
	// ID and Name are of the selection in GET /api/v1/sources/starters.
	ID   string  `json:"id"`
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

// worlds reads the map of the sources as it is now.
func (s *Server) worlds(ctx context.Context, lang string) (*worldsView, error) {
	v, err := s.galaxyOf(ctx)
	if err != nil {
		return nil, err
	}
	out := &worldsView{State: v.State, Made: v.Made, Needs: v.Needs, Sources: []worldView{}, Leaning: []leaningView{}, Far: []farView{}}
	if v.State != "ready" {
		return out, nil
	}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	followed := map[string]bool{}
	for _, sub := range subs {
		followed[sub.URL] = true
	}
	subs = slices.DeleteFunc(subs, func(sub store.Subscription) bool {
		return sub.URL == store.SavedSourceURL || sub.URL == store.WebSourceURL
	})
	same, err := s.Store.SourcesOnSameNews(ctx, s.Now().Add(-worldsNews))
	if err != nil {
		return nil, err
	}
	at, byStar := map[string]int{}, map[int64]int{}
	for i, sub := range subs {
		at[sub.ID] = i
	}
	for i := range v.Stars {
		byStar[v.Stars[i].ID] = i
	}
	articles := make([]galaxy.Article, len(v.Stars))
	count, recent := make([]int, len(subs)), make([]int, len(subs))
	wrote := make([]map[int]int, len(subs)) // by large theme
	for i := range wrote {
		wrote[i] = map[int]int{}
	}
	for i := range v.Stars {
		st := &v.Stars[i]
		a := galaxy.Article{Source: galaxy.None, Theme: st.Theme, Part: st.Part, At: galaxy.Point{X: float32(st.X), Y: float32(st.Y)}}
		if src, ok := at[st.SourceID]; ok {
			a.Source = src
			count[src]++
			if s.since(st, worldsNews) {
				recent[src]++
			}
			if st.Theme != galaxy.None {
				wrote[src][st.Theme]++
			}
		}
		for _, id := range st.Near {
			a.Near = append(a.Near, byStar[id])
		}
		articles[i] = a
	}
	// Two that carry the same news are alike, whatever it is about.
	carried, known := make([][]sameView, len(subs)), []galaxy.Pair{}
	for i, sub := range subs {
		for id, n := range same[sub.ID] {
			if j, ok := at[id]; ok && n >= sameFewest && float64(n) >= sameShare*float64(recent[i]) {
				n = min(n, recent[i])
				carried[i] = append(carried[i], sameView{id, subs[j].Name, n})
				known = append(known, galaxy.Pair{A: i, B: j, Close: 0.5 + 0.5*float32(n)/float32(max(1, recent[i]))})
			}
		}
		slices.SortFunc(carried[i], func(a, b sameView) int { return cmp.Or(cmp.Compare(b.Articles, a.Articles), cmp.Compare(a.ID, b.ID)) })
	}
	placed := galaxy.Worlds(len(subs), len(v.Themes), articles, known)
	for i, sub := range subs {
		w := worldView{ID: sub.ID, Name: sub.Name, Folder: sub.Folder, X: thousandths(placed[i].At.X), Y: thousandths(placed[i].At.Y), Size: thousandths(placed[i].Size),
			Articles: count[i], Recent: recent[i], Elsewhere: min(recent[i], same[sub.ID][""]), Themes: []worldTheme{}, Like: []likeView{}, Same: []sameView{}}
		most := mostOf(wrote[i])
		for _, t := range most[:min(worldThemes, len(most))] {
			w.Themes = append(w.Themes, worldTheme{t, v.Themes[t].Names, wrote[i][t]})
		}
		for _, l := range placed[i].Like {
			both := []int{}
			for _, t := range most {
				if wrote[l.To][t] > 0 && len(both) < 3 {
					both = append(both, t)
				}
			}
			w.Like = append(w.Like, likeView{subs[l.To].ID, subs[l.To].Name, math.Round(float64(l.Close)*100) / 100, both})
		}
		w.Same = append(w.Same, carried[i]...)
		out.Sources = append(out.Sources, w)
	}
	out.Leaning = s.leaning(v, at, subs)
	out.Far = s.far(lang, followed, out.Sources)
	return out, nil
}

// since says whether an article came out in the last d.
func (s *Server) since(st *starView, d time.Duration) bool {
	t, err := time.Parse(time.RFC3339, st.Published)
	return err == nil && s.Now().Sub(t) <= d
}

// mostOf are the keys of a count, the largest first.
func mostOf[K cmp.Ordered](count map[K]int) []K {
	keys := make([]K, 0, len(count))
	for k := range count {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b K) int { return cmp.Or(cmp.Compare(count[b], count[a]), cmp.Compare(a, b)) })
	return keys
}

// leaning are the large themes and the collections that lean on few sources: on one or none, or on two for what the
// person keeps.
func (s *Server) leaning(v *galaxyView, at map[string]int, subs []store.Subscription) []leaningView {
	out := []leaningView{}
	add := func(one leaningView, stars []*starView) {
		by := map[string]int{}
		for _, st := range stars {
			if _, ok := at[st.SourceID]; ok && s.since(st, worldsWrote) {
				by[st.SourceID]++
				one.Articles++
			}
		}
		if one.Collection == "" && one.Articles < leanFewest {
			return
		}
		one.Sources = []worldRef{}
		got := 0
		for _, id := range mostOf(by) {
			if float64(got) >= leanShare*float64(one.Articles) {
				break
			}
			got += by[id]
			one.Sources = append(one.Sources, worldRef{id, subs[at[id]].Name})
		}
		if len(one.Sources) > 2 || len(one.Sources) == 2 && one.Kept == 0 {
			return
		}
		// The themes of one source are said together: they are one thing to think about.
		if i := slices.IndexFunc(out, func(o leaningView) bool { return len(o.Themes) > 0 && slices.Equal(o.Sources, one.Sources) }); i >= 0 && len(one.Themes) > 0 {
			o := &out[i]
			if len(o.Themes) == 1 {
				o.Names = o.Names[:1:1]
			}
			if len(o.Names) < 3 {
				o.Names = append(o.Names, one.Names[0])
			}
			o.Themes, o.Articles, o.Kept = append(o.Themes, one.Themes...), o.Articles+one.Articles, o.Kept+one.Kept
			return
		}
		out = append(out, one)
	}
	themes, filed := map[int][]*starView{}, map[string][]*starView{}
	byID := map[int64]*starView{}
	for i := range v.Stars {
		st := &v.Stars[i]
		byID[st.ID] = st
		if st.Theme != galaxy.None {
			themes[st.Theme] = append(themes[st.Theme], st)
		}
		in := map[string]bool{}
		for _, c := range st.Collections {
			if top, _, _ := strings.Cut(c, "/"); !in[top] {
				in[top] = true
				filed[top] = append(filed[top], st)
			}
		}
	}
	for c, stars := range filed {
		if len(stars) < filedFewest {
			continue
		}
		// What is in it, and what is tied to that: who writes about it, filed or not.
		around := map[int64]*starView{}
		for _, st := range stars {
			around[st.ID] = st
			for _, id := range st.Near {
				around[id] = byID[id]
			}
		}
		some := make([]*starView, 0, len(around))
		for _, st := range around {
			some = append(some, st)
		}
		add(leaningView{Themes: []int{}, Collection: c, Names: []string{c}, Kept: len(stars)}, some)
	}
	for t := range v.Themes { // the largest first
		if stars := themes[t]; len(v.Themes[t].Names) > 0 {
			add(leaningView{Themes: []int{t}, Names: v.Themes[t].Names, Kept: v.Themes[t].Kept}, stars)
		}
	}
	slices.SortFunc(out, func(a, b leaningView) int {
		return cmp.Or(cmp.Compare(min(1, len(a.Themes)), min(1, len(b.Themes))), cmp.Compare(b.Kept, a.Kept), cmp.Compare(b.Articles, a.Articles), slices.Compare(a.Themes, b.Themes), cmp.Compare(a.Collection, b.Collection))
	})
	return out[:min(leanMost, len(out))]
}

// reached finds, for each subject there is a selection on, the source that writes most like it, by the meaning of its
// titles all together: one alone says little, and a folder's name is the person's.
func reached(from map[string][]string) map[string]reach {
	means := map[string][]float32{}
	for source, titles := range from {
		if len(titles) < 3 {
			continue
		}
		var sum []float32
		for _, t := range titles[:min(reachTitles, len(titles))] {
			if v := meaning(t); v != nil {
				sum = galaxy.Plus(sum, v)
			}
		}
		if sum != nil {
			means[source] = sum
		}
	}
	out := map[string]reach{}
	for _, subject := range starters.For("en") {
		if subject.About == "" {
			continue
		}
		about := meaning(subject.About)
		best := reach{Near: -1}
		for source, mean := range means {
			if c := cosine(about, mean); c > best.Near || c == best.Near && source < best.Source {
				best = reach{source, c}
			}
		}
		out[subject.ID] = best
	}
	return out
}

func cosine(a, b []float32) float32 {
	var ab, aa, bb float64
	for i := range a {
		ab, aa, bb = ab+float64(a[i])*float64(b[i]), aa+float64(a[i])*float64(a[i]), bb+float64(b[i])*float64(b[i])
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return float32(ab / math.Sqrt(aa*bb))
}

// far are the subjects with a selection that no source is close to and of whose sources none is followed. Each is put
// out of the worlds, on the side of the one that comes closest to it.
func (s *Server) far(lang string, followed map[string]bool, worlds []worldView) []farView {
	out := []farView{}
	s.sky.mu.Lock()
	var closest map[string]reach
	if s.sky.chart != nil {
		closest = s.sky.chart.Reach
	}
	s.sky.mu.Unlock()
	var turns []float64
	for i, subject := range starters.For(lang) {
		r, ok := closest[subject.ID]
		if !ok || r.Near >= reachNear || slices.ContainsFunc(subject.Sources, func(src starters.Source) bool { return followed[src.URL] }) {
			continue
		}
		turn := float64(i) * 2.4
		if j := slices.IndexFunc(worlds, func(w worldView) bool { return w.ID == r.Source }); j >= 0 && (worlds[j].X != 0 || worlds[j].Y != 0) {
			turn = math.Atan2(worlds[j].Y, worlds[j].X)
		}
		turns = append(turns, turn)
		out = append(out, farView{ID: subject.ID, Name: subject.Name})
	}
	for i, turn := range spaced(turns) {
		out[i].X, out[i].Y = thousandths(float32(1.16*math.Cos(turn))), thousandths(float32(1.16*math.Sin(turn)))
	}
	return out
}

// spaced turns each a little until no two are closer than there is room for.
func spaced(turns []float64) []float64 {
	apart := min(0.5, 2*math.Pi/float64(len(turns)+1))
	for range 200 {
		moved := false
		for i := range turns {
			for j := range i {
				d := math.Remainder(turns[i]-turns[j], 2*math.Pi)
				if over := apart - math.Abs(d); over > 1e-3 {
					moved = true
					turns[i] += math.Copysign(over/2, d)
					turns[j] -= math.Copysign(over/2, d)
				}
			}
		}
		if !moved {
			break
		}
	}
	return turns
}

func (s *Server) galaxySources(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.worlds(r.Context(), r.URL.Query().Get("lang"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}
