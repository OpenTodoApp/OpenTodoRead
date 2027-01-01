package galaxy

import (
	"math"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// clouds makes n vectors around each of k centres, in turn: star i is of cloud i%k.
func clouds(k, n int) [][]float32 {
	rnd := rand.New(rand.NewPCG(7, 7)) // #nosec G404 -- a test
	centres := make([][]float32, k)
	for c := range centres {
		centres[c] = make([]float32, 64)
		for d := range centres[c] {
			centres[c][d] = float32(rnd.NormFloat64())
		}
	}
	var out [][]float32
	for i := range k * n {
		v := make([]float32, 64)
		for d := range v {
			v[d] = centres[i%k][d] + 0.5*float32(rnd.NormFloat64())
		}
		out = append(out, Fold(v))
	}
	return out
}

// meaning is a model that knows the sea from everything else.
func meaning(text string) []float32 {
	v := []float32{0.1, 0.1}
	for w := range strings.FieldsSeq(strings.ToLower(text)) {
		switch w {
		case "whales", "ocean", "orca", "calves", "song":
			v[0]++
		default:
			v[1] += 0.3
		}
	}
	return v
}

func anew(int) (Point, bool) { return Point{}, false }

func TestTheMapKeepsWhatIsAlikeTogether(t *testing.T) {
	const k, n = 5, 60
	m := Make(clouds(k, n), make([]int, k*n), nil, 0)
	theme := map[int]int{}
	for i, th := range m.Theme {
		if th == None {
			t.Fatalf("star %d is in no theme", i)
		}
		if c, ok := theme[th]; ok && c != i%k {
			t.Fatalf("theme %d holds clouds %d and %d", th, c, i%k)
		}
		theme[th] = i % k
		if near := m.Links[i][0]; near == i || near%k != i%k {
			t.Fatalf("star %d is linked to %d", i, near)
		}
	}
	far := func(a, b Point) float64 { return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) }
	var in, out, ins, outs float64
	for i := range m.Points {
		if p := m.Points[i]; math.IsNaN(float64(p.X)) || math.IsInf(float64(p.Y), 0) {
			t.Fatalf("star %d is at %v", i, p)
		}
		for j := range i {
			if i%k == j%k {
				in, ins = in+far(m.Points[i], m.Points[j]), ins+1
			} else {
				out, outs = out+far(m.Points[i], m.Points[j]), outs+1
			}
		}
	}
	if in/ins*2 > out/outs {
		t.Fatalf("stars of a cloud are %.3f apart, others %.3f", in/ins, out/outs)
	}

	// The same stars give the same map; from the last one, they barely move.
	if again := Make(clouds(k, n), make([]int, k*n), anew, 0); !reflect.DeepEqual(again.Theme, m.Theme) {
		t.Fatal("another map from the same stars")
	}
	next := Make(clouds(k, n), make([]int, k*n), func(i int) (Point, bool) { return m.Points[i], i%10 != 0 }, m.Size)
	moved := 0.0
	for i := range m.Points {
		moved += far(m.Points[i], next.Points[i]) / float64(len(m.Points))
	}
	if moved*3 > out/outs {
		t.Fatalf("moved by %.3f, clouds are %.3f apart", moved, out/outs)
	}
}

// A map drawn again many times from itself keeps its themes as open as they were.
func TestAMapDrawnAgainDoesNotShrink(t *testing.T) {
	const k, n = 12, 150
	open := func(m *Map) float64 {
		sum, pairs := 0.0, 0.0
		for i := 0; i < k*n; i += k {
			for j := k; j < k*n; j += 5 * k {
				sum += math.Hypot(float64(m.Points[i].X-m.Points[j].X), float64(m.Points[i].Y-m.Points[j].Y))
				pairs++
			}
		}
		return sum / pairs
	}
	m := Make(clouds(k, n), make([]int, k*n), nil, 0)
	first := open(m)
	for range 6 {
		last := m
		m = Make(clouds(k, n), make([]int, k*n), func(i int) (Point, bool) { return last.Points[i], true }, last.Size)
		if now := open(m); now < first*0.7 || now > first*1.5 {
			t.Fatalf("a theme is %.3f wide, and was %.3f", now, first)
		}
	}
}

func TestSmallMaps(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7} {
		vecs := clouds(1, n)
		if m := Make(vecs, make([]int, n), nil, 0); len(m.Points) != n || len(m.Links) != n {
			t.Fatalf("%d stars: %+v", n, m)
		}
	}
	same := make([][]float32, 40) // all alike, as the copies of one article
	for i := range same {
		same[i] = Fold([]float32{1, 2, 3})
	}
	for i, p := range Make(same, make([]int, 40), nil, 0).Points {
		if math.IsNaN(float64(p.X)) || math.IsNaN(float64(p.Y)) {
			t.Fatalf("star %d is nowhere", i)
		}
	}
}

func TestFold(t *testing.T) {
	long := make([]float32, 1024)
	for i := range long {
		long[i] = float32(i%7) - 3
	}
	v := Fold(long)
	if len(v) != dims || math.Abs(float64(dot(v, v))-1) > 1e-4 {
		t.Fatalf("%d numbers of length %f", len(v), dot(v, v))
	}
}

func TestNamesAreWhatATitleHasAndOthersDoNot(t *testing.T) {
	m := &Map{Themes: []Theme{{Parent: None, Stars: 8}, {Parent: None, Stars: 8}}}
	var titles, starts []string
	for i := range 16 {
		m.Theme, m.Part = append(m.Theme, i%2), append(m.Part, None)
		titles = append(titles, []string{"The whales of the ocean today", "The football league today"}[i%2])
		starts = append(starts, "")
	}
	names := m.Names(titles, starts, 3, meaning)
	if a, b := strings.ToLower(strings.Join(names[0], " ")), strings.ToLower(strings.Join(names[1], " ")); !strings.Contains(a, "whales") || !strings.Contains(b, "football") || strings.Contains(a+b, "the ") {
		t.Fatalf("names %v", names)
	}
}

// A word that a few of a theme's articles repeat does not name it, when others say what it is about.
func TestNamesAreCloseToWhatAThemeIsAbout(t *testing.T) {
	m := &Map{Themes: []Theme{{Parent: None, Stars: 9}, {Parent: None, Stars: 9}}}
	var titles []string
	for i := range 18 {
		m.Theme, m.Part = append(m.Theme, i%2), append(m.Part, None)
		titles = append(titles, []string{"Harvey Oldroyd calves", "football league", "calves song", "football striker", "Harvey Oldroyd song", "football draw"}[i%6])
	}
	name := func(near func(string) []float32) string { return m.Names(titles, make([]string, 18), 1, near)[0][0] }
	if got := name(func(string) []float32 { return []float32{1, 0} }); got != "Harvey Oldroyd" {
		t.Fatalf("without a meaning it is named %q", got)
	}
	if got := name(meaning); got != "calves" && got != "song" && got != "calves song" {
		t.Fatalf("named %q", got)
	}
}

func TestTongue(t *testing.T) {
	en, it := Tongue("The house is on the hill and it was built for the king"), Tongue("La casa è sulla collina e fu costruita per il re che non la vide")
	if en == it || en != Tongue("This is one of the best books that we have read") {
		t.Fatalf("English %d, Italian %d", en, it)
	}
}
