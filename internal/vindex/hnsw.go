package vindex

import (
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
)

// graph is a hierarchical navigable small world (Malkov and Yashunin, 2016) over some of the vectors of a slab. A
// search walks from one entry down the layers, always towards what is closer to the question, so it compares the
// question with a few thousand vectors instead of all of them.
type graph struct {
	s       *slab
	m, m0   int // neighbours a node keeps above layer 0, and on it
	efBuild int // how many candidates an insert weighs
	mult    float64
	rng     *rand.Rand

	nodes  []uint32 // the graph's own numbers, to the slab's
	links0 []uint32 // layer 0: m0 slots a node
	count0 []uint8
	upper  map[uint32][][]uint32 // layers 1 and above of the few nodes that reach them
	entry  uint32
	top    int

	visits sync.Pool

	// While build inserts on every core, the neighbours of a node are read and changed under its stripe's lock, and
	// the entry under mu. A graph searched or grown one insert at a time needs none of it.
	parallel bool
	stripes  [4096]sync.Mutex
	mu       sync.RWMutex
}

const (
	graphM       = 12
	graphEfBuild = 100
)

func newGraph(s *slab, seed uint64) *graph {
	// #nosec G404 -- the levels of a graph's nodes, not a secret
	return &graph{s: s, m: graphM, m0: 2 * graphM, efBuild: graphEfBuild, mult: 1 / math.Log(graphM),
		rng: rand.New(rand.NewPCG(seed, 0x0d1e)), upper: map[uint32][][]uint32{}, top: -1}
}

// visited marks the nodes a search has seen; one for each search at the same time, reused.
type visited struct {
	gen  uint32
	seen []uint32
}

func (g *graph) visitor() *visited {
	v, _ := g.visits.Get().(*visited)
	if v == nil {
		v = &visited{}
	}
	if len(v.seen) < len(g.nodes) {
		v.seen = append(v.seen, make([]uint32, len(g.nodes)-len(v.seen)+1024)...)
	}
	v.gen++
	if v.gen == 0 { // wrapped: start again
		clear(v.seen)
		v.gen = 1
	}
	return v
}

func (v *visited) visit(n uint32) bool {
	if v.seen[n] == v.gen {
		return false
	}
	v.seen[n] = v.gen
	return true
}

func (g *graph) neighbours(n uint32, layer int) []uint32 {
	if layer == 0 {
		at := int(n) * g.m0
		return g.links0[at : at+int(g.count0[n])]
	}
	return g.upper[n][layer-1]
}

// copyNeighbours is the neighbours of n in buf, safe while others insert.
func (g *graph) copyNeighbours(n uint32, layer int, buf []uint32) []uint32 {
	if !g.parallel {
		return g.neighbours(n, layer)
	}
	l := &g.stripes[n%uint32(len(g.stripes))]
	l.Lock()
	buf = append(buf[:0], g.neighbours(n, layer)...)
	l.Unlock()
	return buf
}

func (g *graph) lock(n uint32) func() {
	if !g.parallel {
		return func() {}
	}
	l := &g.stripes[n%uint32(len(g.stripes))]
	l.Lock()
	return l.Unlock
}

func (g *graph) setNeighbours(n uint32, layer int, to []uint32) {
	if layer == 0 {
		at := int(n) * g.m0
		copy(g.links0[at:at+g.m0], to)
		g.count0[n] = uint8(len(to)) // #nosec G115 -- at most m0, 24
		return
	}
	g.upper[n][layer-1] = append(g.upper[n][layer-1][:0], to...)
}

func (g *graph) sim(n uint32, q []float32) float32 { return g.s.dot(g.nodes[n], q) }

// add puts the slab's vector at slabAt in the graph, one insert at a time.
func (g *graph) add(slabAt uint32) {
	n := g.grow([]uint32{slabAt})
	g.insert(n)
}

// grow makes room for the vectors at slabs and gives the number of the first; each gets its level now.
func (g *graph) grow(slabs []uint32) uint32 {
	first := uint32(len(g.nodes)) // #nosec G115 -- a slab holds fewer than 2^32 vectors
	g.nodes = append(g.nodes, slabs...)
	g.links0 = append(g.links0, make([]uint32, len(slabs)*g.m0)...)
	g.count0 = append(g.count0, make([]uint8, len(slabs))...)
	for i := range slabs {
		if level := int(-math.Log(1-g.rng.Float64()) * g.mult); level > 0 {
			g.upper[first+uint32(i)] = make([][]uint32, level) // #nosec G115 -- as above
		}
	}
	return first
}

func (g *graph) level(n uint32) int { return len(g.upper[n]) }

// build inserts the vectors at slabs on every core.
func (g *graph) build(slabs []uint32, workers int) {
	if len(slabs) == 0 {
		return
	}
	first := g.grow(slabs)
	g.insert(first)
	next := atomic.Uint32{}
	next.Store(first + 1)
	end := first + uint32(len(slabs)) // #nosec G115 -- as above
	if workers <= 1 {
		for n := first + 1; n < end; n++ {
			g.insert(n)
		}
		return
	}
	g.parallel = true
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := next.Add(1) - 1; n < end; n = next.Add(1) - 1 {
				g.insert(n)
			}
		}()
	}
	wg.Wait()
	g.parallel = false
}

func (g *graph) insert(n uint32) {
	level := g.level(n)
	if g.parallel {
		g.mu.RLock()
	}
	ep, top := g.entry, g.top
	if g.parallel {
		g.mu.RUnlock()
	}
	if top < 0 {
		g.entry, g.top = n, level
		return
	}
	q := g.s.float(g.nodes[n])
	epSim := g.sim(ep, q)
	for layer := top; layer > level; layer-- {
		ep, epSim = g.greedy(q, ep, epSim, layer)
	}
	near := []scoredNode{{ep, epSim}}
	for layer := min(level, top); layer >= 0; layer-- {
		near = g.searchLayer(q, near, g.efBuild, layer, nil)
		most := g.m
		if layer == 0 {
			most = g.m0
		}
		chosen := g.choose(near, g.m)
		ids := make([]uint32, len(chosen))
		for i, c := range chosen {
			ids[i] = c.n
		}
		unlock := g.lock(n)
		g.setNeighbours(n, layer, ids)
		unlock()
		for _, c := range chosen {
			g.link(c.n, n, c.sim, layer, most)
		}
	}
	if level > top {
		if g.parallel {
			g.mu.Lock()
			defer g.mu.Unlock()
		}
		if level > g.top {
			g.entry, g.top = n, level
		}
	}
}

// link adds to to the neighbours of from, choosing again among them when there are too many.
func (g *graph) link(from, to uint32, sim float32, layer, most int) {
	defer g.lock(from)()
	have := g.neighbours(from, layer)
	if len(have) < most {
		g.setNeighbours(from, layer, append(append(make([]uint32, 0, len(have)+1), have...), to))
		return
	}
	v := g.s.float(g.nodes[from])
	all := make([]scoredNode, 0, len(have)+1)
	all = append(all, scoredNode{to, sim})
	for _, h := range have {
		all = append(all, scoredNode{h, g.sim(h, v)})
	}
	sortScored(all)
	chosen := g.choose(all, most)
	ids := make([]uint32, len(chosen))
	for i, c := range chosen {
		ids[i] = c.n
	}
	g.setNeighbours(from, layer, ids)
}

// choose keeps up to most of the candidates, best first, leaving out one that is closer to a kept one than to the
// node: the neighbours then point in different directions, and a search reaches every part of the graph. When that
// leaves room, the closest of those left out fill it, so that passages of one text, all close to each other, stay
// reachable.
func (g *graph) choose(cands []scoredNode, most int) []scoredNode {
	if len(cands) <= most {
		return cands
	}
	kept := make([]scoredNode, 0, most)
	var left []scoredNode
	vecs := make([][]float32, 0, most)
	for _, c := range cands {
		ok := true
		for _, v := range vecs {
			if g.sim(c.n, v) > c.sim {
				ok = false
				break
			}
		}
		if !ok {
			left = append(left, c)
			continue
		}
		kept = append(kept, c)
		vecs = append(vecs, g.s.float(g.nodes[c.n]))
		if len(kept) == most {
			return kept
		}
	}
	kept = append(kept, left[:min(len(left), most-len(kept))]...)
	sortScored(kept)
	return kept
}

// greedy walks on one layer to the node closest to q.
func (g *graph) greedy(q []float32, ep uint32, epSim float32, layer int) (uint32, float32) {
	buf := make([]uint32, 0, g.m0)
	for moved := true; moved; {
		moved = false
		for _, n := range g.copyNeighbours(ep, layer, buf) {
			if s := g.sim(n, q); s > epSim {
				ep, epSim, moved = n, s, true
			}
		}
	}
	return ep, epSim
}

// searchLayer is the ef nodes of one layer closest to q found from the entries, best first. keep, when set, says which
// nodes may be in the answer; the others are still walked through.
func (g *graph) searchLayer(q []float32, entries []scoredNode, ef, layer int, keep func(uint32) bool) []scoredNode {
	v := g.visitor()
	defer g.visits.Put(v)
	var cands maxHeap
	var found minHeap
	for _, e := range entries {
		v.visit(e.n)
		cands.push(e)
		if keep == nil || keep(e.n) {
			found.push(e)
		}
	}
	buf := make([]uint32, 0, g.m0)
	for len(cands) > 0 {
		c := cands.pop()
		if len(found) >= ef && c.sim < found[0].sim {
			break
		}
		for _, n := range g.copyNeighbours(c.n, layer, buf) {
			if !v.visit(n) {
				continue
			}
			s := g.sim(n, q)
			if len(found) < ef || s > found[0].sim {
				cands.push(scoredNode{n, s})
				if keep == nil || keep(n) {
					found.push(scoredNode{n, s})
					if len(found) > ef {
						found.pop()
					}
				}
			}
		}
	}
	out := []scoredNode(found)
	sortScored(out)
	return out
}

// search is up to ef nodes closest to q, best first.
func (g *graph) search(q []float32, ef int, keep func(uint32) bool) []scoredNode {
	if g.top < 0 {
		return nil
	}
	ep := g.entry
	epSim := g.sim(ep, q)
	for layer := g.top; layer > 0; layer-- {
		ep, epSim = g.greedy(q, ep, epSim, layer)
	}
	return g.searchLayer(q, []scoredNode{{ep, epSim}}, ef, 0, keep)
}

type scoredNode struct {
	n   uint32
	sim float32
}

func sortScored(s []scoredNode) {
	// insertion sort: the lists are short
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && (s[j].sim > s[j-1].sim || (s[j].sim == s[j-1].sim && s[j].n < s[j-1].n)); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// maxHeap pops the closest first; minHeap the farthest.
type maxHeap []scoredNode
type minHeap []scoredNode

func (h *maxHeap) push(x scoredNode) {
	*h = append(*h, x)
	s := *h
	for i := len(s) - 1; i > 0; {
		p := (i - 1) / 2
		if s[p].sim >= s[i].sim {
			break
		}
		s[p], s[i] = s[i], s[p]
		i = p
	}
}

func (h *maxHeap) pop() scoredNode {
	s := *h
	top := s[0]
	last := len(s) - 1
	s[0] = s[last]
	s = s[:last]
	for i := 0; ; {
		l, r, big := 2*i+1, 2*i+2, i
		if l < len(s) && s[l].sim > s[big].sim {
			big = l
		}
		if r < len(s) && s[r].sim > s[big].sim {
			big = r
		}
		if big == i {
			break
		}
		s[i], s[big] = s[big], s[i]
		i = big
	}
	*h = s
	return top
}

func (h *minHeap) push(x scoredNode) {
	*h = append(*h, x)
	s := *h
	for i := len(s) - 1; i > 0; {
		p := (i - 1) / 2
		if s[p].sim <= s[i].sim {
			break
		}
		s[p], s[i] = s[i], s[p]
		i = p
	}
}

func (h *minHeap) pop() scoredNode {
	s := *h
	top := s[0]
	last := len(s) - 1
	s[0] = s[last]
	s = s[:last]
	for i := 0; ; {
		l, r, small := 2*i+1, 2*i+2, i
		if l < len(s) && s[l].sim < s[small].sim {
			small = l
		}
		if r < len(s) && s[r].sim < s[small].sim {
			small = r
		}
		if small == i {
			break
		}
		s[i], s[small] = s[small], s[i]
		i = small
	}
	*h = s
	return top
}
