package server

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/galaxy"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Where things belong (OpenSpec change tidy-up): the collections whose things say much the same as an article, and all
// that the person set apart and never filed, in groups that are filed with one press. It needs only the vectors, no AI,
// and files nothing by itself.
func (s *Server) looseRoutes() {
	s.handle("GET /api/v1/labels/suggested", signedIn, s.suggestedLabels)
	s.handle("GET /api/v1/tidy", signedIn, s.tidy)
}

const (
	// filedMost is how many of the last things filed speak for their collections, looseMost how many loose things are
	// looked at together.
	filedMost, looseMost = 3000, 300
	// neighbours is how many of the closest filed things say where one belongs, and suggestMost how many collections
	// are named.
	neighbours, suggestMost = 8, 3
	// suggestIDs is how many articles are asked about at once.
	suggestIDs = 50
	// groupFewest is how many loose things on one subject make a new collection, newMost how many new ones are named.
	groupFewest, newMost = 3, 12
)

// alike is how close two things must be to belong together: less than to say the same, as it is a person who files them.
func alike(e embed.Embedder) float32 { return e.Threshold() * 0.9 }

// said is a collection with how much speaks for it.
type said struct {
	label string
	score float32
}

// filing knows the vectors of what is filed.
type filing struct {
	labels []string
	items  []int64
	vecs   [][]float32
	least  float32
}

func (s *Server) filing(ctx context.Context, e embed.Embedder) (*filing, error) {
	all, err := s.Store.FiledThings(ctx, e.Name(), filedMost)
	if err != nil {
		return nil, err
	}
	f := &filing{least: alike(e)}
	for _, x := range all {
		f.labels, f.items, f.vecs = append(f.labels, x.Label), append(f.items, x.Item), append(f.vecs, embed.Decode(x.Vec))
	}
	return f, nil
}

// of are the collections that the closest filed things are in, the most spoken for first. item, if any, does not speak
// for itself.
func (f *filing) of(vec []float32, item int64) []said {
	type close struct {
		at    int
		score float32
	}
	var near []close
	for i, v := range f.vecs {
		if item > 0 && f.items[i] == item {
			continue
		}
		if d := embed.Dot(vec, v); d >= f.least {
			near = append(near, close{i, d})
		}
	}
	slices.SortFunc(near, func(a, b close) int { return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.at, b.at)) })
	votes := map[string]float32{}
	for _, c := range near[:min(neighbours, len(near))] {
		votes[f.labels[c.at]] += c.score - f.least + 0.02
	}
	return ranked(votes)
}

func ranked(votes map[string]float32) []said {
	all := make([]said, 0, len(votes))
	for l, n := range votes {
		all = append(all, said{l, n})
	}
	slices.SortFunc(all, func(a, b said) int { return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.label, b.label)) })
	return all
}

// labelsFor are the collections where these articles and kept things belong, best first, without those that all of them
// are in.
func (s *Server) labelsFor(ctx context.Context, ids, kept []int64) ([]string, error) {
	out := []string{}
	e := s.embedder(ctx)
	f, err := s.filing(ctx, e)
	if err != nil || len(f.vecs) == 0 {
		return out, err
	}
	in, err := s.Store.FiledIn(ctx, ids, kept)
	if err != nil {
		return nil, err
	}
	votes := map[string]float32{}
	// Each thing speaks as much as the others.
	add := func(vec []float32, item int64) {
		all := f.of(vec, item)
		var sum float32
		for _, c := range all {
			sum += c.score
		}
		for _, c := range all {
			votes[c.label] += c.score / sum
		}
	}
	for _, id := range ids {
		vec, err := s.itemVector(ctx, e, id)
		if err != nil {
			return nil, err
		} else if vec != nil {
			add(vec, id)
		}
	}
	err = s.Store.KeptVectorsOf(ctx, e.Name(), kept, func(_ int64, vec, _ []byte) { add(embed.Decode(vec), 0) })
	if err != nil {
		return nil, err
	}
	for _, c := range ranked(votes) {
		if in[c.label] < len(ids)+len(kept) && len(out) < suggestMost {
			out = append(out, c.label)
		}
	}
	return out, nil
}

var errSuggestIDs = &failure{http.StatusBadRequest, "ids", "Give ids, kept, or both: up to " + strconv.Itoa(suggestIDs) + " numbers separated by commas."}

func idsIn(raw string) (ids []int64, err error) {
	for _, one := range strings.Split(raw, ",") {
		if one == "" {
			continue
		}
		id, err := strconv.ParseInt(one, 10, 64)
		if err != nil || len(ids) == suggestIDs {
			return nil, errSuggestIDs
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (s *Server) suggestedLabels(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	ids, err := idsIn(r.URL.Query().Get("ids"))
	if err != nil {
		return err
	}
	kept, err := idsIn(r.URL.Query().Get("kept"))
	if err != nil {
		return err
	}
	if len(ids)+len(kept) == 0 {
		return errSuggestIDs
	}
	labels, err := s.labelsFor(r.Context(), ids, kept)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"labels": labels})
	return nil
}

// looseView is a thing in no collection: an article, by its id, what is kept, by its own, or both.
type looseView struct {
	Item      int64  `json:"id,omitempty"`
	Kept      int64  `json:"kept,omitempty"`
	Title     string `json:"title"`
	Source    string `json:"source"`
	Published string `json:"published,omitempty"`
}

// looseGroup are things that belong together: in the collection label, one the person has or, if New, one to make, whose
// name may be empty when their titles have no word in common.
type looseGroup struct {
	Label  string      `json:"label"`
	New    bool        `json:"new,omitempty"`
	Things []looseView `json:"things"`
}

type tidyView struct {
	Groups []looseGroup `json:"groups"`
	// Rest is what belongs with nothing else.
	Rest []looseView `json:"rest"`
}

func (s *Server) tidyUp(ctx context.Context) (*tidyView, error) {
	e := s.embedder(ctx)
	loose, err := s.Store.LooseThings(ctx, e.Name(), looseMost)
	if err != nil {
		return nil, err
	}
	f, err := s.filing(ctx, e)
	if err != nil {
		return nil, err
	}
	views := make([]looseView, len(loose))
	vecs := make([][]float32, len(loose))
	out := &tidyView{Groups: []looseGroup{}, Rest: []looseView{}}
	byLabel := map[string][]looseView{}
	var left []int // those that no collection is for
	for i, l := range loose {
		views[i] = looseView{Item: l.Item, Kept: l.Kept, Title: l.Title, Source: l.Source}
		if !l.Published.IsZero() {
			views[i].Published = l.Published.UTC().Format(time.RFC3339)
		}
		if vecs[i] = embed.Decode(l.Vec); len(vecs[i]) > 0 {
			if in := f.of(vecs[i], l.Item); len(in) > 0 {
				byLabel[in[0].label] = append(byLabel[in[0].label], views[i])
				continue
			}
		}
		left = append(left, i)
	}
	for label, things := range byLabel {
		out.Groups = append(out.Groups, looseGroup{Label: label, Things: things})
	}
	groups, alone := gathered(vecs, left, alike(e))
	names := named(loose, groups)
	for g, group := range groups {
		one := looseGroup{Label: names[g], New: true}
		for _, i := range group {
			one.Things = append(one.Things, views[i])
		}
		out.Groups = append(out.Groups, one)
	}
	// The person's own first, and the larger first.
	slices.SortStableFunc(out.Groups, func(a, b looseGroup) int {
		if a.New != b.New {
			if b.New {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(len(b.Things), len(a.Things)), cmp.Compare(a.Label, b.Label))
	})
	for _, i := range alone {
		out.Rest = append(out.Rest, views[i])
	}
	return out, nil
}

// gathered puts together those of ids whose vectors are close: again and again the one with the most others close to
// it, with them, while there are groupFewest.
func gathered(vecs [][]float32, ids []int, least float32) (groups [][]int, alone []int) {
	close := map[int][]int{}
	for a, i := range ids {
		for _, j := range ids[a+1:] {
			if len(vecs[i]) > 0 && embed.Dot(vecs[i], vecs[j]) >= least {
				close[i], close[j] = append(close[i], j), append(close[j], i)
			}
		}
	}
	taken := map[int]bool{}
	for len(groups) < newMost {
		var best []int
		for _, i := range ids {
			if taken[i] {
				continue
			}
			group := []int{i}
			for _, j := range close[i] {
				if !taken[j] {
					group = append(group, j)
				}
			}
			if len(group) > len(best) {
				best = group
			}
		}
		if len(best) < groupFewest {
			break
		}
		slices.Sort(best) // the newest first, as they were given
		for _, i := range best {
			taken[i] = true
		}
		groups = append(groups, best)
	}
	for _, i := range ids {
		if !taken[i] {
			alone = append(alone, i)
		}
	}
	return groups, alone
}

// named gives each group what its titles say and the others' do not, or "".
func named(loose []store.Loose, groups [][]int) []string {
	m := &galaxy.Map{Theme: make([]int, len(loose)), Part: make([]int, len(loose))}
	titles, starts := make([]string, len(loose)), make([]string, len(loose))
	for i, l := range loose {
		m.Theme[i], m.Part[i] = galaxy.None, galaxy.None
		titles[i], starts[i] = l.Title, content.Bare(l.Start)
	}
	for g, group := range groups {
		m.Themes = append(m.Themes, galaxy.Theme{Parent: galaxy.None, Stars: len(group)})
		for _, i := range group {
			m.Theme[i] = g
		}
	}
	out := make([]string, len(groups))
	for g, names := range m.Names(titles, starts, 1, meaning) {
		if len(names) > 0 {
			first, size := utf8.DecodeRuneInString(names[0])
			out[g] = strings.ReplaceAll(string(unicode.ToUpper(first))+names[0][size:], "/", " ")
		}
	}
	return out
}

func (s *Server) tidy(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	out, err := s.tidyUp(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// toolSuggest is what suggest_collections does.
func (s *Server) toolSuggest(ctx context.Context, decode func(any) error) (any, error) {
	var in struct{ IDs, Kept []int64 }
	if err := decode(&in); err != nil {
		return nil, err
	}
	if len(in.IDs)+len(in.Kept) == 0 {
		return s.tidyUp(ctx)
	}
	if max(len(in.IDs), len(in.Kept)) > suggestIDs {
		return nil, errSuggestIDs
	}
	labels, err := s.labelsFor(ctx, in.IDs, in.Kept)
	return map[string]any{"labels": labels}, err
}
