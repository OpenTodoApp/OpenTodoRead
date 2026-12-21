package vindex

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// store is where the tests keep the exact vectors, as the server's store does.
type store struct {
	mu   sync.Mutex
	vecs map[int64]embed.Packed
}

func newStore() *store { return &store{vecs: map[int64]embed.Packed{}} }

func (s *store) load(ids []int64) map[int64]embed.Packed {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[int64]embed.Packed{}
	for _, id := range ids {
		if v, ok := s.vecs[id]; ok {
			out[id] = v
		}
	}
	return out
}

func (s *store) put(m *Memory, id int64, v embed.Packed) {
	s.mu.Lock()
	s.vecs[id] = v
	s.mu.Unlock()
	m.Put(id, v)
}

func (s *store) remove(m *Memory, id int64) {
	s.mu.Lock()
	delete(s.vecs, id)
	s.mu.Unlock()
	m.Remove(id)
}

// exact is the true best k, comparing q with every vector.
func (s *store) exact(q []float32, k int, whole bool) []Hit {
	s.mu.Lock()
	defer s.mu.Unlock()
	top := topK{k: k}
	for id, v := range s.vecs {
		if whole {
			top.offer(Hit{ID: id, Score: v.DotAt(0, q)})
		} else if sc, at := v.Best(q); at >= 0 {
			top.offer(Hit{ID: id, Score: sc, At: at})
		}
	}
	return top.sorted()
}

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

func (c *corpus) question(s *store) []float32 {
	s.mu.Lock()
	defer s.mu.Unlock()
	for range 1000 {
		if v, ok := s.vecs[int64(1+c.r.IntN(len(s.vecs)*6))]; ok {
			return c.unit(v.Vec(c.r.IntN(v.Len())), 0.9)
		}
	}
	for _, v := range s.vecs {
		return c.unit(v.Vec(0), 0.9)
	}
	return nil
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

func TestFindsTheBestPassage(t *testing.T) {
	s := newStore()
	m := NewMemory(1, s.load)
	a := embed.Pack([][]float32{{1, 0, 0}, {0, 1, 0}})
	b := embed.Pack([][]float32{{0, 0, 1}})
	s.put(m, 1, a)
	s.put(m, 2, b)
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
	if h, ok := m.Compare(1, []float32{0, 1, 0}, Options{}); !ok || h.At != 1 {
		t.Fatalf("compare: %+v", h)
	}
	s.remove(m, 1)
	if got := m.Search([]float32{0, 1, 0}, 5, Options{}); len(got) != 1 || got[0].ID != 2 {
		t.Fatalf("removed: %+v", got)
	}
	s.put(m, 2, a)
	if v, _ := m.Get(2); v.Len() != 2 || m.Len() != 1 {
		t.Fatalf("replaced: %d vectors, %d ids", v.Len(), m.Len())
	}
}

func TestTiesGoToTheLargerID(t *testing.T) {
	s := newStore()
	m := NewMemory(1, s.load)
	for id := range int64(5) {
		s.put(m, id+1, embed.Pack([][]float32{{1, 0}}))
	}
	got := m.Search([]float32{1, 0}, 3, Options{})
	if ids := []int64{got[0].ID, got[1].ID, got[2].ID}; !slices.Equal(ids, []int64{5, 4, 3}) {
		t.Fatalf("ties: %v", ids)
	}
}

// TestFindsWhatTheExactSearchFinds compares the index with the exact search over 6,000 articles of 8 vectors of 256
// dimensions, as the built-in model makes them, before and after the graph, and while it is built.
func TestFindsWhatTheExactSearchFinds(t *testing.T) {
	defer func(from int) { GraphFrom = from }(GraphFrom)
	GraphFrom = 2000
	c := newCorpus(256, 300)
	s := newStore()
	m := NewMemory(1, s.load)
	for id := range int64(6000) {
		s.put(m, id+1, c.article(7))
	}
	check := func(when string) {
		t.Helper()
		for _, whole := range []bool{false, true} {
			var sum float64
			const n = 200
			for range n {
				q := c.question(s)
				got := m.Search(q, 10, Options{Whole: whole})
				for _, h := range got {
					if h.ID == 3 {
						t.Fatal("found a removed id")
					}
				}
				sum += recall(got, s.exact(q, 10, whole))
			}
			if r := sum / n; r < 0.95 {
				t.Errorf("%s, whole=%v: recall@10 %.3f, want at least 0.95", when, whole, r)
			}
		}
	}
	check("exact whole texts")
	if !m.Tidy() {
		t.Fatal("no rebuild")
	}
	for id := int64(6001); id <= 6200; id++ { // while it builds
		s.put(m, id, c.article(7))
	}
	s.remove(m, 3)
	m.Wait()
	if !m.Stats().Graph {
		t.Fatal("no graph")
	}
	if m.Len() != 6199 {
		t.Fatalf("len %d", m.Len())
	}
	for id := int64(6201); id <= 6300; id++ { // after
		s.put(m, id, c.article(7))
	}
	check("graph")
}

func TestTidyCompactsWhatIsDead(t *testing.T) {
	c := newCorpus(16, 50)
	s := newStore()
	m := NewMemory(1, s.load)
	for id := range int64(30000) {
		s.put(m, id+1, c.article(1))
	}
	for id := range int64(25000) {
		s.remove(m, id+1)
	}
	if !m.Tidy() {
		t.Fatal("no compaction")
	}
	m.Wait()
	if st := m.Stats(); st.Vectors != 10000 || st.Dead != 0 || st.IDs != 5000 {
		t.Fatalf("after: %+v", st)
	}
	q := c.question(s)
	if got, want := m.Search(q, 5, Options{}), s.exact(q, 5, false); recall(got, want) < 0.8 {
		t.Fatalf("after compacting: %v, want %v", got, want)
	}
}

func TestASavedGraphIsUsedAgain(t *testing.T) {
	defer func(from int) { GraphFrom = from }(GraphFrom)
	GraphFrom = 1000
	c := newCorpus(32, 100)
	articles := make([]embed.Packed, 3000)
	for i := range articles {
		articles[i] = c.article(3)
	}
	s := newStore()
	m := NewMemory(1, s.load)
	for i, a := range articles {
		s.put(m, int64(i+1), a)
	}
	m.Tidy()
	m.Wait()
	var file bytes.Buffer
	if err := m.Save(&file); err != nil {
		t.Fatal(err)
	}
	saved := file.Bytes()

	// The next start: the same vectors from the store, less a few removed, and a few new.
	s2 := newStore()
	again := NewMemory(1, s2.load)
	for i, a := range articles {
		if i%100 != 0 {
			s2.put(again, int64(i+1), a)
		}
	}
	for id := int64(5000); id < 5040; id++ {
		s2.put(again, id, c.article(3))
	}
	if err := again.Load(bytes.NewReader(saved)); err != nil {
		t.Fatal(err)
	}
	if !again.Stats().Graph {
		t.Fatal("no graph after loading")
	}
	var sum float64
	for range 100 {
		q := c.question(s2)
		got := again.Search(q, 10, Options{Whole: true})
		for _, h := range got {
			if (h.ID-1)%100 == 0 && h.ID < 5000 {
				t.Fatalf("found %d, which is not there any more", h.ID)
			}
		}
		sum += recall(got, s2.exact(q, 10, true))
	}
	if sum/100 < 0.9 {
		t.Fatalf("recall after loading %.3f", sum/100)
	}

	// Other vectors: the file is not used.
	s3 := newStore()
	other := NewMemory(1, s3.load)
	for i := range 3000 {
		s3.put(other, int64(i+100000), articles[i])
	}
	if err := other.Load(bytes.NewReader(saved)); err != ErrStale {
		t.Fatalf("other vectors: %v", err)
	}
	if err := other.Load(bytes.NewReader([]byte("nonsense"))); err != ErrStale {
		t.Fatalf("nonsense: %v", err)
	}
}

func TestASmallIndexIsSmall(t *testing.T) {
	s := newStore()
	m := NewMemory(1, s.load)
	c := newCorpus(256, 10)
	for id := range int64(50) {
		s.put(m, id+1, c.article(7))
	}
	if b := m.Stats().Bytes; b > 512<<10 {
		t.Fatalf("50 articles take %d bytes", b)
	}
}

// TestScale measures the index as a server would hold it: OTR_SCALE=10000,50000,200000 articles of 8 vectors of 256
// dimensions (synthetic). It prints the index's memory, the time to build and to read back its graph, the time of a
// question, and recall against the exact search. GOMAXPROCS=1 measures a server with one core.
func TestScale(t *testing.T) {
	sizes := os.Getenv("OTR_SCALE")
	if sizes == "" {
		t.Skip("OTR_SCALE not set")
	}
	fmt.Printf("%d cores\n\n", runtime.GOMAXPROCS(0))
	fmt.Println("| articles | vectors | index memory | graph built in | graph file | graph read in | search | recall@10 | search, whole texts | recall@10 whole |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|")
	for _, n := range splitInts(sizes) {
		c := newCorpus(256, max(200, n/50))
		s := newStore()
		m := NewMemory(1, s.load)
		for i := range n {
			s.put(m, int64(i+1), c.article(7))
		}
		start := time.Now()
		m.Tidy()
		m.Wait()
		built := time.Since(start)
		var file bytes.Buffer
		size, read := 0, time.Duration(0)
		if m.Stats().Graph {
			if err := m.Save(&file); err != nil {
				t.Fatal(err)
			}
			again := NewMemory(1, s.load)
			s.mu.Lock()
			for id, v := range s.vecs {
				again.Put(id, v)
			}
			s.mu.Unlock()
			start = time.Now()
			if err := again.Load(bytes.NewReader(file.Bytes())); err != nil {
				t.Fatal(err)
			}
			read, size = time.Since(start), file.Len()
		}
		var took, tookWhole time.Duration
		var r, rw float64
		const nq = 100
		for range nq {
			q := c.question(s)
			t0 := time.Now()
			got := m.Search(q, 10, Options{})
			t1 := time.Now()
			gotWhole := m.Search(q, 10, Options{Whole: true})
			t2 := time.Now()
			took, tookWhole = took+t1.Sub(t0), tookWhole+t2.Sub(t1)
			r += recall(got, s.exact(q, 10, false))
			rw += recall(gotWhole, s.exact(q, 10, true))
		}
		stats := m.Stats()
		fmt.Printf("| %d | %d | %.0f MB | %v | %.0f MB | %v | %v | %.3f | %v | %.3f |\n", n, stats.Vectors, float64(stats.Bytes)/1e6,
			built.Round(time.Second), float64(size)/1e6, read.Round(10*time.Millisecond), (took / nq).Round(100*time.Microsecond),
			r/nq, (tookWhole / nq).Round(10*time.Microsecond), rw/nq)
	}
}

// TestRealText measures recall on real text: OTR_REALTEXT=folder embeds every Markdown file in it with the built-in
// model, as articles with passages, and asks 300 of their sentences.
func TestRealText(t *testing.T) {
	root := os.Getenv("OTR_REALTEXT")
	if root == "" {
		t.Skip("OTR_REALTEXT not set")
	}
	e := embed.Builtin{}
	s := newStore()
	m := NewMemory(1, s.load)
	var sentences []string
	seen := map[string]bool{}
	id := int64(0)
	_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".git") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil || len(b) < 300 || seen[string(b[:min(len(b), 2000)])] {
			return nil
		}
		seen[string(b[:min(len(b), 2000)])] = true
		text := string(b)
		texts := append([]string{filepath.Base(p) + "\n" + text[:min(2000, len(text))]}, embed.Passages(filepath.Base(p), text, embed.PassageSize, 24)...)
		vecs, err := e.Embed(context.Background(), texts)
		if err != nil {
			return nil
		}
		id++
		s.put(m, id, embed.Pack(vecs))
		for _, l := range strings.Split(text, "\n") {
			if len(l) > 80 && len(l) < 300 {
				sentences = append(sentences, l)
			}
		}
		return nil
	})
	m.Tidy()
	m.Wait()
	r := rand.New(rand.NewPCG(1, 2))
	var sum, sumWhole float64
	const nq = 300
	for range nq {
		q, _ := e.Embed(context.Background(), []string{sentences[r.IntN(len(sentences))]})
		sum += recall(m.Search(q[0], 10, Options{}), s.exact(q[0], 10, false))
		sumWhole += recall(m.Search(q[0], 10, Options{Whole: true}), s.exact(q[0], 10, true))
	}
	st := m.Stats()
	t.Logf("%d articles, %d vectors, %.0f MB, graph %v: recall@10 %.3f, whole texts %.3f", st.IDs, st.Vectors, float64(st.Bytes)/1e6, st.Graph, sum/nq, sumWhole/nq)
}

func splitInts(s string) []int {
	var out []int
	for _, f := range strings.Split(s, ",") {
		if n, err := strconv.Atoi(f); err == nil {
			out = append(out, n)
		}
	}
	return out
}
