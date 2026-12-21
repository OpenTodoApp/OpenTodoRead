package vindex

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
)

// The graph is saved so that a restart does not build it again: the vectors come from the store as always, the graph
// file only says which whole text is next to which. A file that no longer fits what the store holds is not used.

const graphMagic = "OTRG2\n"

// lostMost is how much of a saved graph may be missing or new before it is built again instead.
const lostMost = 0.05

// ErrStale says that a saved graph is of other vectors.
var ErrStale = errors.New("vindex: the saved graph is of other vectors")

// Save writes the graph, if the index has one.
func (m *Memory) Save(w io.Writer) error {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, g := m.st, m.st.graph
	if g == nil {
		return errors.New("vindex: no graph to save")
	}
	m.changed.Store(false)
	bw := bufio.NewWriterSize(w, 1<<20)
	put := func(v any) { _ = binary.Write(bw, binary.LittleEndian, v) }
	_, _ = bw.WriteString(graphMagic)
	put(uint32(st.rows.dims)) // #nosec G115 -- a few thousand at most
	put(uint32(len(g.nodes))) // #nosec G115 -- fewer than 2^32
	put(g.entry)
	put(int32(g.top)) // #nosec G115 -- a few dozen
	for n, row := range g.nodes {
		node := uint32(n) // #nosec G115 -- fewer than 2^32
		put(st.rowID[row])
		put(uint8(g.level(node))) // #nosec G115 -- levels stay below 255
		for layer := range g.level(node) + 1 {
			nb := g.neighbours(node, layer)
			put(uint8(len(nb))) // #nosec G115 -- at most m0
			put(nb)
		}
	}
	return bw.Flush()
}

// Load attaches a graph saved by Save to the vectors put since NewMemory. What was removed since is left out and what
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
	var dims, count, entry uint32
	var top int32
	get(&dims)
	get(&count)
	get(&entry)
	get(&top)
	if fail != nil || int(dims) != st.rows.dims || count > st.rows.n+1 {
		return ErrStale
	}
	rowOf := make([]int64, count) // -1: lost
	levels := make([][][]uint32, count)
	lost := 0
	for n := range count {
		var owner int64
		var level uint8
		get(&owner)
		get(&level)
		layers := make([][]uint32, int(level)+1)
		for l := range layers {
			var c uint8
			get(&c)
			if fail != nil {
				return ErrStale
			}
			layers[l] = make([]uint32, c)
			get(layers[l])
		}
		levels[n] = layers
		rowOf[n] = -1
		if e, ok := st.ids[owner]; ok {
			rowOf[n] = int64(e.row)
		} else {
			lost++
		}
	}
	if fail != nil {
		return ErrStale
	}
	inGraph := make(map[uint32]bool, count)
	for _, r := range rowOf {
		if r >= 0 {
			inGraph[uint32(r)] = true // #nosec G115 -- a row
		}
	}
	var missing []uint32
	for row := range st.rows.n {
		if !st.rowDead[row] && !inGraph[row] {
			missing = append(missing, row)
		}
	}
	if float64(lost+len(missing)) > lostMost*float64(max(1, int(count))) {
		return ErrStale
	}
	g := newGraph(&st.rows, m.seed)
	local := make([]int64, count) // file number to the graph's, -1 when lost
	for n, r := range rowOf {
		local[n] = -1
		if r >= 0 {
			local[n] = int64(len(g.nodes))
			g.nodes = append(g.nodes, uint32(r)) // #nosec G115 -- a row
		}
	}
	g.links0 = make([]uint32, len(g.nodes)*g.m0)
	g.count0 = make([]uint8, len(g.nodes))
	for n, layers := range levels {
		me := local[n]
		if me < 0 {
			continue
		}
		node := uint32(me) // #nosec G115 -- a graph number
		if len(layers) > 1 {
			g.upper[node] = make([][]uint32, len(layers)-1)
		}
		for l, nb := range layers {
			kept := make([]uint32, 0, len(nb))
			for _, x := range nb {
				if int(x) < len(local) && local[x] >= 0 {
					kept = append(kept, uint32(local[x])) // #nosec G115 -- a graph number
				}
			}
			if l == 0 {
				g.setNeighbours(node, 0, kept[:min(len(kept), g.m0)])
			} else {
				g.upper[node][l-1] = kept
			}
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
	for _, row := range missing {
		g.add(row)
	}
	st.graph = g
	m.changed.Store(false)
	return nil
}
