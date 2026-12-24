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

func anew(int) (Point, bool) { return Point{}, false }

func TestTheMapKeepsWhatIsAlikeTogether(t *testing.T) {
	const k, n = 5, 60
	m := Make(clouds(k, n), make([]int, k*n), nil)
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
	if again := Make(clouds(k, n), make([]int, k*n), anew); !reflect.DeepEqual(again.Theme, m.Theme) {
		t.Fatal("another map from the same stars")
	}
	next := Make(clouds(k, n), make([]int, k*n), func(i int) (Point, bool) { return m.Points[i], i%10 != 0 })
	moved := 0.0
	for i := range m.Points {
		moved += far(m.Points[i], next.Points[i]) / float64(len(m.Points))
	}
	if moved*3 > out/outs {
		t.Fatalf("moved by %.3f, clouds are %.3f apart", moved, out/outs)
	}
}

func TestSmallMaps(t *testing.T) {
	for _, n := range []int{0, 1, 2, 7} {
		vecs := clouds(1, n)
		if m := Make(vecs, make([]int, n), nil); len(m.Points) != n || len(m.Links) != n {
			t.Fatalf("%d stars: %+v", n, m)
		}
	}
	same := make([][]float32, 40) // all alike, as the copies of one article
	for i := range same {
		same[i] = Fold([]float32{1, 2, 3})
	}
	for i, p := range Make(same, make([]int, 40), nil).Points {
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
	names := m.Names(titles, starts, 3)
	if a, b := strings.ToLower(strings.Join(names[0], " ")), strings.ToLower(strings.Join(names[1], " ")); !strings.Contains(a, "whales") || !strings.Contains(b, "football") || strings.Contains(a+b, "the ") {
		t.Fatalf("names %v", names)
	}
}

func TestTongue(t *testing.T) {
	en, it := Tongue("The house is on the hill and it was built for the king"), Tongue("La casa è sulla collina e fu costruita per il re che non la vide")
	if en == it || en != Tongue("This is one of the best books that we have read") {
		t.Fatalf("English %d, Italian %d", en, it)
	}
}
