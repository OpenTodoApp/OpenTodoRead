// Package galaxy draws a map of articles: each is a star, stars that say much the same are near each other, and the
// groups they make are themes. It needs only the articles' vectors and is pure Go: a graph of each star's closest
// ones, communities in that graph (Louvain), and a layout that pulls the ends of its edges together and pushes the
// rest apart (the one of UMAP). The same stars give the same map, and a map made from the one before moves little.
package galaxy

import (
	"math"
	"math/rand/v2"
)

const (
	// near is how many closest stars a star is tied to; Links how many of them a map remembers.
	near  = 12
	Links = 5
	// dims is the most numbers of a vector that are compared: longer ones are folded into it.
	dims = 256
	// fewest is how many stars make a theme.
	fewest = 8
	// wide and fine are how small the themes, and those inside them, are.
	wide, fine = 2.5, 0.7
	// split is how many stars a theme must have to be split in smaller ones.
	split = 60
	// None is the theme of a star that is in none, and the link of a star that has fewer than Links.
	None = -1
)

// Point is where a star is.
type Point struct{ X, Y float32 }

// Theme is a group of stars: Parent is the larger theme it is part of, or None.
type Theme struct {
	Parent int
	Stars  int
}

// Map is where every star is and what it belongs to, in the order the vectors were given.
type Map struct {
	Points []Point
	// Theme and Part are the theme of each star and, in a theme that is split, the smaller one; indexes in Themes.
	Theme, Part []int
	Themes      []Theme
	Links       [][Links]int
	// Size is how much the layout was shrunk to give Points: the map after this one goes on from it.
	Size float32
}

// Make draws the map of vecs, which are all of one length, as Fold gives them, and are changed. tongues is the language of each star, by any number: what
// the texts of a language have in common is left out, so that a star is near those on its subject and not only those in
// its language. was gives where a star was in the map before, which was of that size; nil makes the map anew.
func Make(vecs [][]float32, tongues []int, was func(i int) (Point, bool), size float32) *Map {
	n := len(vecs)
	m := &Map{Points: make([]Point, n), Theme: make([]int, n), Part: make([]int, n), Links: make([][Links]int, n)}
	for i := range n {
		m.Theme[i], m.Part[i] = None, None
		for j := range m.Links[i] {
			m.Links[i][j] = None
		}
	}
	if n == 0 {
		return m
	}
	rnd := rand.New(rand.NewPCG(1, uint64(dims))) // #nosec G404 -- a drawing, the same each time; nothing is secret
	centre(vecs, tongues)
	close := closest(vecs, rnd)
	for i, list := range close {
		for j := range min(Links, len(list)) {
			m.Links[i][j] = list[j].to
		}
	}
	g := tie(close)
	m.themes(g)
	m.place(vecs, g, was, size, rnd)
	return m
}

// Fold is v at most dims long and of length 1. The numbers of a longer one are each added to one of the places or
// taken from it, so that two vectors stay about as close as they were.
func Fold(v []float32) []float32 {
	r := make([]float32, min(len(v), dims))
	for j, x := range v {
		if len(v) > dims && uint32(j)*2654435761&(1<<31) != 0 { // #nosec G115 -- the place of a number in a vector
			x = -x
		}
		r[j%len(r)] += x
	}
	unit(r)
	return r
}

// centre takes from rows what those of a language have in common, and leaves each of length 1.
func centre(rows [][]float32, tongues []int) {
	long := len(rows[0])
	count := map[int]int{}
	for _, t := range tongues {
		count[t]++
	}
	means := map[int][]float32{}
	of := func(i int) int { // a language of few articles goes with the others: their mean would be their subject
		if count[tongues[i]] < 40 {
			return -1
		}
		return tongues[i]
	}
	number := map[int]float32{}
	for i, r := range rows {
		t := of(i)
		if means[t] == nil {
			means[t] = make([]float32, long)
		}
		number[t]++
		for j, x := range r {
			means[t][j] += x
		}
	}
	for i, r := range rows {
		t := of(i)
		if number[t] <= 2*fewest {
			continue
		}
		for j := range r {
			r[j] -= means[t][j] / number[t]
		}
		unit(r)
	}
}

func unit(v []float32) {
	if l := float32(math.Sqrt(float64(dot(v, v)))); l > 0 {
		for i := range v {
			v[i] /= l
		}
	}
}

func dot(a, b []float32) float32 {
	b = b[:len(a)]
	var s0, s1, s2, s3 float32
	i := 0
	for ; i+4 <= len(a); i += 4 {
		s0 += a[i] * b[i]
		s1 += a[i+1] * b[i+1]
		s2 += a[i+2] * b[i+2]
		s3 += a[i+3] * b[i+3]
	}
	for ; i < len(a); i++ {
		s0 += a[i] * b[i]
	}
	return s0 + s1 + s2 + s3
}
