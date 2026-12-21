// Package vindex is where vectors are searched. An id (an article, a kept thing) has one or more vectors: the first of
// the whole text, then one for each passage. Index is what the server asks; Memory is the index Read ships, in the
// server's memory and in pure Go: an exact scan while there are few vectors, a navigable graph (HNSW) once there are
// many. Another index (Qdrant, pgvector, a file) can stand in its place by implementing Index.
package vindex

import (
	"io"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// Index holds the vectors of ids and finds the closest to a question.
type Index interface {
	// Put sets the vectors of id, replacing those it had.
	Put(id int64, vecs embed.Packed)
	// Remove forgets id.
	Remove(id int64)
	// Get is the vectors of id.
	Get(id int64) (embed.Packed, bool)
	// Compare is how close q is to id: to the vector of its whole text with Whole, else to the closest of its vectors.
	Compare(id int64, q []float32, o Options) (Hit, bool)
	// Search is up to k ids closest to q, best first, each by the closest of its vectors (only the first with Whole).
	Search(q []float32, k int, o Options) []Hit
	// Len is how many ids there are.
	Len() int
}

// Options narrow a search.
type Options struct {
	// Whole compares q with the vector of the whole text only, not with the passages.
	Whole bool
	// Keep, when set, says which ids may be found.
	Keep func(id int64) bool
}

// Hit is an id found: how close it is, and by which of its vectors (0 is the whole text).
type Hit struct {
	ID    int64
	Score float32
	At    int
}

// Tidier is an index that does its upkeep when asked: Memory builds its graphs, or builds them again without what was
// removed. It says whether it started.
type Tidier interface {
	Tidy() bool
}

// Saver is an index that can save what took time to make, and use it again at the next start.
type Saver interface {
	// Save writes it; Changed says whether there is anything new to write since the last Save or Load.
	Save(w io.Writer) error
	Load(r io.Reader) error
	Changed() bool
}
