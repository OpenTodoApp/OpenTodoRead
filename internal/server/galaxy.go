package server

import (
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/galaxy"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The galaxy (OpenSpec: galaxy): a map of the articles, each near those that say much the same, and the themes they
// make. It is drawn from the vectors search already has, only when someone looks at it, and no AI is needed. The map
// is kept in the data folder; what it says of an article (its title, whether it was read) is always read anew.
const (
	// galaxyMost is how many stars there are at most: everything kept, then the newest articles.
	galaxyMost = 12000
	// galaxyFew is how many stars make a map worth drawing.
	galaxyFew = 30
	// galaxyEvery is how old a map is when a look at it has it drawn again.
	galaxyEvery = 10 * time.Minute
	// galaxyWeeks is how many weeks a theme's articles are counted by.
	galaxyWeeks = 8
	// galaxyNames is how many words, or pairs of words, name a theme.
	galaxyNames = 3
	// galaxyListed is how many of a theme's articles an agent is given.
	galaxyListed = 50
	// galaxyTies is how many of a collection's articles one must be tied to, to be close to the collection.
	galaxyTies = 2
	// galaxyLooked is how many articles can be looked at closely at once.
	galaxyLooked = 60
)

// star is what a star of the saved map is: an article, or what was kept from elsewhere or long ago.
type star struct {
	Item, Kept int64
}

// chart is the map as it is saved.
type chart struct {
	Model string
	Made  time.Time
	Stars []star
	Names [][]string
	// Reach is, for each subject there is a selection of sources on, the source that writes most like it.
	Reach map[string]reach
	*galaxy.Map
}

// sky holds the last map, read from its file at the first look.
type sky struct {
	mu     sync.Mutex
	looked bool // the file was read
	chart  *chart
}

func (s *Server) galaxyRoutes() {
	s.handle("GET /api/v1/galaxy", signedIn, s.galaxy)
	s.handle("GET /api/v1/galaxy/themes", signedIn, s.galaxyThemes)
	s.handle("GET /api/v1/galaxy/themes/{id}", signedIn, s.galaxyTheme)
	s.handle("GET /api/v1/galaxy/search", signedIn, s.galaxySearch)
	s.handle("GET /api/v1/galaxy/close", signedIn, s.galaxyClose)
	s.handle("GET /api/v1/galaxy/articles", signedIn, s.galaxyArticles)
	s.handle("GET /api/v1/galaxy/sources", signedIn, s.galaxySources)
}

type galaxyView struct {
	// State is "ready", "making" when the first map is being drawn (ask again in a moment), or "few" when there are
	// not yet enough articles.
	State string `json:"state"`
	// Made is when the map was drawn; an older one is drawn again behind the answer.
	Made string `json:"made,omitempty"`
	// Needs is how many articles a map takes, when there are few.
	Needs  int           `json:"needs,omitempty"`
	Themes []subjectView `json:"themes"`
	Stars  []starView    `json:"stars"`
}

type starView struct {
	// ID is the article's, or minus the id of what was kept when the article is no longer among the sources'.
	ID        int64  `json:"id"`
	Kept      int64  `json:"kept,omitempty"`
	Title     string `json:"title"`
	Source    string `json:"source"`
	Published string `json:"published"`
	Read      bool   `json:"read,omitempty"`
	Later     bool   `json:"later,omitempty"`
	// SourceID is the source it came from; none for what was kept from elsewhere.
	SourceID string `json:"sourceId,omitempty"`
	// Collections are those it is in.
	Collections []string `json:"collections,omitempty"`
	X           float64  `json:"x"`
	Y           float64  `json:"y"`
	// Theme and Part are indexes in themes: the theme, and the smaller one inside it. -1 is none.
	Theme int `json:"theme"`
	Part  int `json:"part"`
	// Near are the ids of the closest stars.
	Near []int64 `json:"near"`
}

type subjectView struct {
	ID int `json:"id"`
	// Parent is the larger theme this one is part of, or -1.
	Parent int      `json:"parent"`
	Names  []string `json:"names"`
	Stars  int      `json:"articles"`
	Unread int      `json:"unread"`
	Kept   int      `json:"kept"`
	// Weeks are how many of its articles came out in each of the last weeks, the oldest first.
	Weeks []int `json:"weeks"`
}

// galaxyOf reads what the map shows now.
func (s *Server) galaxyOf(ctx context.Context) (*galaxyView, error) {
	c := s.lookAtSky(ctx)
	v := &galaxyView{State: "making", Themes: []subjectView{}, Stars: []starView{}}
	switch {
	case c == nil:
		return v, nil
	case len(c.Stars) < galaxyFew:
		v.State, v.Needs = "few", galaxyFew
		return v, nil
	}
	v.State, v.Made = "ready", c.Made.UTC().Format(time.RFC3339)
	var items, kept []int64
	for _, st := range c.Stars {
		if st.Item > 0 {
			items = append(items, st.Item)
		}
		if st.Kept > 0 {
			kept = append(kept, st.Kept)
		}
	}
	found, err := s.Store.OnMap(ctx, items, kept)
	if err != nil {
		return nil, err
	}
	byItem, byKept := map[int64]store.OnMap{}, map[int64]store.OnMap{}
	for _, f := range found {
		if f.Item > 0 {
			byItem[f.Item] = f
		} else {
			byKept[f.Kept] = f
		}
	}
	for t, theme := range c.Themes {
		v.Themes = append(v.Themes, subjectView{ID: t, Parent: theme.Parent, Names: append([]string{}, c.Names[t]...), Weeks: make([]int, galaxyWeeks)})
	}
	ids := make([]int64, len(c.Stars)) // 0 for what is gone since the map was drawn
	for i, st := range c.Stars {
		if _, ok := byItem[st.Item]; ok {
			ids[i] = st.Item
		} else if _, ok := byKept[st.Kept]; ok {
			ids[i] = -st.Kept
		}
	}
	now := s.Now()
	for i, st := range c.Stars {
		if ids[i] == 0 {
			continue
		}
		is, ok := byItem[st.Item]
		if !ok {
			is = byKept[st.Kept]
		}
		p := c.Points[i]
		one := starView{ID: ids[i], Kept: is.Kept, Title: is.Title, Source: is.Source, Published: is.Published.UTC().Format(time.RFC3339),
			Read: is.Read, Later: is.Later, SourceID: is.SourceID, Collections: is.Collections, X: thousandths(p.X), Y: thousandths(p.Y), Theme: c.Theme[i], Part: c.Part[i], Near: []int64{}}
		for _, j := range c.Links[i] {
			if j != galaxy.None && ids[j] != 0 {
				one.Near = append(one.Near, ids[j])
			}
		}
		v.Stars = append(v.Stars, one)
		for _, t := range []int{one.Theme, one.Part} {
			if t == galaxy.None {
				continue
			}
			th := &v.Themes[t]
			th.Stars++
			if is.Kept > 0 {
				th.Kept++
			} else if !is.Read && !is.Later {
				th.Unread++
			}
			if ago := int(now.Sub(is.Published) / (7 * 24 * time.Hour)); ago >= 0 && ago < galaxyWeeks {
				th.Weeks[galaxyWeeks-1-ago]++
			}
		}
	}
	return v, nil
}

func thousandths(x float32) float64 { return math.Round(float64(x)*1000) / 1000 }

// lookAtSky is the last map, or nil while the first is being drawn. When it is old, or of another model, a new one is
// asked for, and this look does not wait for it.
func (s *Server) lookAtSky(ctx context.Context) *chart {
	model := s.embedder(ctx).Name()
	s.sky.mu.Lock()
	defer s.sky.mu.Unlock()
	if !s.sky.looked {
		s.sky.looked = true
		s.sky.chart = s.readChart()
	}
	c := s.sky.chart
	if c != nil && c.Model != model {
		c = nil
	}
	every := galaxyEvery
	if c != nil && len(c.Stars) < galaxyFew {
		every = 10 * time.Second // the first articles are arriving
	}
	if c == nil || s.Now().Sub(c.Made) >= every {
		select {
		case s.skyWake <- struct{}{}:
		default:
		}
	}
	return c
}

// mapper draws the map when a look asked for it.
func (s *Server) mapper(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.skyWake:
		}
		if err := s.Observe.Run(ctx, jobGalaxy, s.drawSky); err != nil && ctx.Err() == nil {
			s.Log.Warn("drawing the galaxy", "error", err)
		}
	}
}

// drawSky draws the map anew, from where the stars were in the last one.
func (s *Server) drawSky(ctx context.Context) error {
	model := s.embedder(ctx).Name()
	s.sky.mu.Lock()
	old := s.sky.chart
	s.sky.mu.Unlock()
	if old != nil && old.Model != model {
		old = nil
	}
	c := &chart{Model: model, Made: s.Now()}
	var titles, starts []string
	from := map[string][]string{} // the titles of each source, the newest first
	var vecs [][]float32
	var tongues []int
	err := s.Store.ToMap(ctx, model, s.Now().Add(-vecDays*24*time.Hour), galaxyMost, func(m store.ToMap) {
		vec := embed.Decode(m.Vec)
		if len(vec) == 0 {
			return
		}
		vec = galaxy.Fold(vec)
		if len(vecs) > 0 && len(vec) != len(vecs[0]) {
			return // the model answers with another length now: its older vectors are not comparable
		}
		c.Stars = append(c.Stars, star{m.Item, m.Kept})
		titles, starts = append(titles, m.Title), append(starts, content.Bare(m.Start))
		if m.Source != "" {
			from[m.Source] = append(from[m.Source], m.Title)
		}
		vecs, tongues = append(vecs, vec), append(tongues, galaxy.Tongue(m.Title+" "+m.Start))
	})
	if err != nil {
		return err
	}
	var was func(int) (galaxy.Point, bool)
	var size float32
	if old != nil && len(old.Stars) >= galaxyFew {
		size = old.Size
		item, kept := map[int64]int{}, map[int64]int{}
		for i, st := range old.Stars {
			if st.Item > 0 {
				item[st.Item] = i
			}
			if st.Kept > 0 {
				kept[st.Kept] = i
			}
		}
		was = func(i int) (galaxy.Point, bool) {
			at, ok := item[c.Stars[i].Item]
			if !ok {
				at, ok = kept[c.Stars[i].Kept]
			}
			if !ok {
				return galaxy.Point{}, false
			}
			return old.Points[at], true
		}
	}
	if len(vecs) >= galaxyFew {
		c.Map = galaxy.Make(vecs, tongues, was, size)
		c.Names = c.Map.Names(titles, starts, galaxyNames, meaning)
		c.Reach = reached(from)
	} else {
		c.Map = &galaxy.Map{}
	}
	s.sky.mu.Lock()
	s.sky.chart, s.sky.looked = c, true
	s.sky.mu.Unlock()
	return s.saveChart(c)
}

// meaning is the vector of a few words by the model inside Read, whichever one the search uses: naming themes asks
// it for thousands of them.
func meaning(text string) []float32 {
	v, err := embed.Builtin{}.Embed(context.Background(), []string{text})
	if err != nil {
		return nil
	}
	return v[0]
}

func (s *Server) chartFile() string { return filepath.Join(s.Store.Dir(), "index", "galaxy.json") }

// readChart reads the saved map; one that cannot be read is drawn again.
func (s *Server) readChart() *chart {
	raw, err := os.ReadFile(s.chartFile())
	if err != nil {
		return nil
	}
	c := &chart{}
	if err := json.Unmarshal(raw, c); err != nil || !c.whole() {
		s.Log.Info("drawing the galaxy again", "reason", err)
		return nil
	}
	return c
}

// whole says whether every part of the map is there and points inside it.
func (c *chart) whole() bool {
	n := len(c.Stars)
	if c.Map == nil || len(c.Names) != len(c.Themes) {
		return false
	}
	if n < galaxyFew {
		return true
	}
	if c.Size <= 0 || len(c.Points) != n || len(c.Theme) != n || len(c.Part) != n || len(c.Links) != n {
		return false
	}
	in := func(x, most int) bool { return x >= galaxy.None && x < most }
	for i := range c.Stars {
		if !in(c.Theme[i], len(c.Themes)) || !in(c.Part[i], len(c.Themes)) || slices.ContainsFunc(c.Links[i][:], func(j int) bool { return !in(j, n) }) {
			return false
		}
	}
	return true
}

func (s *Server) saveChart(c *chart) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.chartFile()), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.chartFile()), ".galaxy-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	if _, err := f.Write(raw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), s.chartFile())
}

// galaxy answers the whole map, compressed when the client takes it: it holds thousands of titles.
func (s *Server) galaxy(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.galaxyOf(r.Context())
	if err != nil {
		return err
	}
	w.Header().Set("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		s.answer(w, http.StatusOK, v)
		return nil
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Encoding", "gzip")
	zw := gzip.NewWriter(w)
	if err := errors.Join(json.NewEncoder(zw).Encode(v), zw.Close()); err != nil {
		s.Log.Debug("answer not sent", "error", err)
	}
	return nil
}

// themesOf are the themes alone, the largest first, each before those inside it, for a script or an agent.
type themesOf struct {
	State  string        `json:"state"`
	Made   string        `json:"made,omitempty"`
	Themes []subjectView `json:"themes"`
}

func (s *Server) themesOf(ctx context.Context) (*themesOf, error) {
	v, err := s.galaxyOf(ctx)
	if err != nil {
		return nil, err
	}
	out := &themesOf{State: v.State, Made: v.Made, Themes: []subjectView{}}
	for _, t := range v.Themes {
		if t.Parent != galaxy.None || t.Stars == 0 {
			continue
		}
		out.Themes = append(out.Themes, t)
		for _, p := range v.Themes {
			if p.Parent == t.ID && p.Stars > 0 {
				out.Themes = append(out.Themes, p)
			}
		}
	}
	return out, nil
}

func (s *Server) galaxyThemes(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	v, err := s.themesOf(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// oneTheme is a theme with its articles, the newest first.
type oneTheme struct {
	Theme    subjectView `json:"theme"`
	Articles []starView  `json:"articles"`
}

func (s *Server) themeOf(ctx context.Context, id, most int) (*oneTheme, error) {
	v, err := s.galaxyOf(ctx)
	if err != nil {
		return nil, err
	}
	if id < 0 || id >= len(v.Themes) {
		return nil, errNotFound
	}
	out := &oneTheme{Theme: v.Themes[id], Articles: []starView{}}
	for _, st := range v.Stars {
		if st.Theme == id || st.Part == id {
			out.Articles = append(out.Articles, st)
		}
	}
	slices.SortStableFunc(out.Articles, func(a, b starView) int { return strings.Compare(b.Published, a.Published) })
	out.Articles = out.Articles[:min(most, len(out.Articles))]
	return out, nil
}

func (s *Server) galaxyTheme(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return errNotFound
	}
	v, err := s.themeOf(r.Context(), id, galaxyMost)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, v)
	return nil
}

// galaxySearch gives the ids of the stars a search is about, best first, by its words and by its meaning.
func (s *Server) galaxySearch(w http.ResponseWriter, r *http.Request, v *visitor) error {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || len(q) > 200 {
		return &failure{http.StatusBadRequest, "q", "Search for 1 to 200 characters."}
	}
	found, err := s.material(r.Context(), q, searchMost)
	if err != nil {
		return err
	}
	kept, err := s.keptByVector(r.Context(), q)
	if err != nil {
		return err
	}
	ids := []int64{}
	for _, it := range found {
		ids = append(ids, it.ID)
	}
	for _, id := range kept {
		ids = append(ids, -id)
	}
	s.noteSearch(r.Context(), q, v.via(r))
	s.answer(w, http.StatusOK, map[string]any{"stars": ids})
	return nil
}

// closeView is an article that belongs near a collection, with how many of those closest to it are in it.
type closeView struct {
	starView
	Ties int `json:"ties"`
}

// closeTo are the articles that are in no part of a collection and whose closest ones are, the most first: what the
// person may have forgotten to file, found without an AI.
func (s *Server) closeTo(ctx context.Context, collection string, most int) ([]closeView, error) {
	v, err := s.galaxyOf(ctx)
	if err != nil {
		return nil, err
	}
	in := map[int64]bool{}
	for i := range v.Stars {
		if slices.ContainsFunc(v.Stars[i].Collections, func(c string) bool { return c == collection || strings.HasPrefix(c, collection+"/") }) {
			in[v.Stars[i].ID] = true
		}
	}
	// A tie counts from either end: an article is close to those that have it among their closest, too.
	ties := map[int64]map[int64]bool{}
	tie := func(out, member int64) {
		if in[out] || !in[member] {
			return
		}
		if ties[out] == nil {
			ties[out] = map[int64]bool{}
		}
		ties[out][member] = true
	}
	for i := range v.Stars {
		for _, n := range v.Stars[i].Near {
			tie(v.Stars[i].ID, n)
			tie(n, v.Stars[i].ID)
		}
	}
	found := []closeView{}
	for _, st := range v.Stars {
		if n := len(ties[st.ID]); n >= galaxyTies {
			found = append(found, closeView{st, n})
		}
	}
	slices.SortStableFunc(found, func(a, b closeView) int {
		return cmp.Or(cmp.Compare(b.Ties, a.Ties), strings.Compare(b.Published, a.Published))
	})
	return found[:min(most, len(found))], nil
}

func (s *Server) galaxyClose(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	collection := strings.TrimSpace(r.URL.Query().Get("collection"))
	if collection == "" || len(collection) > 200 {
		return &failure{http.StatusBadRequest, "collection", "Name a collection."}
	}
	found, err := s.closeTo(r.Context(), collection, galaxyListed)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"articles": found})
	return nil
}

// galaxyArticles gives what a list says of the articles that the person is looking at on the map, which has only their
// titles.
func (s *Server) galaxyArticles(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var ids []int64
	for id := range strings.SplitSeq(r.URL.Query().Get("ids"), ",") {
		n, err := strconv.ParseInt(id, 10, 64)
		if err != nil || n <= 0 || len(ids) == galaxyLooked {
			return &failure{http.StatusBadRequest, "ids", "Ask for 1 to 60 articles by their ids."}
		}
		ids = append(ids, n)
	}
	list, err := s.Store.Items(r.Context(), store.Query{Now: s.Now(), IDs: ids, WithEpisodes: true, Limit: galaxyLooked})
	if err != nil {
		return err
	}
	views := make([]itemView, 0, len(list))
	for i := range list {
		views = append(views, itemOf(&list[i]))
	}
	s.answer(w, http.StatusOK, map[string]any{"items": views})
	return nil
}
