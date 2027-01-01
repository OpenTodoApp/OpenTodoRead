// Package tabletop is the arithmetic of the tables (OpenSpec change tables): how large a card is, where new ones go,
// which ones belong together by where they lie, and which by what they mean.
package tabletop

import (
	"cmp"
	"math"
	"slices"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The widths of the cards, which web/src/tables/cards.ts has too, and the rooms between them.
const (
	articleWide = 248
	quoteWide   = 272
	noteWide    = 232
	// Gap is the room between the cards of a group, Aisle the one between two groups.
	Gap   = 24
	Aisle = 120
	// touching is how near two cards are at most to be of one group; a heading reaches further, down to what it is over.
	touching = 44
	reach    = 110
	// pageWide is how wide a table grows before it goes on below, and then a little more than it is high.
	pageWide = 640
)

// Point is a place on a table.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Box is a card's place and size.
type Box struct{ X, Y, W, H int }

// Sizes is how large a card is. Heights are those the app measured, by the card's id; without one it is worked out from the words.
type Sizes struct{ Heights map[string]int }

// Box is where a card lies.
func (s Sizes) Box(c store.Card) Box {
	lines := func(text string, each, most int) int {
		return min(most, (utf8.RuneCountInString(text)+each-1)/each)
	}
	b := Box{X: c.X, Y: c.Y}
	switch c.Kind {
	case store.CardArticle:
		b.W, b.H = articleWide, 52+23*max(1, lines(c.Title, 25, 4))
		if c.Picture != "" {
			b.H += 124
		}
	case store.CardQuote:
		b.W, b.H = quoteWide, 62+24*max(1, lines(c.Words, 29, 9))+20*lines(c.Note, 34, 3)
	case store.CardHeading:
		b.W, b.H = min(560, max(120, 17*utf8.RuneCountInString(c.Words))), 44*max(1, lines(c.Words, 32, 3))
	default:
		b.W, b.H = noteWide, 32+22*max(2, lines(c.Words, 26, 40))
	}
	if h := s.Heights[c.ID]; c.ID != "" && h > 0 && h < 4000 {
		b.H = h
	}
	return b
}

func (b Box) hits(o Box, room int) bool {
	return b.X < o.X+o.W+room && o.X < b.X+b.W+room && b.Y < o.Y+o.H+room && o.Y < b.Y+b.H+room
}

func around(boxes []Box) Box {
	if len(boxes) == 0 {
		return Box{}
	}
	x, y, right, foot := boxes[0].X, boxes[0].Y, math.MinInt, math.MinInt
	for _, b := range boxes {
		x, y, right, foot = min(x, b.X), min(y, b.Y), max(right, b.X+b.W), max(foot, b.Y+b.H)
	}
	return Box{x, y, right - x, foot - y}
}

// columns puts cards in columns from a corner, each under the shortest so far but for the
// highlights of an article, which stay under it, and gives the room they take. A heading
// that comes first goes over them all.
func (s Sizes) columns(cards []*store.Card, at Point) Box {
	from := at
	if len(cards) > 0 && cards[0].Kind == store.CardHeading {
		cards[0].X, cards[0].Y = at.X, at.Y
		from.Y += s.Box(*cards[0]).H + Gap
		cards = cards[1:]
	}
	n := len(cards)
	wide := min(6, max(1, int(math.Round(math.Sqrt(float64(n))))))
	foot := make([]int, wide)
	all := []Box{}
	col := 0
	for i, c := range cards {
		if i == 0 || !ofSame(c, cards[i-1]) {
			col = slices.Index(foot, slices.Min(foot))
		}
		c.X, c.Y = from.X+col*(quoteWide+Gap), from.Y+foot[col]
		b := s.Box(*c)
		foot[col] += b.H + Gap
		all = append(all, b)
	}
	return around(append(all, Box{at.X, at.Y, 0, 0}))
}

// ofSame says whether a highlight comes right after another card of its article: it stays under it.
func ofSame(c, before *store.Card) bool {
	return c.Kind == store.CardQuote && (c.Kept > 0 && c.Kept == before.Kept || c.Item > 0 && c.Item == before.Item)
}

// Lay gives new cards a place on a table: around at when there is room there, or else in the first room beside what is on it.
func (s Sizes) Lay(cards, there []store.Card, at *Point) {
	if len(cards) == 0 {
		return
	}
	taken := make([]Box, len(there))
	for i, c := range there {
		taken[i] = s.Box(c)
	}
	list := make([]*store.Card, len(cards))
	for i := range cards {
		list[i] = &cards[i]
	}
	if at == nil {
		s.columns(list, s.beside(list, taken))
		return
	}
	from := *at
	for range 400 { // further down until nothing is under them
		room := s.columns(list, from)
		if !slices.ContainsFunc(taken, func(b Box) bool { return b.hits(room, Gap/2) }) {
			return
		}
		from.Y += 48
	}
}

// beside is the first room, read as a page is, where new cards touch no group that is there: a table grows in rows, and
// not in one endless line.
func (s Sizes) beside(list []*store.Card, taken []Box) Point {
	all := around(taken)
	room := s.columns(list, Point{})
	wide := max(all.W, pageWide, all.H*7/5)
	for y := all.Y; y < all.Y+all.H+Aisle; y += 40 {
		for x := all.X; x == all.X || x+room.W <= all.X+wide; x += 40 {
			place := Box{x, y, room.W, room.H}
			if !slices.ContainsFunc(taken, func(b Box) bool { return b.hits(place, touching+Gap) }) {
				return Point{x, y}
			}
		}
	}
	return Point{all.X, all.Y + all.H + Aisle}
}

// Clear is how far down moved cards must go, all together, to lie over none of those that stay.
func (s Sizes) Clear(moved, still []store.Card) (down int) {
	boxes := make([]Box, len(moved))
	for i, c := range moved {
		boxes[i] = s.Box(c)
	}
	room := around(boxes)
	for range len(still) + 1 {
		hit := slices.IndexFunc(still, func(c store.Card) bool { return s.Box(c).hits(room, Gap) })
		if hit < 0 {
			break
		}
		b := s.Box(still[hit])
		down += b.Y + b.H + Gap - room.Y
		room.Y = b.Y + b.H + Gap
	}
	return down
}

// Spread lays groups one beside the other, in rows, from a corner.
func (s Sizes) Spread(groups [][]*store.Card, at Point) {
	area := 0
	for _, g := range groups {
		b := s.columns(g, at)
		area += (b.W + Aisle) * (b.H + Aisle)
	}
	wide := max(1200, int(math.Sqrt(float64(area)*1.7)))
	x, y, tall := at.X, at.Y, 0
	for _, g := range groups {
		b := s.columns(g, Point{x, y})
		if x > at.X && x+b.W > at.X+wide {
			x, y, tall = at.X, y+tall+Aisle, 0
			b = s.columns(g, Point{x, y})
		}
		x, tall = x+b.W+Aisle, max(tall, b.H)
	}
}

// Groups are the cards that belong together, by their place in cards: those that are linked and those that lie close. Each
// group, and the groups, are in the order they are read: from the top, line by line; a heading comes before what is under it.
func (s Sizes) Groups(cards []store.Card, links []store.TableLink) [][]int {
	n := len(cards)
	of := make([]int, n)
	boxes, at := make([]Box, n), map[string]int{}
	for i, c := range cards {
		of[i], boxes[i], at[c.ID] = i, s.Box(c), i
	}
	var find func(int) int
	find = func(i int) int {
		if of[i] != i {
			of[i] = find(of[i])
		}
		return of[i]
	}
	for i := range cards {
		for j := range i {
			if cards[i].Kind == store.CardHeading && cards[j].Kind == store.CardHeading {
				continue // two headings are two groups, until something joins them
			}
			if boxes[i].hits(boxes[j], touching) || over(cards, boxes, i, j) || over(cards, boxes, j, i) {
				of[find(i)] = find(j)
			}
		}
	}
	for _, l := range links {
		a, okA := at[l.From]
		b, okB := at[l.To]
		if okA && okB {
			of[find(a)] = find(b)
		}
	}
	by := map[int][]int{}
	for i := range cards {
		by[find(i)] = append(by[find(i)], i)
	}
	reads := func(a, b Box) int {
		if d := a.Y - b.Y; d < -60 || d > 60 {
			return d
		}
		return cmp.Or(cmp.Compare(a.X, b.X), cmp.Compare(a.Y, b.Y))
	}
	var groups [][]int
	for _, g := range by {
		groups = append(groups, byLines(g, boxes))
	}
	first := func(g []int) Box {
		all := make([]Box, len(g))
		for i, x := range g {
			all[i] = boxes[x]
		}
		return around(all)
	}
	slices.SortFunc(groups, func(a, b []int) int { return cmp.Or(reads(first(a), first(b)), cmp.Compare(a[0], b[0])) })
	return groups
}

// byLines orders the cards of a group: from the highest, all that begin on its line from left to right, then the next.
func byLines(g []int, boxes []Box) []int {
	slices.SortFunc(g, func(a, b int) int {
		return cmp.Or(cmp.Compare(boxes[a].Y, boxes[b].Y), cmp.Compare(boxes[a].X, boxes[b].X), cmp.Compare(a, b))
	})
	for from := 0; from < len(g); {
		to := from + 1
		for to < len(g) && boxes[g[to]].Y-boxes[g[from]].Y <= 60 {
			to++
		}
		slices.SortStableFunc(g[from:to], func(a, b int) int { return cmp.Compare(boxes[a].X, boxes[b].X) })
		from = to
	}
	return g
}

// over says whether card i is a heading right over card j.
func over(cards []store.Card, boxes []Box, i, j int) bool {
	h, b := boxes[i], boxes[j]
	return cards[i].Kind == store.CardHeading && cards[j].Kind != store.CardHeading &&
		b.Y >= h.Y && b.Y-(h.Y+h.H) < reach && b.X < h.X+max(h.W, 2*quoteWide) && h.X < b.X+b.W
}

// Gather groups things by their vectors: each goes to the closest of seeds (the headings a person wrote) when it is at
// least least close to it; the others are grouped among themselves, as alike as the whole of them allows. It gives the
// groups of the seeds, then the others, the largest first; those like nothing else come last, together. A nil vector is
// like nothing.
func Gather(vecs, seeds [][]float32, least float32) (bySeed [][]int, others [][]int) {
	bySeed = make([][]int, len(seeds))
	var left, alone []int
	for i, v := range vecs {
		if v == nil {
			alone = append(alone, i)
			continue
		}
		best, at := least, -1
		for s, seed := range seeds {
			if seed == nil || len(seed) != len(v) {
				continue
			}
			if d := embed.Dot(v, seed); d >= best {
				best, at = d, s
			}
		}
		if at >= 0 {
			bySeed[at] = append(bySeed[at], i)
		} else {
			left = append(left, i)
		}
	}
	for _, g := range alike(vecs, left) {
		if len(g) > 1 {
			others = append(others, g)
		} else {
			alone = append(alone, g...)
		}
	}
	slices.SortStableFunc(others, func(a, b []int) int { return cmp.Compare(len(b), len(a)) })
	if len(alone) > 0 {
		slices.Sort(alone)
		others = append(others, alone)
	}
	return bySeed, others
}

// alike joins the two groups that are most alike on average, again and again, as long as they are more alike than two
// things of all these usually are.
func alike(vecs [][]float32, of []int) [][]int {
	n := len(of)
	if n == 0 {
		return nil
	}
	sim := make([][]float64, n)
	var sum, square, pairs float64
	for i := range n {
		sim[i] = make([]float64, n)
		for j := range i {
			d := 0.0
			if len(vecs[of[i]]) == len(vecs[of[j]]) {
				d = float64(embed.Dot(vecs[of[i]], vecs[of[j]]))
			}
			sim[i][j], sim[j][i] = d, d
			sum, square, pairs = sum+d, square+d*d, pairs+1
		}
	}
	mean := sum / max(1, pairs)
	usual := mean + 0.5*math.Sqrt(max(0, square/max(1, pairs)-mean*mean))
	groups := make([][]int, n)
	for i := range n {
		groups[i] = []int{of[i]}
	}
	for {
		best, a, b := usual, -1, -1
		for i := range n {
			if groups[i] == nil {
				continue
			}
			for j := range i {
				if groups[j] != nil && sim[i][j] > best {
					best, a, b = sim[i][j], j, i
				}
			}
		}
		if a < 0 {
			break
		}
		na, nb := float64(len(groups[a])), float64(len(groups[b]))
		for k := range n {
			if groups[k] != nil && k != a && k != b {
				d := (sim[a][k]*na + sim[b][k]*nb) / (na + nb)
				sim[a][k], sim[k][a] = d, d
			}
		}
		groups[a], groups[b] = append(groups[a], groups[b]...), nil
	}
	return slices.DeleteFunc(groups, func(g []int) bool { return g == nil })
}
