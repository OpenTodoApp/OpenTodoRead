package galaxy

import (
	"cmp"
	"math"
	"slices"
)

// The map of the sources: each is a world made of its articles, near those that write about the same things. It is drawn
// from the map of the articles, and only from it: the same articles give the same worlds.

// Article is a star of the map, as the worlds need it: Source is the world it is part of, or None; Theme and Part are
// those of the map; Near are the articles closest to it, by their place among those given.
type Article struct {
	Source, Theme, Part int
	Near                []int
	At                  Point
}

// World is a source: where it is, how large, and the ones it is like, the most first.
type World struct {
	At   Point
	Size float32 // from its middle to its edge
	Like []Likeness
}

// Likeness is how much a source writes about what another does, from 0 to 1.
type Likeness struct {
	To    int
	Close float32
}

// Pair is two sources known to be alike by something other than where their articles are.
type Pair struct {
	A, B  int
	Close float32
}

const (
	// Alike is how like two sources are, at least, to be kept near each other and called so.
	Alike = 0.3
	// likeMost is how many a source is said to be like.
	likeMost = 6
	// filled is how much of the map the worlds take, and smallest what a source with few articles counts for.
	filled, smallest = 0.3, 4
)

// Worlds places n sources by their articles. A theme the map has both large and small counts twice: two sources that
// share the small one are more alike. Those in known are at least as alike as it says.
func Worlds(n, themes int, articles []Article, known []Pair) []World {
	if n == 0 {
		return nil
	}
	out := make([]World, n)
	count := make([]float64, n)
	about := make([][]float64, n)
	everywhere := make([]float64, themes)
	xs, ys := make([][]float32, n), make([][]float32, n)
	for i := range about {
		about[i] = make([]float64, themes)
	}
	for _, a := range articles {
		if a.Source == None {
			continue
		}
		count[a.Source]++
		xs[a.Source], ys[a.Source] = append(xs[a.Source], a.At.X), append(ys[a.Source], a.At.Y)
		for _, t := range []int{a.Theme, a.Part} {
			if t != None {
				about[a.Source][t]++
				everywhere[t]++
			}
		}
	}
	var all float64
	for _, c := range count {
		all += c
	}
	// What a source writes about, each theme weighing more the fewer articles are in it.
	for i := range about {
		var long float64
		for t := range about[i] {
			if about[i][t] > 0 {
				about[i][t] *= math.Log(1+all/everywhere[t]) / count[i]
				long += about[i][t] * about[i][t]
			}
		}
		if long = math.Sqrt(long); long > 0 {
			for t := range about[i] {
				about[i][t] /= long
			}
		}
	}
	// How many articles of one are among the closest to those of another, either way.
	ties, tied := make([]float64, n*n), make([]float64, n)
	for _, a := range articles {
		for _, j := range a.Near {
			if b := articles[j].Source; a.Source != None && b != None {
				ties[a.Source*n+b]++
				ties[b*n+a.Source]++
				tied[a.Source]++
				tied[b]++
			}
		}
	}
	var allTied float64
	for _, t := range tied {
		allTied += t
	}
	like := make([]float64, n*n)
	for _, p := range known {
		if c := float64(p.Close); c > like[p.A*n+p.B] {
			like[p.A*n+p.B], like[p.B*n+p.A] = c, c
		}
	}
	for i := range n {
		for j := range i {
			var same float64
			for t, x := range about[i] {
				same += x * about[j][t]
			}
			// A theme two sources happen to share says little when few of their articles are close: fewer than chance would
			// have it, or hardly any. Tried on maps of 10 and 120 real sources.
			if t := ties[i*n+j]; t > 0 {
				same *= 0.4 + 0.6*min(1, t/min(tied[i], tied[j])/0.04)*min(1, t*allTied/(tied[i]*tied[j])/2)
			} else {
				same *= 0.4
			}
			same = max(same, like[i*n+j])
			like[i*n+j], like[j*n+i] = same, same
			if same >= Alike {
				out[i].Like = append(out[i].Like, Likeness{j, float32(same)})
				out[j].Like = append(out[j].Like, Likeness{i, float32(same)})
			}
		}
	}
	for i := range out {
		slices.SortFunc(out[i].Like, func(a, b Likeness) int {
			return cmp.Or(cmp.Compare(b.Close, a.Close), cmp.Compare(a.To, b.To))
		})
		out[i].Like = out[i].Like[:min(likeMost, len(out[i].Like))]
	}
	sizes(out, count)
	middle := func(v []float32) float64 {
		if len(v) == 0 {
			return 0
		}
		slices.Sort(v)
		return float64(v[len(v)/2])
	}
	at := make([]spot, n)
	for i := range at {
		// A little apart, in a spiral: two sources in one place could not be told which way to go.
		turn := float64(i) * 2.399963
		at[i] = spot{middle(xs[i]) + 0.02*math.Cos(turn), middle(ys[i]) + 0.02*math.Sin(turn)}
	}
	settle(out, like, at)
	return out
}

type spot struct{ x, y float64 }

// sizes gives each world a room that grows with its articles, all of them together a part of the map.
func sizes(out []World, count []float64) {
	r := make([]float64, len(out))
	for i, c := range count {
		r[i] = math.Sqrt(max(smallest, c))
	}
	usual := slices.Clone(r)
	slices.Sort(usual)
	var sum float64
	for i := range r {
		r[i] = min(r[i], 3*usual[len(usual)/2]) // one that writes all day does not fill the sky
		sum += r[i] * r[i]
	}
	for i := range r {
		out[i].Size = float32(min(0.2, r[i]*math.Sqrt(filled/sum)))
	}
}

// settle moves the worlds from where their articles are on the map to where they are as far from each other as they are
// unlike (stress majorization), then apart until none covers another.
func settle(out []World, like []float64, at []spot) {
	n := len(out)
	gap := 0.012 + 0.1/math.Sqrt(float64(n))
	room := func(i, j int) float64 { return float64(out[i].Size+out[j].Size) + gap }
	next := make([]spot, n)
	rounds := min(250, 250*400*400/(n*n)+10)
	for range rounds {
		for i := range at {
			var x, y, w float64
			for j := range at {
				if i == j {
					continue
				}
				far, pull := 1.5, 0.02 // unlike: somewhere else, no matter where
				if l := like[i*n+j]; l >= Alike {
					far, pull = room(i, j)+(1-l)*0.5, 4*l*l
				}
				dx, dy := at[i].x-at[j].x, at[i].y-at[j].y
				d := math.Hypot(dx, dy) + 1e-6
				x += pull * (at[j].x + dx*far/d)
				y += pull * (at[j].y + dy*far/d)
				w += pull
			}
			if next[i] = at[i]; w > 0 {
				next[i] = spot{x / w, y / w}
			}
		}
		at, next = next, at
	}
	for range rounds {
		moved := false
		copy(next, at)
		for i := range at {
			for j := range i {
				dx, dy := at[i].x-at[j].x, at[i].y-at[j].y
				d := math.Hypot(dx, dy) + 1e-6
				if over := room(i, j) - d; over > 1e-3 {
					moved = true
					dx, dy = dx/d*over*0.3, dy/d*over*0.3
					next[i].x, next[i].y = next[i].x+dx, next[i].y+dy
					next[j].x, next[j].y = next[j].x-dx, next[j].y-dy
				}
			}
		}
		at, next = next, at
		if !moved {
			break
		}
	}
	// All of them within 1 of the middle.
	var mid spot
	for _, p := range at {
		mid.x, mid.y = mid.x+p.x/float64(n), mid.y+p.y/float64(n)
	}
	wide := 0.0
	for i, p := range at {
		wide = max(wide, math.Hypot(p.x-mid.x, p.y-mid.y)+float64(out[i].Size))
	}
	by := min(1/max(wide, 1e-6), 1.6) // a few are not blown up to fill it
	for i, p := range at {
		out[i].At = Point{float32((p.x - mid.x) * by), float32((p.y - mid.y) * by)}
		out[i].Size *= float32(by)
	}
}
