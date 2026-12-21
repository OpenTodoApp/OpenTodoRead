package vindex

import (
	"math/bits"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// GraphFrom is how many ids an index holds before it searches the whole texts by graph: below it an exact scan is fast
// enough (about 3 ms for 20,000 on one core) and finds the true best.
var GraphFrom = 20000

// EfSearch is how many candidates a graph search weighs at least; more finds more of the true best, slower.
var EfSearch = 160

// Rerank is how many ids each of the two quick lists proposes (closest whole text, closest passage by its bits); their
// exact vectors are then read from the store and compared with the question.
var Rerank = 200

// warmMost is how many vectors an index takes before it knows the centre of its vectors, which the passages' bits are
// taken around. Until then what it holds is always among the candidates.
const warmMost = 512

// Loader reads the exact vectors of ids from where they are kept (the store): the whole text first, then the passages.
type Loader func(ids []int64) map[int64]embed.Packed

// Memory is an Index in the server's memory, made to fit a small server: of each id it keeps the vector of the whole
// text at 4 bits a dimension (132 bytes for 256), and of each vector one bit a dimension (32 bytes), the sign of its
// difference from the centre of all. A question finds its candidates in two lists, the ids whose whole text is closest
// (by graph once there are GraphFrom ids, exactly below) and those with the passage closest by its bits; their exact
// vectors are read from the store by load and decide. At 200,000 articles of 8 vectors this is about 120 MB.
type Memory struct {
	mu   sync.RWMutex
	st   *state
	busy bool // a rebuild is running
	log  []op // what changed while it ran, replayed on the new state
	seed uint64
	load Loader
	// changed says the graph changed since it was last saved or loaded.
	changed atomic.Bool
	// Tidied, when set, is called after a rebuild Tidy started is in place.
	Tidied func()
}

type state struct {
	rows     slab      // the whole text of each id, 4 bits a dimension, by row
	rowID    []int64   // by row
	rowDead  []bool    // by row: removed or replaced, or room left at the end of a chunk
	deadRows int       // ids removed, rows not yet rebuilt away
	words    int       // uint64s a vector's bits take
	codes    []uint64  // the bits of every vector, by code
	codeRow  []uint32  // whose they are
	dead     int       // codes of removed ids
	vectors  int       // live vectors
	center   []float32 // nil until warmMost vectors came
	warm     []warmPut // what came before the centre was known: its bits are not made yet
	ids      map[int64]entry
	graph    *graph // of the rows
}

type entry struct {
	row   uint32
	first uint32 // its first code; codes of warm ids are not made yet
	n     uint16
	warm  bool
}

type warmPut struct {
	id   int64
	vecs embed.Packed
}

type op struct {
	id   int64
	vecs embed.Packed // none: removed
}

// NewMemory is an empty index reading exact vectors with load; seed makes its graph the same every time.
func NewMemory(seed uint64, load Loader) *Memory {
	return &Memory{st: newState(), seed: seed, load: load}
}

func newState() *state { return &state{ids: map[int64]entry{}} }

func (m *Memory) Put(id int64, vecs embed.Packed) {
	if vecs.Len() == 0 {
		m.Remove(id)
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.rows.dims == 0 {
		m.st.setDims(vecs.Dims)
	}
	if vecs.Dims != m.st.rows.dims || vecs.Len() > 0xffff {
		return
	}
	if m.busy {
		m.log = append(m.log, op{id, clonePacked(vecs)})
	}
	m.st.put(id, vecs)
	if m.st.graph != nil {
		m.changed.Store(true)
	}
}

func clonePacked(p embed.Packed) embed.Packed {
	return embed.Packed{Dims: p.Dims, Scales: slices.Clone(p.Scales), Values: slices.Clone(p.Values)}
}

func (m *Memory) Remove(id int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.busy {
		m.log = append(m.log, op{id: id})
	}
	m.st.remove(id)
}

// Changed says whether the graph changed since it was last saved or loaded.
func (m *Memory) Changed() bool { return m.changed.Load() }

func (m *Memory) Get(id int64) (embed.Packed, bool) {
	m.mu.RLock()
	_, ok := m.st.ids[id]
	m.mu.RUnlock()
	if !ok || m.load == nil {
		return embed.Packed{}, false
	}
	v, ok := m.load([]int64{id})[id]
	return v, ok && v.Len() > 0
}

func (m *Memory) Compare(id int64, q []float32, o Options) (Hit, bool) {
	if !o.Whole {
		v, ok := m.Get(id)
		if !ok || v.Dims != len(q) {
			return Hit{}, false
		}
		s, at := v.Best(q)
		return Hit{ID: id, Score: s, At: at}, at >= 0
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	e, ok := st.ids[id]
	if !ok || len(q) != st.rows.dims {
		return Hit{}, false
	}
	return Hit{ID: id, Score: st.rows.dot(e.row, q)}, true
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
	Graph   bool // it searches the whole texts by graph
	Bytes   int64
}

// Stats says what the index holds, and about how many bytes of memory it takes.
func (m *Memory) Stats() Stats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	var b int64
	for _, c := range st.rows.chunks {
		if c != nil {
			b += int64(cap(c.values) + 4*cap(c.scales))
		}
	}
	b += int64(8*cap(st.codes) + 4*cap(st.codeRow) + 8*cap(st.rowID) + cap(st.rowDead))
	b += int64(len(st.ids)) * 48 // a map entry, about
	for _, w := range st.warm {
		b += int64(len(w.vecs.Values) + 4*len(w.vecs.Scales))
	}
	if g := st.graph; g != nil {
		b += int64(4*cap(g.links0)+cap(g.count0)+4*cap(g.nodes)) + int64(len(g.upper)*64)
	}
	return Stats{IDs: len(st.ids), Vectors: st.vectors, Dead: st.dead, Graph: st.graph != nil, Bytes: b}
}

func (st *state) setDims(dims int) {
	st.rows.setDims(dims)
	st.words = (dims + 63) / 64
}

func (st *state) put(id int64, vecs embed.Packed) {
	st.remove(id)
	before := st.rows.n
	row, ok := st.rows.add(st.rows.pack4(embed.Packed{Dims: vecs.Dims, Scales: vecs.Scales[:1], Values: vecs.Values[:vecs.Dims]}))
	if !ok {
		return
	}
	for n := before; n < row; n++ { // room left at the end of a chunk
		st.rowID, st.rowDead = append(st.rowID, 0), append(st.rowDead, true)
	}
	st.rowID, st.rowDead = append(st.rowID, id), append(st.rowDead, false)
	e := entry{row: row, n: uint16(vecs.Len())} // #nosec G115 -- checked by Put
	if st.center == nil {
		e.warm = true
		st.warm = append(st.warm, warmPut{id, clonePacked(vecs)})
	} else {
		e.first = st.addCodes(row, vecs)
	}
	st.ids[id] = e
	st.vectors += vecs.Len()
	if st.graph != nil {
		st.graph.add(row)
	}
	if st.center == nil && st.warmVectors() >= warmMost {
		st.warmUp()
	}
}

func (st *state) warmVectors() int {
	n := 0
	for _, w := range st.warm {
		n += w.vecs.Len()
	}
	return n
}

// warmUp takes the centre of the vectors that came so far, and makes their bits.
func (st *state) warmUp() {
	center := make([]float32, st.rows.dims)
	n := 0
	for _, w := range st.warm {
		for i := range w.vecs.Len() {
			for j, x := range w.vecs.Values[i*w.vecs.Dims : (i+1)*w.vecs.Dims] {
				center[j] += float32(x) * w.vecs.Scales[i]
			}
			n++
		}
	}
	for j := range center {
		center[j] /= float32(max(n, 1))
	}
	st.center = center
	warm := st.warm
	st.warm = nil
	for _, w := range warm {
		e, ok := st.ids[w.id]
		if !ok || !e.warm {
			continue
		}
		e.first, e.warm = st.addCodes(e.row, w.vecs), false
		st.ids[w.id] = e
	}
}

// addCodes appends the bits of vecs and gives the number of the first.
func (st *state) addCodes(row uint32, vecs embed.Packed) uint32 {
	first := uint32(len(st.codeRow)) // #nosec G115 -- fewer than 2^32 vectors
	for i := range vecs.Len() {
		st.codes = append(st.codes, make([]uint64, st.words)...)
		code := st.codes[len(st.codes)-st.words:]
		for j, x := range vecs.Values[i*vecs.Dims : (i+1)*vecs.Dims] {
			if float32(x)*vecs.Scales[i] > st.center[j] {
				code[j/64] |= 1 << (j % 64)
			}
		}
		st.codeRow = append(st.codeRow, row)
	}
	return first
}

func (st *state) code(q []float32) []uint64 {
	c := make([]uint64, st.words)
	for j, x := range q {
		if x > st.center[j] {
			c[j/64] |= 1 << (j % 64)
		}
	}
	return c
}

func (st *state) remove(id int64) {
	e, ok := st.ids[id]
	if !ok {
		return
	}
	delete(st.ids, id)
	st.rowDead[e.row] = true
	st.deadRows++
	st.vectors -= int(e.n)
	if e.warm {
		st.warm = slices.DeleteFunc(st.warm, func(w warmPut) bool { return w.id == id })
	} else {
		st.dead += int(e.n)
	}
}

// Tidy starts a rebuild in the background when the index should search by graph and does not yet, or when a third of
// what it holds is dead. It says whether it started one.
func (m *Memory) Tidy() bool {
	m.mu.Lock()
	st := m.st
	need := (st.graph == nil && len(st.ids) >= GraphFrom) ||
		(st.dead > chunkSize && st.dead > st.vectors/3) || (st.deadRows > chunkSize && st.deadRows > len(st.ids)/3)
	if m.busy || !need {
		m.mu.Unlock()
		return false
	}
	m.busy, m.log = true, nil
	// What is live now, as views taken under the lock: what they show is never written again.
	type live struct {
		id    int64
		e     entry
		whole raw
		bits  []uint64
		vecs  embed.Packed // warm ones
	}
	all := make([]live, 0, len(st.ids))
	for id, e := range st.ids {
		l := live{id: id, e: e, whole: st.rows.raw(e.row, 1)}
		if !e.warm {
			l.bits = st.codes[int(e.first)*st.words : (int(e.first)+int(e.n))*st.words : (int(e.first)+int(e.n))*st.words]
		}
		all = append(all, l)
	}
	for _, w := range st.warm {
		for i := range all {
			if all[i].id == w.id {
				all[i].vecs = w.vecs
			}
		}
	}
	dims, center := st.rows.dims, st.center
	m.mu.Unlock()
	slices.SortFunc(all, func(a, b live) int { return int(a.e.row) - int(b.e.row) }) // the order they came
	go func() {
		next := newState()
		next.setDims(dims)
		next.center = center
		for _, l := range all {
			row, ok := next.rows.add(l.whole)
			if !ok {
				continue
			}
			for int(row) > len(next.rowID) {
				next.rowID, next.rowDead = append(next.rowID, 0), append(next.rowDead, true)
			}
			next.rowID, next.rowDead = append(next.rowID, l.id), append(next.rowDead, false)
			e := entry{row: row, n: l.e.n, warm: l.e.warm}
			if l.e.warm {
				next.warm = append(next.warm, warmPut{l.id, l.vecs})
			} else {
				e.first = uint32(len(next.codeRow)) // #nosec G115 -- fewer than 2^32 vectors
				next.codes = append(next.codes, l.bits...)
				for range l.e.n {
					next.codeRow = append(next.codeRow, row)
				}
			}
			next.ids[l.id] = e
			next.vectors += int(l.e.n)
		}
		if len(next.ids) >= GraphFrom {
			next.build(m.seed)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		for _, o := range m.log {
			if o.vecs.Len() == 0 {
				next.remove(o.id)
			} else {
				next.put(o.id, o.vecs)
			}
		}
		m.st, m.busy, m.log = next, false, nil
		m.changed.Store(next.graph != nil)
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

// build makes the graph of a state nobody else sees yet; on every core when it is worth it, else on one, which makes
// the same graph every time.
func (st *state) build(seed uint64) {
	var rows []uint32
	for n := range st.rows.n {
		if !st.rowDead[n] {
			rows = append(rows, n)
		}
	}
	workers := runtime.GOMAXPROCS(0)
	if len(rows) < 20000 {
		workers = 1
	}
	g := newGraph(&st.rows, seed)
	g.build(rows, workers)
	st.graph = g
}

func (m *Memory) Search(q []float32, k int, o Options) []Hit {
	if k <= 0 {
		return nil
	}
	m.mu.RLock()
	st := m.st
	if len(q) != st.rows.dims || len(st.ids) == 0 {
		m.mu.RUnlock()
		return nil
	}
	keep := func(row uint32) bool { return !st.rowDead[row] && (o.Keep == nil || o.Keep(st.rowID[row])) }
	cand := map[int64]bool{}
	if o.Whole {
		// The 4 bits order the near ones; their exact vectors decide.
		for _, h := range st.wholeTop(q, max(4*k, 40), keep) {
			cand[h.ID] = true
		}
		m.mu.RUnlock()
		return m.rerank(q, k, cand, true)
	}
	for _, h := range st.wholeTop(q, Rerank, keep) {
		cand[h.ID] = true
	}
	for _, h := range st.bitsTop(q, Rerank, keep) {
		cand[h.ID] = true
	}
	for _, w := range st.warm {
		if o.Keep == nil || o.Keep(w.id) {
			cand[w.id] = true
		}
	}
	m.mu.RUnlock()
	return m.rerank(q, k, cand, false)
}

// rerank reads the exact vectors of the candidates and keeps the k closest to q.
func (m *Memory) rerank(q []float32, k int, cand map[int64]bool, whole bool) []Hit {
	if m.load == nil || len(cand) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(cand))
	for id := range cand {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	top := topK{k: k}
	for id, v := range m.load(ids) {
		if v.Dims != len(q) || v.Len() == 0 || !cand[id] {
			continue
		}
		if whole {
			top.offer(Hit{ID: id, Score: v.DotAt(0, q)})
		} else if s, at := v.Best(q); at >= 0 {
			top.offer(Hit{ID: id, Score: s, At: at})
		}
	}
	return top.sorted()
}

// wholeTop is the k ids whose whole text is closest to q: by graph, or by an exact scan.
func (st *state) wholeTop(q []float32, k int, keep func(uint32) bool) []Hit {
	top := topK{k: k}
	if g := st.graph; g != nil {
		for _, f := range g.search(q, max(EfSearch, k), func(n uint32) bool { return keep(g.nodes[n]) }) {
			top.offer(Hit{ID: st.rowID[g.nodes[f.n]], Score: f.sim})
		}
		return top.sorted()
	}
	for row := range st.rows.n {
		if keep(row) {
			top.offer(Hit{ID: st.rowID[row], Score: st.rows.dot(row, q)})
		}
	}
	return top.sorted()
}

// bitsTop is the k ids with the vector closest to q by its bits, on every core.
func (st *state) bitsTop(q []float32, k int, keep func(uint32) bool) []Hit {
	if st.center == nil || len(st.codeRow) == 0 {
		return nil
	}
	qc := st.code(q)
	n := len(st.codeRow)
	workers := min(runtime.GOMAXPROCS(0), max(1, n/65536))
	per := (n + workers - 1) / workers
	results := make([]topK, workers)
	var wg sync.WaitGroup
	for w := range workers {
		from, to := w*per, min(n, (w+1)*per)
		wg.Go(func() {
			top := &results[w]
			top.k = k
			cur, best := uint32(0), -1
			flush := func() {
				if best >= 0 {
					top.offer(Hit{ID: st.rowID[cur], Score: -float32(best)})
				}
			}
			for i := from; i < to; i++ {
				row := st.codeRow[i]
				if row != cur {
					flush()
					cur, best = row, -1
					if !keep(row) {
						best = -2 // skip this row's codes
					}
				}
				if best == -2 {
					continue
				}
				d := 0
				for j, x := range st.codes[i*st.words : (i+1)*st.words] {
					d += bits.OnesCount64(x ^ qc[j])
				}
				if best < 0 || d < best {
					best = d
				}
			}
			flush()
		})
	}
	wg.Wait()
	all := topK{k: k}
	seen := map[int64]bool{}
	for _, r := range results {
		for _, h := range r.h {
			if !seen[h.ID] {
				seen[h.ID] = true
				all.offer(h)
			}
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
