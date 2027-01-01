package server

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/tabletop"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// The tables (OpenSpec change tables): free spaces where a person lays out articles, highlights and notes, links them,
// and writes a text of their own from them. No AI is needed.
func (s *Server) tableRoutes() {
	s.handle("GET /api/v1/tables", signedIn, s.tables)
	s.handle("POST /api/v1/tables", signedIn, s.addTable)
	s.handle("GET /api/v1/tables/{id}", signedIn, s.table)
	s.handle("PATCH /api/v1/tables/{id}", signedIn, s.changeTable)
	s.handle("DELETE /api/v1/tables/{id}", signedIn, s.removeTable)
	s.handle("POST /api/v1/tables/{id}/cards", signedIn, s.layCards)
	s.handle("POST /api/v1/tables/{id}/arrange", signedIn, s.arrangeCards)
	s.handle("GET /api/v1/tables/{id}/offers", signedIn, s.tableOffers)
	s.handle("GET /api/v1/tables/{id}/draft", signedIn, s.tableDraft)
	s.handle("GET /api/v1/tables/{id}/text", signedIn, s.tableText)
}

const (
	// layMost is how many things are laid at once, and layCollection how many of a collection.
	layMost       = 200
	layCollection = 60
	// offersMost is how many things are offered for a table, and offersFrom how many of its cards they are close to.
	offersMost = 24
	offersFrom = 8
	// maxTableBody is enough for the longest text of a table.
	maxTableBody = 1 << 20
)

var (
	errTable     = &failure{http.StatusBadRequest, "table", "A table has a name of at most 120 characters. A note has at most 4000, the words on a link at most 80, and a text takes only cards of its table."}
	errTableFull = &failure{http.StatusConflict, "table_full", fmt.Sprintf("There is no more room: a table holds %d cards, and there are at most %d tables.", store.MaxCards, store.MaxTables)}
	errNoTable   = &failure{http.StatusNotFound, "not_found", "This person has no such table; list_tables names them."}
	errTablePage = &failure{http.StatusConflict, "page_changed", "The text was changed elsewhere since this copy of it. Read it again, then write."}
)

func tableErr(err error) error {
	switch {
	case errors.Is(err, store.ErrTable):
		return errTable
	case errors.Is(err, store.ErrTableFull):
		return errTableFull
	case errors.Is(err, store.ErrPageChanged):
		return errTablePage
	case errors.Is(err, store.ErrNotFound):
		return errNoTable
	}
	return err
}

// tableView is a table as it is read: Groups are the cards that belong together, because they are linked or lie close, each
// in the order it is read.
type tableView struct {
	*store.Table
	Groups [][]string `json:"groups"`
}

func (s *Server) tableOf(ctx context.Context, id string) (*tableView, error) {
	t, err := s.Store.Table(ctx, id)
	if err != nil {
		return nil, tableErr(err)
	}
	return &tableView{t, groupsOf(t)}, nil
}

func groupsOf(t *store.Table) [][]string {
	cards := onTable(t)
	out := [][]string{}
	for _, g := range (tabletop.Sizes{}).Groups(cards, t.Links) {
		ids := make([]string, len(g))
		for i, at := range g {
			ids[i] = cards[at].ID
		}
		out = append(out, ids)
	}
	return out
}

func onTable(t *store.Table) []store.Card {
	return slices.DeleteFunc(slices.Clone(t.Cards), func(c store.Card) bool { return c.Off })
}

func (s *Server) tables(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	all, err := s.Store.Tables(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"tables": all})
	return nil
}

// toLay is what to lay on a table.
type toLay struct {
	Items []int64 `json:"items"`
	Kept  []int64 `json:"kept"`
	Marks []int64 `json:"marks"`
	// Collection lays what is in one, at most layCollection things.
	Collection string `json:"collection"`
	// Highlights lays the highlights of what is laid too.
	Highlights bool `json:"highlights"`
	// Of lays the highlights of an article that is on the table, beside it.
	Of string `json:"of"`
	// At is where; without it, beside what is there.
	At *tabletop.Point `json:"at"`
}

func (l *toLay) nothing() bool {
	return len(l.Items)+len(l.Kept)+len(l.Marks) == 0 && l.Collection == "" && l.Of == ""
}

// laid is what was laid: Cards are all that was asked for, with those that were on the table already, There how many
// of them those are.
type laid struct {
	Cards  []store.Card `json:"cards"`
	There  int          `json:"there"`
	Groups [][]string   `json:"groups"`
}

func (s *Server) addTable(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		Name string `json:"name"`
		toLay
	}
	if err := read(r, &in); err != nil {
		return err
	}
	t, err := s.makeTable(r.Context(), in.Name, in.toLay)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, t)
	return nil
}

func (s *Server) makeTable(ctx context.Context, name string, l toLay) (*tableView, error) {
	if l.Of != "" || len(l.Items)+len(l.Kept)+len(l.Marks) > layMost {
		return nil, errTable
	}
	id, err := s.Store.AddTable(ctx, name, s.Now())
	if err != nil {
		return nil, tableErr(err)
	}
	if !l.nothing() {
		if _, err := s.layOn(ctx, id, l); err != nil {
			_ = s.Store.RemoveTable(context.WithoutCancel(ctx), id) // nothing half made is left
			return nil, err
		}
	}
	return s.tableOf(ctx, id)
}

func (s *Server) table(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	t, err := s.tableOf(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, t)
	return nil
}

func (s *Server) changeTable(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in store.TableChange
	if err := read(r, &in); err != nil {
		return err
	}
	id := r.PathValue("id")
	if err := s.Store.ChangeTable(r.Context(), id, in, s.Now()); err != nil {
		return tableErr(err)
	}
	t, err := s.tableOf(r.Context(), id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"pageN": t.PageN, "changed": t.Changed, "groups": t.Groups})
	return nil
}

func (s *Server) removeTable(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveTable(r.Context(), r.PathValue("id")); err != nil {
		return tableErr(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) layCards(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in toLay
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.layOn(r.Context(), r.PathValue("id"), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

func (s *Server) layOn(ctx context.Context, id string, l toLay) (*laid, error) {
	t, err := s.Store.Table(ctx, id)
	if err != nil {
		return nil, tableErr(err)
	}
	if l.nothing() || len(l.Items)+len(l.Kept)+len(l.Marks) > layMost {
		return nil, errTable
	}
	things := []store.ToLay{}
	if l.Collection != "" {
		if things, err = s.Store.CollectionToLay(ctx, l.Collection, layCollection); err != nil {
			return nil, err
		}
	}
	for _, x := range l.Items {
		things = append(things, store.ToLay{Item: x})
	}
	for _, x := range l.Kept {
		things = append(things, store.ToLay{Kept: x})
	}
	for _, x := range l.Marks {
		things = append(things, store.ToLay{Mark: x})
	}
	on := onTable(t)
	if l.Of != "" {
		at := slices.IndexFunc(on, func(c store.Card) bool { return c.ID == l.Of })
		if at < 0 || on[at].Kept == 0 {
			return nil, errTable
		}
		if things, err = s.Store.MarksToLay(ctx, nil, []int64{on[at].Kept}); err != nil {
			return nil, err
		}
		if l.At == nil {
			b := (tabletop.Sizes{}).Box(on[at])
			l.At = &tabletop.Point{X: b.X + b.W + tabletop.Gap, Y: b.Y}
		}
	}
	if l.Highlights {
		if things, err = s.withMarks(ctx, things); err != nil {
			return nil, err
		}
	}
	all, err := s.Store.Laid(ctx, id, things)
	if err != nil {
		return nil, err
	}
	out := &laid{Cards: []store.Card{}}
	var fresh []store.Card
	for _, c := range all {
		if c.ID != "" && !c.Off {
			out.Cards, out.There = append(out.Cards, c), out.There+1
		} else {
			fresh = append(fresh, c)
		}
	}
	if len(fresh) > 0 {
		(tabletop.Sizes{}).Lay(fresh, on, l.At)
		if err := s.Store.Lay(ctx, id, fresh, s.Now()); err != nil {
			return nil, tableErr(err)
		}
	}
	out.Cards = append(out.Cards, fresh...)
	if t, err = s.Store.Table(ctx, id); err != nil {
		return nil, tableErr(err)
	}
	out.Groups = groupsOf(t)
	return out, nil
}

// withMarks puts after each article and kept thing its highlights.
func (s *Server) withMarks(ctx context.Context, things []store.ToLay) ([]store.ToLay, error) {
	var items, kept []int64
	for _, t := range things {
		switch {
		case t.Mark > 0:
		case t.Item > 0:
			items = append(items, t.Item)
		default:
			kept = append(kept, t.Kept)
		}
	}
	marks, err := s.Store.MarksToLay(ctx, items, kept)
	if err != nil {
		return nil, err
	}
	var out []store.ToLay
	for _, t := range things {
		out = append(out, t)
		for _, m := range marks {
			if t.Mark == 0 && (t.Item > 0 && m.Item == t.Item || t.Item == 0 && m.Kept == t.Kept) && len(out) < layMost {
				out = append(out, m)
			}
		}
	}
	return out, nil
}

// arranging is how to put a table in order: by what its cards mean, or by how they are linked.
type arranging struct {
	By string `json:"by"`
	// Cards are those to put in order; none are all of them.
	Cards []string `json:"cards"`
	// Heights are those of the cards as they are drawn, when the one who asks knows them.
	Heights map[string]int `json:"heights"`
}

// placed is where a card is.
type placed struct {
	ID string `json:"id"`
	tabletop.Point
}

// arranged is where the cards were put, and where they were: changing the table back to Was takes it back.
type arranged struct {
	Cards  []placed   `json:"cards"`
	Was    []placed   `json:"was"`
	Groups [][]string `json:"groups"`
}

func (s *Server) arrangeCards(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in arranging
	if err := read(r, &in); err != nil {
		return err
	}
	out, err := s.arrangeTable(r.Context(), r.PathValue("id"), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, out)
	return nil
}

// arrangeTable puts the cards of a table in order. By meaning, each goes under the heading it is closest to, among those the
// person wrote, and the others with those like them.
func (s *Server) arrangeTable(ctx context.Context, id string, in arranging) (*arranged, error) {
	t, err := s.Store.Table(ctx, id)
	if err != nil {
		return nil, tableErr(err)
	}
	sizes := tabletop.Sizes{Heights: in.Heights}
	cards, still := onTable(t), []store.Card{}
	if len(in.Cards) > 0 {
		still = slices.DeleteFunc(slices.Clone(cards), func(c store.Card) bool { return slices.Contains(in.Cards, c.ID) })
		cards = slices.DeleteFunc(cards, func(c store.Card) bool { return !slices.Contains(in.Cards, c.ID) })
	}
	out := &arranged{Cards: []placed{}, Was: []placed{}, Groups: [][]string{}}
	if len(cards) == 0 {
		return out, nil
	}
	corner := tabletop.Point{X: cards[0].X, Y: cards[0].Y}
	for _, c := range cards {
		corner = tabletop.Point{X: min(corner.X, c.X), Y: min(corner.Y, c.Y)}
		out.Was = append(out.Was, placed{c.ID, tabletop.Point{X: c.X, Y: c.Y}})
	}
	var groups [][]*store.Card
	switch in.By {
	case "links":
		groups = byLinks(cards, t.Links)
	case "", "meaning":
		if groups, err = s.byMeaning(ctx, cards); err != nil {
			return nil, err
		}
	default:
		return nil, errTable
	}
	sizes.Spread(groups, corner)
	if down := sizes.Clear(cards, still); down > 0 { // the others stay, and nothing goes over them
		sizes.Spread(groups, tabletop.Point{X: corner.X, Y: corner.Y + down})
	}
	change := store.TableChange{}
	for i := range cards {
		c := &cards[i]
		change.Cards = append(change.Cards, store.CardChange{ID: c.ID, X: &c.X, Y: &c.Y})
		out.Cards = append(out.Cards, placed{c.ID, tabletop.Point{X: c.X, Y: c.Y}})
	}
	if err := s.Store.ChangeTable(ctx, id, change, s.Now()); err != nil {
		return nil, tableErr(err)
	}
	if t, err = s.Store.Table(ctx, id); err != nil {
		return nil, tableErr(err)
	}
	out.Groups = groupsOf(t)
	return out, nil
}

// byLinks groups cards that are linked, one way or through others; those without a link come last, together.
func byLinks(cards []store.Card, links []store.TableLink) [][]*store.Card {
	// Far apart, only a link holds two cards together.
	apart := slices.Clone(cards)
	for i := range apart {
		apart[i].X, apart[i].Y = 0, i*100000
	}
	var groups [][]*store.Card
	var alone []*store.Card
	for _, g := range (tabletop.Sizes{}).Groups(apart, links) {
		one := make([]*store.Card, len(g))
		for i, at := range g {
			one[i] = &cards[at]
		}
		if len(one) == 1 {
			alone = append(alone, one[0])
			continue
		}
		groups = append(groups, headingFirst(one))
	}
	if len(alone) > 0 {
		groups = append(groups, alone)
	}
	return groups
}

func headingFirst(g []*store.Card) []*store.Card {
	slices.SortStableFunc(g, func(a, b *store.Card) int {
		return cmp.Compare(b2i(b.Kind == store.CardHeading), b2i(a.Kind == store.CardHeading))
	})
	return g
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// byMeaning groups cards by what they say. An article has its vector; the words of the others get one now.
func (s *Server) byMeaning(ctx context.Context, cards []store.Card) ([][]*store.Card, error) {
	e := s.embedder(ctx)
	var heads, rest []*store.Card
	for i := range cards {
		if c := &cards[i]; c.Kind == store.CardHeading && strings.TrimSpace(c.Words) != "" {
			heads = append(heads, c)
		} else {
			rest = append(rest, c)
		}
	}
	vecs := make([][]float32, len(rest))
	var texts []string
	var of []int
	for i, c := range rest {
		if c.Kind == store.CardArticle && c.Item > 0 {
			v, err := s.itemVector(ctx, e, c.Item)
			if err != nil {
				return nil, err
			}
			if vecs[i] = v; v != nil {
				continue
			}
		}
		if text := strings.TrimSpace(c.Title + "\n\n" + c.Words); text != "" {
			texts, of = append(texts, truncate(text, vecText)), append(of, i)
		}
	}
	for _, h := range heads {
		texts = append(texts, h.Words)
	}
	seeds := make([][]float32, len(heads))
	for from := 0; from < len(texts); from += vecBatch {
		batch := texts[from:min(len(texts), from+vecBatch)]
		got, err := s.embedPatiently(ctx, e, batch)
		if err != nil || len(got) != len(batch) {
			// The model is away: what has no vector goes with what is like nothing.
			s.Log.Warn("vectors of a table", "error", err)
			break
		}
		for i, v := range got {
			if at := from + i; at < len(of) {
				vecs[of[at]] = v
			} else {
				seeds[at-len(of)] = v
			}
		}
	}
	bySeed, others := tabletop.Gather(vecs, seeds, floor(e))
	var groups [][]*store.Card
	group := func(first []*store.Card, of []int) {
		for _, i := range of {
			first = append(first, rest[i])
		}
		groups = append(groups, first)
	}
	for i, g := range bySeed {
		group([]*store.Card{heads[i]}, g)
	}
	for _, g := range others {
		group(nil, g)
	}
	return groups, nil
}

func (s *Server) tableOffers(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	cards, near, err := s.offers(r.Context(), r.PathValue("id"), r.URL.Query().Get("q"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"cards": cards, "near": near})
	return nil
}

// offers are things the person has that are not on the table: those that q finds, or, without it, those closest to what
// is on it, which near counts, and then their last highlights and what they kept last. The highlights come first.
func (s *Server) offers(ctx context.Context, id, q string) (cards []store.Card, near int, err error) {
	t, err := s.Store.Table(ctx, id)
	if err != nil {
		return nil, 0, tableErr(err)
	}
	if q = strings.Join(strings.Fields(q), " "); len(q) > 200 {
		return nil, 0, errUnclear
	}
	var things []store.ToLay
	on := onTable(t)
	switch {
	case q != "":
		if things, err = s.Store.FindMarks(ctx, strings.Fields(q), offersMost/3); err != nil {
			return nil, 0, err
		}
		kept, err := s.searchKept(ctx, q, offersMost/3)
		if err != nil {
			return nil, 0, err
		}
		for _, k := range kept {
			things = append(things, store.ToLay{Kept: k})
		}
		items, err := s.Store.Items(ctx, store.Query{Search: q, Now: s.Now(), Limit: offersMost})
		if err != nil {
			return nil, 0, err
		}
		for _, it := range items {
			things = append(things, store.ToLay{Item: it.ID})
		}
	case len(on) > 0:
		if things, err = s.closeToTable(ctx, on); err != nil {
			return nil, 0, err
		}
	}
	nearby := len(things)
	if q == "" && nearby < offersMost {
		marks, err := s.Store.FindMarks(ctx, nil, offersMost/2)
		if err != nil {
			return nil, 0, err
		}
		things = append(things, marks...)
		kept, err := s.Store.Memory(ctx, store.MemoryQuery{Limit: offersMost / 2})
		if err != nil {
			return nil, 0, err
		}
		for _, k := range kept {
			things = append(things, store.ToLay{Kept: k.ID})
		}
	}
	// The close ones first, then the last of the person's; what is on the table, or offered already, is left out.
	cards = []store.Card{}
	seen := map[string]bool{}
	for i, some := range [][]store.ToLay{things[:nearby], things[nearby:]} {
		laid, err := s.Store.Laid(ctx, id, some)
		if err != nil {
			return nil, 0, err
		}
		for _, c := range laid {
			what := fmt.Sprint(c.Kind, c.Mark, "/", c.Item, "/", c.Kept)
			if (c.ID != "" && !c.Off) || seen[what] || len(cards) == offersMost {
				continue
			}
			seen[what] = true
			c.ID, c.Off = "", false
			cards = append(cards, c)
			if i == 0 && q == "" {
				near++
			}
		}
	}
	return cards, near, nil
}

// closeToTable are the highlights, the kept things and the articles closest to the cards last laid.
func (s *Server) closeToTable(ctx context.Context, on []store.Card) ([]store.ToLay, error) {
	e := s.embedder(ctx)
	if err := s.loadKept(ctx, e.Name()); err != nil {
		return nil, err
	}
	slices.SortStableFunc(on, func(a, b store.Card) int { return cmp.Compare(b.Z, a.Z) })
	var vecs [][]float32
	var texts []string
	for _, c := range on[:min(offersFrom, len(on))] {
		if c.Kind == store.CardArticle && c.Item > 0 {
			v, err := s.itemVector(ctx, e, c.Item)
			if err != nil {
				return nil, err
			}
			if v != nil {
				vecs = append(vecs, v)
				continue
			}
		}
		if text := strings.TrimSpace(c.Title + "\n\n" + c.Words); text != "" {
			texts = append(texts, truncate(text, vecText))
		}
	}
	if len(texts) > 0 {
		got, err := s.embedPatiently(ctx, e, texts)
		if err != nil {
			s.Log.Warn("vectors of a table", "error", err)
		}
		vecs = append(vecs, got...)
	}
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return nil, err
	}
	s.kept.mu.RLock()
	keptIndex := s.kept.index
	s.kept.mu.RUnlock()
	least := e.Threshold()
	var kept, items [][]int64
	for _, v := range vecs {
		if keptIndex != nil {
			kept = append(kept, best(hits(keptIndex.Search(v, offersMost, vindex.Options{})), least))
		}
		items = append(items, s.nearest(v, least, 0, offersMost))
	}
	near := fuseIDs(offersMost/2, kept...)
	marks, err := s.Store.MarksToLay(ctx, nil, near)
	if err != nil {
		return nil, err
	}
	var things []store.ToLay
	for _, k := range near { // one highlight of each, the closest things first
		if at := slices.IndexFunc(marks, func(m store.ToLay) bool { return m.Kept == k && !laidMark(on, m.Mark) }); at >= 0 {
			things = append(things, marks[at])
		}
	}
	for _, k := range near {
		things = append(things, store.ToLay{Kept: k})
	}
	for _, i := range fuseIDs(offersMost, items...) {
		things = append(things, store.ToLay{Item: i})
	}
	return things, nil
}

func laidMark(on []store.Card, mark int64) bool {
	return slices.ContainsFunc(on, func(c store.Card) bool { return c.Kind == store.CardQuote && c.Mark == mark })
}

func (s *Server) tableDraft(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	t, err := s.Store.Table(r.Context(), r.PathValue("id"))
	if err != nil {
		return tableErr(err)
	}
	s.answer(w, http.StatusOK, map[string]any{"page": draftOf(t)})
	return nil
}

// draftOf is a text begun from the table as it lies: group by group, headings as titles, notes as words, and the
// articles and highlights in between. Nothing is made up: the order is where the person put things.
func draftOf(t *store.Table) []store.Block {
	at := map[string]store.Card{}
	for _, c := range t.Cards {
		at[c.ID] = c
	}
	out := []store.Block{}
	say := func(words string) {
		if words = strings.TrimSpace(words); words == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Card == "" && !strings.HasPrefix(out[n-1].Words, "## ") && !strings.HasPrefix(words, "## ") {
			out[n-1].Words += "\n\n" + words
			return
		}
		out = append(out, store.Block{Words: words})
	}
	for _, g := range groupsOf(t) {
		for _, id := range g {
			switch c := at[id]; c.Kind {
			case store.CardHeading:
				if words := strings.Join(strings.Fields(c.Words), " "); words != "" {
					say("## " + words)
				}
			case store.CardNote:
				say(c.Words)
			default:
				out = append(out, store.Block{Card: c.ID})
			}
		}
	}
	return out
}

func (s *Server) tableText(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	t, err := s.Store.Table(r.Context(), r.PathValue("id"))
	if err != nil {
		return tableErr(err)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	_, _ = w.Write([]byte(textOf(t, lang(r.URL.Query().Get("lang")))))
	return nil
}

var (
	sourcesWord  = map[string]string{"en": "Sources", "it": "Fonti", "uk": "Джерела", "ru": "Источники"}
	untitledWord = map[string]string{"en": "Untitled table", "it": "Tavolo senza nome", "uk": "Стіл без назви", "ru": "Стол без названия"}
)

// textOf is the text of a table as Markdown, or a draft of it when there is none yet: what was taken from others is
// quoted, with a number, and the numbers are the list of sources at its end.
func textOf(t *store.Table, l string) string {
	page := t.Page
	if len(page) == 0 {
		page = draftOf(t)
	}
	at := map[string]store.Card{}
	for _, c := range t.Cards {
		at[c.ID] = c
	}
	var b strings.Builder
	var sources []store.Card
	cite := func(c store.Card) int {
		i := slices.IndexFunc(sources, func(o store.Card) bool {
			return c.URL != "" && c.URL == o.URL || c.URL == "" && c.Title == o.Title && c.Source == o.Source
		})
		if i < 0 {
			sources = append(sources, c)
			i = len(sources) - 1
		}
		return i + 1
	}
	fmt.Fprintf(&b, "# %s\n", cmp.Or(plainMarkdown(t.Name), untitledWord[l]))
	for _, p := range page {
		c, ok := at[p.Card]
		switch {
		case p.Card == "":
			fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(p.Words))
		case !ok:
		case c.Kind == store.CardNote:
			fmt.Fprintf(&b, "\n%s\n", strings.TrimSpace(c.Words))
		case c.Kind == store.CardHeading:
			fmt.Fprintf(&b, "\n## %s\n", strings.Join(strings.Fields(c.Words), " "))
		case c.Kind == store.CardQuote:
			fmt.Fprintf(&b, "\n> %s [%d]\n", plainMarkdown(strings.Join(strings.Fields(c.Words), " ")), cite(c))
		default:
			fmt.Fprintf(&b, "\n%s [%d]\n", plainMarkdown(c.Title), cite(c))
		}
	}
	if len(sources) > 0 {
		fmt.Fprintf(&b, "\n## %s\n\n", sourcesWord[l])
	}
	for i, c := range sources {
		parts := []string{}
		for _, p := range []string{c.Author, c.Title, c.Source} {
			if p = strings.TrimSpace(p); p != "" && !slices.Contains(parts, p) {
				parts = append(parts, p)
			}
		}
		if !c.Published.IsZero() {
			parts = append(parts, c.Published.UTC().Format("2006-01-02"))
		}
		fmt.Fprintf(&b, "%d. %s", i+1, plainMarkdown(strings.Join(parts, ", ")))
		if c.URL != "" {
			fmt.Fprintf(&b, ". <%s>", c.URL)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// plainMarkdown writes words of others so that none of their signs is read as Markdown or HTML.
func plainMarkdown(s string) string {
	return markdownSigns.Replace(s)
}

var markdownSigns = strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`, "<", `\<`, "#", `\#`)

// tableCall is what an agent asks of a table: to make it, lay things on it, write on it and change it, in this order.
type tableCall struct {
	ID  string `json:"id"`
	Lay *toLay `json:"lay"`
	// Arrange puts it in order at the end: meaning or links.
	Arrange string `json:"arrange"`
	store.TableChange
}

func (s *Server) tableByAgent(ctx context.Context, in tableCall) (any, error) {
	made := in.ID == ""
	if made {
		name := ""
		if in.Name != nil {
			name = *in.Name
		}
		id, err := s.Store.AddTable(ctx, name, s.Now())
		if err != nil {
			return nil, tableErr(err)
		}
		in.ID = id
	}
	change := func() error {
		if in.Lay != nil {
			if _, err := s.layOn(ctx, in.ID, *in.Lay); err != nil {
				return err
			}
		}
		if err := s.newCardsBeside(ctx, in.ID, in.Cards); err != nil {
			return err
		}
		if err := s.Store.ChangeTable(ctx, in.ID, in.TableChange, s.Now()); err != nil {
			return tableErr(err)
		}
		if in.Arrange != "" {
			if _, err := s.arrangeTable(ctx, in.ID, arranging{By: in.Arrange}); err != nil {
				return err
			}
		}
		return nil
	}
	if err := change(); err != nil {
		if made {
			_ = s.Store.RemoveTable(context.WithoutCancel(ctx), in.ID)
		}
		return nil, err
	}
	t, err := s.tableOf(ctx, in.ID)
	return map[string]any{"table": t}, err
}

// newCardsBeside gives notes and headings that are not on the table yet, and come without a place, one beside the others.
func (s *Server) newCardsBeside(ctx context.Context, id string, changes []store.CardChange) error {
	t, err := s.Store.Table(ctx, id)
	if err != nil {
		return tableErr(err)
	}
	var fresh []store.Card
	var of []int
	for i, c := range changes {
		known := slices.ContainsFunc(t.Cards, func(o store.Card) bool { return o.ID == c.ID })
		if known || c.X != nil || c.Y != nil {
			continue
		}
		n := store.Card{Kind: c.Kind}
		if c.Words != nil {
			n.Words = *c.Words
		}
		fresh, of = append(fresh, n), append(of, i)
	}
	(tabletop.Sizes{}).Lay(fresh, onTable(t), nil)
	for i, at := range of {
		changes[at].X, changes[at].Y = &fresh[i].X, &fresh[i].Y
	}
	return nil
}
