package galaxy

import (
	"math"
	"testing"
	"time"
)

// twoSubjects are n sources, half on each of two themes, and one with no article.
func twoSubjects(n, each int) []Article {
	var all []Article
	for s := range n {
		for range each {
			i := len(all)
			a := Article{Source: s, Theme: s % 2, Part: None, At: Point{float32(s%2)*2 - 1, float32(s) / float32(n)}}
			if other := i - 2*each; other >= 0 {
				a.Near = []int{other}
			}
			all = append(all, a)
		}
	}
	return all
}

func TestWorldsAreNearTheirLike(t *testing.T) {
	const n = 10
	w := Worlds(n+1, 2, twoSubjects(n, 12), nil)
	dist := func(i, j int) float64 {
		return math.Hypot(float64(w[i].At.X-w[j].At.X), float64(w[i].At.Y-w[j].At.Y))
	}
	for i := range n {
		for _, l := range w[i].Like {
			if l.To%2 != i%2 {
				t.Fatalf("%d is said to be like %d", i, l.To)
			}
		}
		if len(w[i].Like) != n/2-1 {
			t.Fatalf("%d is like %d others", i, len(w[i].Like))
		}
		for j := range n {
			if i%2 == j%2 && dist(i, j) > dist(i, (i+1)%n)+0.6 {
				t.Errorf("%d is %.2f from its like %d", i, dist(i, j), j)
			}
		}
	}
	if len(w[n].Like) != 0 || w[n].Size <= 0 {
		t.Fatalf("a source without articles: %+v", w[n])
	}
	for i := range w {
		if math.Hypot(float64(w[i].At.X), float64(w[i].At.Y))+float64(w[i].Size) > 1.001 {
			t.Errorf("%d is off the map: %+v", i, w[i])
		}
		for j := range i {
			if dist(i, j) < float64(w[i].Size+w[j].Size) {
				t.Errorf("%d and %d cover each other", i, j)
			}
		}
	}
	again := Worlds(n+1, 2, twoSubjects(n, 12), nil)
	for i := range w {
		if w[i].At != again[i].At {
			t.Fatal("the same articles gave another map")
		}
	}
}

func TestWorldsOfOneAndOfMany(t *testing.T) {
	// Two that are known to be alike are, whatever their articles are about.
	if w := Worlds(2, 1, nil, []Pair{{A: 0, B: 1, Close: 0.8}}); len(w[0].Like) != 1 || w[1].Like[0] != (Likeness{0, 0.8}) {
		t.Errorf("known to be alike: %+v", w)
	}
	if w := Worlds(0, 0, nil, nil); w != nil {
		t.Fatal("no sources, yet worlds")
	}
	one := Worlds(1, 1, []Article{{Source: 0, Theme: 0, Part: None}, {Source: None, Theme: 0, Part: None, Near: []int{0}}}, nil)
	if one[0].At != (Point{}) || one[0].Size > 0.35 {
		t.Fatalf("one source alone: %+v", one[0])
	}
	start := time.Now()
	Worlds(1000, 2, twoSubjects(1000, 12), nil)
	if took := time.Since(start); took > 8*time.Second {
		t.Errorf("a thousand sources took %s", took)
	}
}
