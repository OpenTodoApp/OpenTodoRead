package galaxy

import (
	"math"
	"math/rand/v2"
	"slices"
)

// The curve of UMAP's layout for a least distance of about 0.15: stars tied together come close, not on top of each
// other.
const (
	curveA = 1.25
	curveB = 0.92
	// spread is the width of the map the layout works on; the map given is within about 1 of its middle.
	spread = 10
	// push is how many stars each pull pushes away.
	push = 4
)

// place finds where each star is.
func (m *Map) place(rows [][]float32, g [][]edge, was func(i int) (Point, bool), rnd *rand.Rand) {
	n := len(rows)
	at := m.Points
	known := 0
	have := make([]bool, n)
	if was != nil {
		for i := range at {
			if p, ok := was(i); ok {
				at[i], have[i] = Point{p.X * spread, p.Y * spread}, true
				known++
			}
		}
	}
	rounds, step := 200, 1.0
	if n > 5000 {
		rounds = 120
	}
	if known*2 > n {
		// Most were there before: the new ones start among those they are tied to, and all settle a little.
		rounds, step = rounds/4, 0.25
		for i := range at {
			if have[i] {
				continue
			}
			var x, y, w float32
			for _, e := range g[i] {
				if have[e.to] {
					x, y, w = x+at[e.to].X*e.weight, y+at[e.to].Y*e.weight, w+e.weight
				}
			}
			if w > 0 {
				at[i] = Point{x / w, y / w}
			}
			at[i].X += float32(rnd.NormFloat64()) * 0.2
			at[i].Y += float32(rnd.NormFloat64()) * 0.2
		}
	} else {
		flatten(rows, at, rnd)
	}
	type pull struct {
		a, b int
		w    float32
	}
	var pulls []pull
	for i := range g {
		for _, e := range g[i] {
			if i < e.to {
				pulls = append(pulls, pull{i, e.to, e.weight})
			}
		}
	}
	for round := range rounds {
		rate := step * (1 - float64(round)/float64(rounds))
		for _, p := range pulls {
			if rnd.Float32() > p.w {
				continue // a weak tie pulls in fewer rounds
			}
			a, b := &at[p.a], &at[p.b]
			dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
			if d := dx*dx + dy*dy; d > 0 {
				f := -2 * curveA * curveB * math.Pow(d, curveB-1) / (1 + curveA*math.Pow(d, curveB))
				x, y := float32(rate*clip(f*dx)), float32(rate*clip(f*dy))
				a.X, a.Y, b.X, b.Y = a.X+x, a.Y+y, b.X-x, b.Y-y
			}
			for range push {
				c := &at[rnd.IntN(n)]
				if c == a {
					continue
				}
				dx, dy := float64(a.X-c.X), float64(a.Y-c.Y)
				d := dx*dx + dy*dy
				f := 2 * curveB / ((0.001 + d) * (1 + curveA*math.Pow(d, curveB)))
				a.X += float32(rate * clip(f*dx))
				a.Y += float32(rate * clip(f*dy))
			}
		}
	}
	m.fit(known*2 > n)
}

func clip(f float64) float64 { return max(-4, min(4, f)) }

// flatten starts each star where the two directions the vectors differ most in put it (principal components, by power
// iteration): the large lines of the map are right before the first pull.
func flatten(rows [][]float32, at []Point, rnd *rand.Rand) {
	long := len(rows[0])
	var axes [2][]float32
	for a := range axes {
		v := make([]float32, long)
		for j := range v {
			v[j] = float32(rnd.NormFloat64())
		}
		for range 12 {
			next := make([]float32, long)
			for _, r := range rows {
				s := dot(r, v)
				for j, x := range r {
					next[j] += s * x
				}
			}
			if a == 1 {
				s := dot(next, axes[0])
				for j := range next {
					next[j] -= s * axes[0][j]
				}
			}
			unit(next)
			v = next
		}
		axes[a] = v
	}
	for i, r := range rows {
		at[i] = Point{dot(r, axes[0])*spread + float32(rnd.NormFloat64())*0.01, dot(r, axes[1])*spread + float32(rnd.NormFloat64())*0.01}
	}
}

// fit brings the map within about 1 of its middle: nineteen stars in twenty are, and one far from all the others is
// brought to the edge. A map that goes on from the one before keeps its middle and its size, so that nothing jumps.
func (m *Map) fit(goesOn bool) {
	var mid Point
	size := float32(spread)
	if !goesOn {
		xs, ys := make([]float32, len(m.Points)), make([]float32, len(m.Points))
		for i, p := range m.Points {
			xs[i], ys[i] = p.X, p.Y
		}
		slices.Sort(xs)
		slices.Sort(ys)
		mid = Point{xs[len(xs)/2], ys[len(ys)/2]}
		far := make([]float32, len(m.Points))
		for i, p := range m.Points {
			far[i] = float32(math.Hypot(float64(p.X-mid.X), float64(p.Y-mid.Y)))
		}
		slices.Sort(far)
		size = max(far[len(far)*19/20], 0.001)
	}
	for i := range m.Points {
		p := &m.Points[i]
		p.X, p.Y = (p.X-mid.X)/size, (p.Y-mid.Y)/size
		if d := float32(math.Hypot(float64(p.X), float64(p.Y))); d > 1.25 {
			p.X, p.Y = p.X*1.25/d, p.Y*1.25/d
		}
	}
}
