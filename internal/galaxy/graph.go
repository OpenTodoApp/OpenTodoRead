package galaxy

import (
	"math"
	"math/rand/v2"
	"slices"
)

// edge ties a star to another: weight is how close they are, then how strongly they are tied.
type edge struct {
	to     int
	weight float32
}

// closest lists the near closest stars of each, best first. The stars are first sorted into cells around a few of them
// (k-means), and each looks only in the cells closest to it: many times less work than comparing them all.
func closest(rows [][]float32, rnd *rand.Rand) [][]edge {
	n := len(rows)
	cells := max(1, int(math.Sqrt(float64(n))))
	look := max(6, cells/12)
	if n < 1500 { // few enough to compare them all
		cells, look = 1, 1
	}
	centres := make([][]float32, cells)
	for i, at := range rnd.Perm(n)[:cells] {
		centres[i] = slices.Clone(rows[at])
	}
	in := make([][]int, cells)
	for range 6 {
		for c := range in {
			in[c] = in[c][:0]
		}
		for i, r := range rows {
			best, at := float32(-2), 0
			for c, centre := range centres {
				if s := dot(r, centre); s > best {
					best, at = s, c
				}
			}
			in[at] = append(in[at], i)
		}
		if cells == 1 {
			break
		}
		for c, members := range in {
			if len(members) == 0 {
				continue // it stays where it was
			}
			clear(centres[c])
			for _, i := range members {
				for j, x := range rows[i] {
					centres[c][j] += x
				}
			}
			unit(centres[c])
		}
	}
	out := make([][]edge, n)
	order := make([]edge, cells)
	for i, r := range rows {
		for c, centre := range centres {
			order[c] = edge{c, dot(r, centre)}
		}
		slices.SortFunc(order, stronger)
		var list []edge
		for _, c := range order[:min(look, cells)] {
			for _, j := range in[c.to] {
				if j == i {
					continue
				}
				e := edge{j, dot(r, rows[j])}
				if len(list) == near && stronger(e, list[near-1]) >= 0 {
					continue
				}
				at, _ := slices.BinarySearchFunc(list, e, stronger)
				if len(list) == near {
					list = list[:near-1]
				}
				list = slices.Insert(list, at, e)
			}
		}
		out[i] = list
	}
	return out
}

func stronger(a, b edge) int {
	switch {
	case a.weight > b.weight:
		return -1
	case a.weight < b.weight:
		return 1
	}
	return a.to - b.to
}

// tie makes one graph of who is close to whom. A star is tied to its closest with 1 and to the others by how much
// farther they are, so that a star of a sparse region is tied as well as one of a crowd; two stars that are each among
// the other's closest are tied more.
func tie(close [][]edge) [][]edge {
	g := make([][]edge, len(close))
	one := make([]map[int]float32, len(close))
	for i, list := range close {
		one[i] = make(map[int]float32, len(list))
		if len(list) == 0 {
			continue
		}
		first := float64(1 - list[0].weight)
		// The width at which the weights add up to log2(near).
		lo, hi, width := 0.0, 10.0, 1.0
		for range 24 {
			width = (lo + hi) / 2
			var sum float64
			for _, e := range list {
				sum += math.Exp(-(float64(1-e.weight) - first) / width)
			}
			if sum > math.Log2(near) {
				hi = width
			} else {
				lo = width
			}
		}
		for _, e := range list {
			one[i][e.to] = float32(math.Exp(-(float64(1-e.weight) - first) / width))
		}
	}
	for i, list := range close {
		for _, e := range list {
			a, b := one[i][e.to], one[e.to][i]
			if b > 0 && i > e.to {
				continue // tied from the other side
			}
			w := a + b - a*b
			g[i] = append(g[i], edge{e.to, w})
			g[e.to] = append(g[e.to], edge{i, w})
		}
	}
	return g
}

// communities groups the stars that are tied more among themselves than chance would have it (Louvain); the higher
// fine is, the smaller the groups. It gives each star the number of its group.
func communities(g [][]edge, fine float64) []int {
	of := make([]int, len(g))
	for i := range of {
		of[i] = i
	}
	self := make([]float64, len(g)) // twice the weight inside each node, once nodes are groups
	for {
		n := len(g)
		in := make([]int, n)
		degree, total := make([]float64, n), make([]float64, n)
		var all float64
		for i := range g {
			in[i] = i
			degree[i] = self[i]
			for _, e := range g[i] {
				degree[i] += float64(e.weight)
			}
			total[i] = degree[i]
			all += degree[i]
		}
		if all == 0 {
			return of
		}
		moved := false
		to := map[int]float64{}
		for range 20 {
			moves := 0
			for i := range g {
				clear(to)
				for _, e := range g[i] {
					to[in[e.to]] += float64(e.weight)
				}
				was := in[i]
				total[was] -= degree[i]
				best, gain := was, to[was]-fine*total[was]*degree[i]/all
				for _, e := range g[i] { // in the order of the edges, so that the same graph gives the same groups
					c := in[e.to]
					if got := to[c] - fine*total[c]*degree[i]/all; got > gain+1e-9 {
						best, gain = c, got
					}
				}
				total[best] += degree[i]
				if best != was {
					in[i], moved = best, true
					moves++
				}
			}
			if moves == 0 {
				break
			}
		}
		if !moved {
			return of
		}
		// The groups become the nodes of a smaller graph.
		number := map[int]int{}
		for i := range in {
			if _, ok := number[in[i]]; !ok {
				number[in[i]] = len(number)
			}
			in[i] = number[in[i]]
		}
		for i := range of {
			of[i] = in[of[i]]
		}
		inside := make([]float64, len(number))
		between := make([]map[int]float32, len(number))
		for i := range g {
			c := in[i]
			inside[c] += self[i]
			if between[c] == nil {
				between[c] = map[int]float32{}
			}
			for _, e := range g[i] {
				if d := in[e.to]; d == c {
					inside[c] += float64(e.weight)
				} else {
					between[c][d] += e.weight
				}
			}
		}
		g, self = make([][]edge, len(number)), inside
		for c, ties := range between {
			for d, w := range ties {
				g[c] = append(g[c], edge{d, w})
			}
			slices.SortFunc(g[c], func(a, b edge) int { return a.to - b.to })
		}
	}
}

// themes finds the themes, largest first, and the smaller ones inside those that are large.
func (m *Map) themes(g [][]edge) {
	all := make([]int, len(g))
	for i := range all {
		all[i] = i
	}
	for _, stars := range groups(g, all, wide) {
		t := len(m.Themes)
		m.Themes = append(m.Themes, Theme{Parent: None, Stars: len(stars)})
		for _, i := range stars {
			m.Theme[i] = t
		}
	}
	for t := range len(m.Themes) {
		if m.Themes[t].Stars < split {
			continue
		}
		var stars []int
		for i, of := range m.Theme {
			if of == t {
				stars = append(stars, i)
			}
		}
		parts := groups(g, stars, fine)
		if len(parts) < 2 {
			continue
		}
		for _, part := range parts {
			for _, i := range part {
				m.Part[i] = len(m.Themes)
			}
			m.Themes = append(m.Themes, Theme{Parent: t, Stars: len(part)})
		}
	}
}

// groups are the communities among stars that have at least fewest, largest first.
func groups(g [][]edge, stars []int, fine float64) [][]int {
	at := make(map[int]int, len(stars))
	for i, s := range stars {
		at[s] = i
	}
	sub := make([][]edge, len(stars))
	for i, s := range stars {
		for _, e := range g[s] {
			if j, ok := at[e.to]; ok {
				sub[i] = append(sub[i], edge{j, e.weight})
			}
		}
	}
	by := map[int][]int{}
	for i, c := range communities(sub, fine) {
		by[c] = append(by[c], stars[i])
	}
	var out [][]int
	for _, members := range by {
		if len(members) >= fewest {
			out = append(out, members)
		}
	}
	slices.SortFunc(out, func(a, b []int) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return a[0] - b[0]
	})
	return out
}
