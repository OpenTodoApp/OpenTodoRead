package vindex

import (
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// corpus makes articles like real ones: on a few thousand subjects, each with passages close to its whole.
type corpus struct {
	r        *rand.Rand
	dims     int
	subjects [][]float32
}

func newCorpus(dims, subjects int) *corpus {
	c := &corpus{r: rand.New(rand.NewPCG(7, 11)), dims: dims}
	for range subjects {
		c.subjects = append(c.subjects, c.unit(nil, 0))
	}
	return c
}

// unit is around plus noise of that much, as a unit vector; random when around is nil.
func (c *corpus) unit(around []float32, noise float64) []float32 {
	v := make([]float32, c.dims)
	var sum float64
	for i := range v {
		x := c.r.NormFloat64()
		if around != nil {
			x = float64(around[i]) + noise*x/math.Sqrt(float64(c.dims))
		}
		v[i] = float32(x)
		sum += x * x
	}
	n := float32(math.Sqrt(sum))
	for i := range v {
		v[i] /= n
	}
	return v
}

func (c *corpus) article(passages int) embed.Packed {
	whole := c.unit(c.subjects[c.r.IntN(len(c.subjects))], 0.9)
	vecs := [][]float32{whole}
	for range passages {
		vecs = append(vecs, c.unit(whole, 0.8))
	}
	return embed.Pack(vecs)
}

func (c *corpus) question(m *Memory) []float32 {
	for {
		id := int64(c.r.IntN(1 << 30))
		_ = id
		v, ok := m.Get(int64(1 + c.r.IntN(m.Len())))
		if ok {
			return c.unit(v.Vec(c.r.IntN(v.Len())), 0.9)
		}
	}
}

func exact(m *Memory, q []float32, k int, o Options) []Hit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.st.scan(q, k, o)
}

func recall(got, want []Hit) float64 {
	if len(want) == 0 {
		return 1
	}
	ids := map[int64]bool{}
	for _, h := range got {
		ids[h.ID] = true
	}
	n := 0
	for _, h := range want {
		if ids[h.ID] {
			n++
		}
	}
	return float64(n) / float64(len(want))
}

func TestScanFindsTheBestPassage(t *testing.T) {
	m := NewMemory(1)
	a := embed.Pack([][]float32{{1, 0, 0}, {0, 1, 0}})
	b := embed.Pack([][]float32{{0, 0, 1}})
	m.Put(1, a)
	m.Put(2, b)
	got := m.Search([]float32{0, 1, 0}, 5, Options{})
	if len(got) != 2 || got[0].ID != 1 || got[0].At != 1 {
		t.Fatalf("by passage: %+v", got)
	}
	if got := m.Search([]float32{0, 1, 0}, 5, Options{Whole: true}); got[0].ID == 1 && got[0].Score > 0.1 {
		t.Fatalf("whole only compares the first vector: %+v", got)
	}
	if got := m.Search([]float32{0, 1, 0}, 5, Options{Keep: func(id int64) bool { return id == 2 }}); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("keep: %+v", got)
	}
	m.Remove(1)
	if got := m.Search([]float32{0, 1, 0}, 5, Options{}); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("removed: %+v", got)
	}
	m.Put(2, a)
	if v, _ := m.Get(2); v.Len() != 2 || m.Len() != 1 {
		t.Fatalf("replaced: %d vectors, %d ids", v.Len(), m.Len())
	}
}

func TestTiesGoToTheLargerID(t *testing.T) {
	m := NewMemory(1)
	for id := range int64(5) {
		m.Put(id+1, embed.Pack([][]float32{{1, 0}}))
	}
	got := m.Search([]float32{1, 0}, 3, Options{})
	if ids := []int64{got[0].ID, got[1].ID, got[2].ID}; !slices.Equal(ids, []int64{5, 4, 3}) {
		t.Fatalf("ties: %v", ids)
	}
}

// TestGraphFindsWhatTheScanFinds builds a graph over 4,000 articles of 8 vectors of 256 dimensions, as the built-in
// model makes them, and compares its answers with the exact scan's.
func TestGraphFindsWhatTheScanFinds(t *testing.T) {
	defer func(from int) { GraphFrom = from }(GraphFrom)
	GraphFrom = 1000
	c := newCorpus(256, 200)
	m := NewMemory(1)
	for id := range int64(4000) {
		m.Put(id+1, c.article(7))
	}
	if !m.Tidy() {
		t.Fatal("no rebuild")
	}
	for id := int64(4001); id <= 4200; id++ { // while it builds
		m.Put(id, c.article(7))
	}
	m.Remove(3)
	m.Wait()
	if !m.Stats().Graph {
		t.Fatal("no graph")
	}
	if m.Len() != 4199 {
		t.Fatalf("len %d", m.Len())
	}
	for id := int64(4201); id <= 4300; id++ { // after
		m.Put(id, c.article(7))
	}
	for _, whole := range []bool{false, true} {
		var sum float64
		const n = 200
		for range n {
			q := c.question(m)
			o := Options{Whole: whole}
			got := m.Search(q, 10, o)
			for _, h := range got {
				if h.ID == 3 {
					t.Fatal("found a removed id")
				}
			}
			sum += recall(got, exact(m, q, 10, o))
		}
		if r := sum / n; r < 0.95 {
			t.Errorf("whole=%v: recall@10 %.3f, want at least 0.95", whole, r)
		}
	}
}

func TestTidyCompactsWhatIsDead(t *testing.T) {
	c := newCorpus(16, 50)
	m := NewMemory(1)
	for id := range int64(30000) {
		m.Put(id+1, c.article(1))
	}
	for id := range int64(25000) {
		m.Remove(id + 1)
	}
	if !m.Tidy() {
		t.Fatal("no compaction")
	}
	m.Wait()
	if st := m.Stats(); st.Vectors != 10000 || st.Dead > chunkSize {
		t.Fatalf("after: %+v", st)
	}
	if v, ok := m.Get(30000); !ok || v.Len() != 2 {
		t.Fatal("lost a live id")
	}
}

// TestScale measures the index as a server would hold it: OTR_SCALE=10000,50000,200000 articles of 8 vectors of 256
// dimensions. It prints the time of a question, of loading and of building the graph, the memory, and recall against
// the exact scan.
func TestScale(t *testing.T) {
	sizes := os.Getenv("OTR_SCALE")
	if sizes == "" {
		t.Skip("OTR_SCALE not set")
	}
	fmt.Println("| articles | vectors | memory | graph built in | graph file | graph read in | exact scan | graph search | recall@10 | recall@10 whole |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|")
	for _, s := range splitInts(sizes) {
		runtime.GC()
		var m0, m1 runtime.MemStats
		runtime.ReadMemStats(&m0)
		c := newCorpus(256, max(200, s/50))
		articles := make([]embed.Packed, s)
		for i := range articles {
			articles[i] = c.article(7)
		}
		m := NewMemory(1)
		for i, a := range articles {
			m.Put(int64(i+1), a)
		}
		start := time.Now()
		m.Tidy()
		m.Wait()
		built := time.Since(start)
		var file bytes.Buffer
		if err := m.Save(&file); err != nil {
			t.Fatal(err)
		}
		again := NewMemory(1)
		for i, a := range articles {
			again.Put(int64(i+1), a)
		}
		start = time.Now()
		if err := again.Load(bytes.NewReader(file.Bytes())); err != nil {
			t.Fatal(err)
		}
		read := time.Since(start)
		size := file.Len()
		file = bytes.Buffer{}
		again = nil
		articles = nil
		c.subjects = nil
		runtime.GC()
		runtime.ReadMemStats(&m1)
		var scan, search time.Duration
		var r, rw float64
		const n = 100
		for range n {
			q := c.question(m)
			t0 := time.Now()
			want := exact(m, q, 10, Options{})
			t1 := time.Now()
			got := m.Search(q, 10, Options{})
			t2 := time.Now()
			scan, search = scan+t1.Sub(t0), search+t2.Sub(t1)
			r += recall(got, want)
			rw += recall(m.Search(q, 10, Options{Whole: true}), exact(m, q, 10, Options{Whole: true}))
		}
		if efs := os.Getenv("OTR_SCALE_EF"); efs != "" {
			qs := make([][]float32, n)
			for i := range qs {
				qs[i] = c.question(m)
			}
			for _, ef := range splitInts(efs) {
				defer func(e int) { EfParts = e }(EfParts)
				EfParts = ef
				var r float64
				var took time.Duration
				for _, q := range qs {
					t0 := time.Now()
					got := m.Search(q, 10, Options{})
					took += time.Since(t0)
					r += recall(got, exact(m, q, 10, Options{}))
				}
				fmt.Printf("ef %d: recall@10 %.3f, %v a question\n", ef, r/n, took/n)
			}
		}
		stats := m.Stats()
		vectors := stats.Vectors
		g := "no graph"
		if stats.Graph {
			g = built.Round(time.Second).String()
		}
		fmt.Printf("| %d | %d | %.0f MB | %s | %.0f MB | %v | %v | %v | %.3f | %.3f |\n", s, vectors, float64(m1.HeapAlloc-m0.HeapAlloc)/1e6, g,
			float64(size)/1e6, read.Round(10*time.Millisecond), (scan / n).Round(100*time.Microsecond), (search / n).Round(10*time.Microsecond), r/n, rw/n)
	}
}

func splitInts(s string) []int {
	var out []int
	for _, f := range slices.Collect(func(yield func(string) bool) {
		start := 0
		for i := 0; i <= len(s); i++ {
			if i == len(s) || s[i] == ',' {
				if !yield(s[start:i]) {
					return
				}
				start = i + 1
			}
		}
	}) {
		if n, err := strconv.Atoi(f); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func TestASavedGraphIsUsedAgain(t *testing.T) {
	defer func(from int) { GraphFrom = from }(GraphFrom)
	GraphFrom = 1000
	c := newCorpus(32, 100)
	articles := make([]embed.Packed, 3000)
	for i := range articles {
		articles[i] = c.article(3)
	}
	m := NewMemory(1)
	for i, a := range articles {
		m.Put(int64(i+1), a)
	}
	m.Tidy()
	m.Wait()
	var file bytes.Buffer
	if err := m.Save(&file); err != nil {
		t.Fatal(err)
	}
	saved := file.Bytes()

	// The next start: the same vectors from the store, less a few removed, and a few new.
	again := NewMemory(1)
	for i, a := range articles {
		if i%100 != 0 {
			again.Put(int64(i+1), a)
		}
	}
	for id := int64(5000); id < 5040; id++ {
		again.Put(id, c.article(3))
	}
	if err := again.Load(bytes.NewReader(saved)); err != nil {
		t.Fatal(err)
	}
	if !again.Stats().Graph {
		t.Fatal("no graph after loading")
	}
	var sum float64
	for range 100 {
		q := c.question(again)
		got := again.Search(q, 10, Options{})
		for _, h := range got {
			if (h.ID-1)%100 == 0 && h.ID < 5000 {
				t.Fatalf("found %d, which is not there any more", h.ID)
			}
		}
		sum += recall(got, exact(again, q, 10, Options{}))
	}
	if sum/100 < 0.9 {
		t.Fatalf("recall after loading %.3f", sum/100)
	}

	// Other vectors: the file is not used.
	other := NewMemory(1)
	for i := range 3000 {
		other.Put(int64(i+100000), articles[i])
	}
	if err := other.Load(bytes.NewReader(saved)); err != ErrStale {
		t.Fatalf("other vectors: %v", err)
	}
	if err := other.Load(bytes.NewReader([]byte("nonsense"))); err != ErrStale {
		t.Fatalf("nonsense: %v", err)
	}
}

func TestASmallIndexIsSmall(t *testing.T) {
	m := NewMemory(1)
	c := newCorpus(256, 10)
	for id := range int64(50) {
		m.Put(id+1, c.article(7))
	}
	if b := m.Stats().Bytes; b > 1<<20 {
		t.Fatalf("50 articles take %d bytes", b)
	}
}
