package vindex

import (
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// GraphFrom is how many vectors an index holds before it searches by graph: below it an exact scan is fast enough
// (about 5 ms for 30,000 vectors of 256 dimensions) and finds the true best.
var GraphFrom = 30000

// EfSearch is how many candidates a graph search of the whole texts weighs at least, and EfParts one of every vector,
// where several passages of one id compete; more finds more of the true best, slower. At 200,000 articles of 8 vectors
// (TestScale), EfParts 160 finds 0.80 of the exact ten, 320 finds 0.94, 640 finds 0.98.
var (
	EfSearch = 160
	EfParts  = 640
)

// Memory is an Index in the server's memory. Vectors are int8 with a scale each, in one slab. Once it holds GraphFrom
// vectors, Tidy builds two graphs in the background, one of the whole texts and one of every vector; until they are
// ready, and below GraphFrom, a search is an exact scan on every core.
type Memory struct {
	mu   sync.RWMutex
	st   *state
	busy bool // a rebuild is running
	log  []op // what changed while it ran, replayed on the new state
	seed uint64
	// changed says the graphs changed since they were last saved or loaded.
	changed atomic.Bool
	// Tidied, when set, is called after a rebuild Tidy started is in place.
	Tidied func()
}

type state struct {
	s     slab
	ids   map[int64]span
	owner []int64 // by slab number
	at    []uint16
	dead  []bool // removed, replaced, or room left empty at the end of a chunk
	deadN int
	whole *graph // the vector of the whole text of each id
	parts *graph // every vector
}

type span struct {
	first uint32
	n     uint16
}

type op struct {
	id   int64
	vecs raw // none: removed
}

// NewMemory is an empty index; seed makes its graphs the same every time.
func NewMemory(seed uint64) *Memory {
	return &Memory{st: newState(), seed: seed}
}

func newState() *state { return &state{ids: map[int64]span{}} }

func (m *Memory) Put(id int64, vecs embed.Packed) {
	if vecs.Len() == 0 {
		m.Remove(id)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.s.dims == 0 {
		m.st.s.setDims(vecs.Dims)
	}
	if vecs.Dims != m.st.s.dims {
		return
	}
	r := m.st.s.pack4(vecs)
	if m.busy {
		m.log = append(m.log, op{id, r})
	}
	m.st.put(id, r)
	if m.st.parts != nil {
		m.changed.Store(true)
	}
}

// Changed says whether the graphs changed since they were last saved or loaded.
func (m *Memory) Changed() bool { return m.changed.Load() }

func (m *Memory) Remove(id int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy {
		m.log = append(m.log, op{id: id})
	}
	m.st.remove(id)
}

func (m *Memory) Get(id int64) (embed.Packed, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	sp, ok := m.st.ids[id]
	if !ok {
		return embed.Packed{}, false
	}
	return m.st.s.packed(sp.first, int(sp.n)), true
}

func (m *Memory) Compare(id int64, q []float32, o Options) (Hit, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	sp, ok := st.ids[id]
	if !ok || len(q) != st.s.dims {
		return Hit{}, false
	}
	h := Hit{ID: id, Score: st.s.dot(sp.first, q)}
	if !o.Whole {
		for i := uint32(1); i < uint32(sp.n); i++ {
			if d := st.s.dot(sp.first+i, q); d > h.Score {
				h.Score, h.At = d, int(i)
			}
		}
	}
	return h, true
}

func (m *Memory) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.st.ids)
}

// Stats is what an index holds.
type Stats struct {
	IDs     int  // articles or kept things
	Vectors int  // their vectors, whole texts and passages
	Dead    int  // vectors removed and not yet rebuilt away
	Graph   bool // it searches by graph
	Bytes   int64
}

// Stats says what the index holds, and about how many bytes of memory it takes.
func (m *Memory) Stats() Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	var bytes int64
	for _, c := range st.s.chunks {
		if c != nil {
			bytes += int64(len(c.values) + 4*len(c.scales))
		}
	}
	bytes += int64(len(st.owner)*11) + int64(len(st.ids)*24)
	for _, g := range []*graph{st.whole, st.parts} {
		if g != nil {
			bytes += int64(4*len(g.links0)+len(g.count0)+4*len(g.nodes)) + int64(len(g.upper)*48)
		}
	}
	return Stats{IDs: len(st.ids), Vectors: int(st.s.n) - st.deadN, Dead: st.deadN, Graph: st.parts != nil, Bytes: bytes}
}

func (st *state) put(id int64, vecs raw) {
	st.remove(id)
	if vecs.len() == 0 || vecs.len() > chunkSize {
		return
	}
	before := st.s.n
	first, ok := st.s.add(vecs)
	if !ok {
		return
	}
	for n := before; n < first; n++ { // room left at the end of a chunk
		st.owner, st.at, st.dead = append(st.owner, 0), append(st.at, 0), append(st.dead, true)
		st.deadN++
	}
	for i := range vecs.len() {
		st.owner, st.at, st.dead = append(st.owner, id), append(st.at, uint16(i)), append(st.dead, false) // #nosec G115 -- checked above
	}
	st.ids[id] = span{first, uint16(vecs.len())} // #nosec G115 -- checked above
	if st.parts != nil {
		for i := range uint32(vecs.len()) { // #nosec G115 -- checked above
			if i == 0 {
				st.whole.add(first)
			}
			st.parts.add(first + i)
		}
	}
}

func (st *state) remove(id int64) {
	sp, ok := st.ids[id]
	if !ok {
		return
	}
	delete(st.ids, id)
	for n := sp.first; n < sp.first+uint32(sp.n); n++ {
		st.dead[n] = true
	}
	st.deadN += int(sp.n)
}

// Tidy starts a rebuild in the background when the index should search by graph and does not yet, or when a quarter
// of what it holds is dead. It says whether it started one.
func (m *Memory) Tidy() bool {
	m.mu.Lock()
	st := m.st
	live := int(st.s.n) - st.deadN
	need := (st.parts == nil && live >= GraphFrom) || (st.deadN > chunkSize && st.deadN > live/3)
	if m.busy || !need {
		m.mu.Unlock()
		return false
	}
	m.busy, m.log = true, nil
	// What is live now, as views taken under the lock: what they show is never written again.
	type entry struct {
		id    int64
		first uint32
		vecs  raw
	}
	all := make([]entry, 0, len(st.ids))
	for id, sp := range st.ids {
		all = append(all, entry{id, sp.first, st.s.raw(sp.first, int(sp.n))})
	}
	dims := st.s.dims
	m.mu.Unlock()
	slices.SortFunc(all, func(a, b entry) int { return int(a.first) - int(b.first) }) // the order they came
	go func() {
		next := newState()
		next.s.setDims(dims)
		for _, e := range all {
			next.put(e.id, e.vecs)
		}
		if int(next.s.n)-next.deadN >= GraphFrom {
			next.build(m.seed)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, o := range m.log {
			if o.vecs.len() == 0 {
				next.remove(o.id)
			} else {
				next.put(o.id, o.vecs)
			}
		}
		m.st, m.busy, m.log = next, false, nil
		m.changed.Store(next.parts != nil)
		if m.Tidied != nil {
			go m.Tidied()
		}
	}()
	return true
}

// Wait waits for a rebuild Tidy started; for tests and benchmarks.
func (m *Memory) Wait() {
	for {
		m.mu.RLock()
		busy := m.busy
		m.mu.RUnlock()
		if !busy {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// build makes the graphs of a state nobody else sees yet, on every core.
func (st *state) build(seed uint64) {
	var wholes, all []uint32
	for n := range st.s.n {
		if !st.dead[n] {
			all = append(all, n)
			if st.at[n] == 0 {
				wholes = append(wholes, n)
			}
		}
	}
	// On every core when it is worth it; one core makes the same graph every time, which tests rely on.
	workers := runtime.GOMAXPROCS(0)
	if len(all) < 20000 {
		workers = 1
	}
	whole, parts := newGraph(&st.s, seed), newGraph(&st.s, seed+1)
	whole.build(wholes, workers)
	parts.build(all, workers)
	st.whole, st.parts = whole, parts
}

func (m *Memory) Search(q []float32, k int, o Options) []Hit {
	if k <= 0 {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	if len(q) != st.s.dims || len(st.ids) == 0 {
		return nil
	}
	if st.parts == nil {
		return st.scan(q, k, o)
	}
	g := st.parts
	if o.Whole {
		g = st.whole
	}
	keep := func(n uint32) bool {
		at := g.nodes[n]
		return !st.dead[at] && (o.Keep == nil || o.Keep(st.owner[at]))
	}
	ef := max(EfSearch, k)
	if !o.Whole {
		ef = max(EfParts, 4*k) // several passages of one id may come first
	}
	var top topK
	top.k = k
	seen := map[int64]bool{}
	for _, f := range g.search(q, ef, keep) {
		at := g.nodes[f.n]
		id := st.owner[at]
		if seen[id] {
			continue
		}
		seen[id] = true
		top.offer(Hit{ID: id, Score: f.sim, At: int(st.at[at])})
	}
	return top.sorted()
}

// scan compares q with every vector, a part of the slab on each core.
func (st *state) scan(q []float32, k int, o Options) []Hit {
	n := int(st.s.n)
	workers := min(runtime.GOMAXPROCS(0), max(1, n/8192))
	// Parts end at chunk boundaries or at the end, so the vectors of one id are in one part.
	per := (n/chunkSize + workers) / workers * chunkSize
	if workers == 1 {
		per = n
	}
	results := make([]topK, workers)
	var wg sync.WaitGroup
	for w := range workers {
		from, to := w*per, min(n, (w+1)*per)
		if from >= to {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			top := &results[w]
			top.k = k
			cur := Hit{ID: -1}
			for i := from; i < to; i++ {
				if st.dead[i] || (o.Whole && st.at[i] != 0) {
					continue
				}
				id := st.owner[i]
				if id != cur.ID {
					if cur.ID != -1 {
						top.offer(cur)
					}
					cur = Hit{ID: id, Score: -2, At: -1}
					if o.Keep != nil && !o.Keep(id) {
						cur.ID = -1
						// skip the rest of this id
						sp := st.ids[id]
						i = int(sp.first) + int(sp.n) - 1
						continue
					}
				}
				if s := st.s.dot(uint32(i), q); s > cur.Score { // #nosec G115 -- i < n
					cur.Score, cur.At = s, int(st.at[i])
				}
			}
			if cur.ID != -1 {
				top.offer(cur)
			}
		}()
	}
	wg.Wait()
	var all topK
	all.k = k
	for _, r := range results {
		for _, h := range r.h {
			all.offer(h)
		}
	}
	return all.sorted()
}

// topK keeps the k best hits: by score, then by the larger id, as the server always ordered them.
type topK struct {
	k int
	h []Hit // a heap, the worst first
}

func worse(a, b Hit) bool { return a.Score < b.Score || (a.Score == b.Score && a.ID < b.ID) }

func (t *topK) offer(x Hit) {
	if len(t.h) < t.k {
		t.h = append(t.h, x)
		for i := len(t.h) - 1; i > 0; {
			p := (i - 1) / 2
			if !worse(t.h[i], t.h[p]) {
				break
			}
			t.h[p], t.h[i] = t.h[i], t.h[p]
			i = p
		}
		return
	}
	if !worse(t.h[0], x) {
		return
	}
	t.h[0] = x
	for i := 0; ; {
		l, r, w := 2*i+1, 2*i+2, i
		if l < len(t.h) && worse(t.h[l], t.h[w]) {
			w = l
		}
		if r < len(t.h) && worse(t.h[r], t.h[w]) {
			w = r
		}
		if w == i {
			break
		}
		t.h[i], t.h[w] = t.h[w], t.h[i]
		i = w
	}
}

func (t *topK) sorted() []Hit {
	out := slices.Clone(t.h)
	slices.SortFunc(out, func(a, b Hit) int {
		if worse(b, a) {
			return -1
		}
		if worse(a, b) {
			return 1
		}
		return 0
	})
	return out
}
