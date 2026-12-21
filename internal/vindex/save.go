package vindex

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
)

// The graphs are saved so that a restart does not build them again: the vectors come from the store as always, the
// graph file only says which vector is next to which. A file that no longer fits what the store holds is not used.

const graphMagic = "OTRG1\n"

// lostMost is how much of a saved graph may be missing or new before it is built again instead.
const lostMost = 0.05

// ErrStale says that a saved graph is of other vectors.
var ErrStale = errors.New("vindex: the saved graph is of other vectors")

// Save writes the graphs, if the index has them.
func (m *Memory) Save(w io.Writer) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := m.st
	if st.parts == nil {
		return errors.New("vindex: no graph to save")
	}
	m.changed.Store(false)
	bw := bufio.NewWriterSize(w, 1<<20)
	put := func(v any) { _ = binary.Write(bw, binary.LittleEndian, v) }
	_, _ = bw.WriteString(graphMagic)
	put(uint32(st.s.dims)) // #nosec G115 -- a few thousand at most
	for _, g := range []*graph{st.whole, st.parts} {
		put(uint32(len(g.nodes))) // #nosec G115 -- fewer than 2^32
		put(g.entry)
		put(int32(g.top)) // #nosec G115 -- a few dozen
		for n, at := range g.nodes {
			put(st.owner[at])
			put(st.at[at])
			put(uint8(g.level(uint32(n))))              // #nosec G115 -- levels stay below 255
			for layer := range g.level(uint32(n)) + 1 { // #nosec G115 -- as above
				nb := g.neighbours(uint32(n), layer) // #nosec G115 -- as above
				put(uint8(len(nb)))                  // #nosec G115 -- at most m0
				put(nb)
			}
		}
	}
	return bw.Flush()
}

// Load attaches graphs saved by Save to the vectors put since NewMemory. What was removed since is left out and what
// was added is inserted; when that is more than a few in a hundred, or the file is of other vectors, it gives ErrStale
// and the index stays as it was, for Tidy to build.
func (m *Memory) Load(r io.Reader) error {
	br := bufio.NewReaderSize(r, 1<<20)
	magic := make([]byte, len(graphMagic))
	if _, err := io.ReadFull(br, magic); err != nil || string(magic) != graphMagic {
		return ErrStale
	}
	var fail error
	get := func(v any) {
		if fail == nil {
			fail = binary.Read(br, binary.LittleEndian, v)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.st
	var dims uint32
	get(&dims)
	if fail != nil || int(dims) != st.s.dims {
		return ErrStale
	}
	var graphs [2]*graph
	for i, whole := range []bool{true, false} {
		g, err := st.readGraph(br, get, &fail, whole, m.seed+uint64(i)) // #nosec G115 -- 0 or 1
		if err != nil {
			return err
		}
		graphs[i] = g
	}
	if fail != nil {
		return ErrStale
	}
	st.whole, st.parts = graphs[0], graphs[1]
	m.changed.Store(false)
	return nil
}

func (st *state) readGraph(br *bufio.Reader, get func(any), fail *error, whole bool, seed uint64) (*graph, error) {
	var count, entry uint32
	var top int32
	get(&count)
	get(&entry)
	get(&top)
	if *fail != nil || count > st.s.n+1 {
		return nil, ErrStale
	}
	slabOf := make([]int64, count) // -1: lost
	var levels [][][]uint32
	lost := 0
	for n := range count {
		var owner int64
		var at uint16
		var level uint8
		get(&owner)
		get(&at)
		get(&level)
		layers := make([][]uint32, int(level)+1)
		for l := range layers {
			var c uint8
			get(&c)
			if *fail != nil {
				return nil, ErrStale
			}
			layers[l] = make([]uint32, c)
			get(layers[l])
		}
		levels = append(levels, layers)
		slabOf[n] = -1
		if sp, ok := st.ids[owner]; ok && at < sp.n {
			slabOf[n] = int64(sp.first) + int64(at)
		} else {
			lost++
		}
	}
	if *fail != nil {
		return nil, ErrStale
	}
	// What the graph should hold and does not.
	inGraph := make(map[uint32]bool, count)
	for _, s := range slabOf {
		if s >= 0 {
			inGraph[uint32(s)] = true // #nosec G115 -- a slab number
		}
	}
	var missing []uint32
	for n := range st.s.n {
		if !st.dead[n] && (!whole || st.at[n] == 0) && !inGraph[n] {
			missing = append(missing, n)
		}
	}
	if float64(lost+len(missing)) > lostMost*float64(max(1, int(count))) {
		return nil, ErrStale
	}
	g := newGraph(&st.s, seed)
	local := make([]int64, count) // file number to the graph's, -1 when lost
	for n, s := range slabOf {
		local[n] = -1
		if s >= 0 {
			local[n] = int64(len(g.nodes))
			g.nodes = append(g.nodes, uint32(s)) // #nosec G115 -- a slab number
		}
	}
	g.links0 = make([]uint32, len(g.nodes)*g.m0)
	g.count0 = make([]uint8, len(g.nodes))
	for n, layers := range levels {
		me := local[n]
		if me < 0 {
			continue
		}
		for l, nb := range layers {
			kept := make([]uint32, 0, len(nb))
			for _, x := range nb {
				if int(x) < len(local) && local[x] >= 0 {
					kept = append(kept, uint32(local[x])) // #nosec G115 -- a graph number
				}
			}
			if l == 0 {
				kept = kept[:min(len(kept), g.m0)]
				g.setNeighbours(uint32(me), 0, kept) // #nosec G115 -- as above
				continue
			}
			if l == 1 {
				g.upper[uint32(me)] = make([][]uint32, len(layers)-1) // #nosec G115 -- as above
			}
			g.upper[uint32(me)][l-1] = kept // #nosec G115 -- as above
		}
	}
	g.top = -1
	if int(entry) < len(local) && local[entry] >= 0 {
		g.entry, g.top = uint32(local[entry]), int(top) // #nosec G115 -- as above
	} else {
		for n := range g.nodes {
			if l := g.level(uint32(n)); l > g.top { // #nosec G115 -- as above
				g.entry, g.top = uint32(n), l // #nosec G115 -- as above
			}
		}
	}
	for _, n := range missing {
		g.add(n)
	}
	return g, nil
}
