package vindex

import "github.com/OpenTodoApp/OpenTodoRead/internal/embed"

// chunkSize is how many vectors a chunk of the slab holds. The vectors of one id are always in one chunk.
const chunkSize = 1 << 14

// maxChunks bounds the slab: 4,096 chunks of 16,384 vectors are 67 million vectors, far more than a server holds.
const maxChunks = 1 << 12

// slab is where the vectors live, int8 with a scale each, numbered in the order they came.
type slab struct {
	dims   int
	chunks [maxChunks]*chunk
	n      uint32 // the next number
}

type chunk struct {
	scales []float32
	values []int8
}

// add stores the vectors of p and gives the number of the first; ok is false when the slab is full.
func (s *slab) add(p embed.Packed) (uint32, bool) {
	at := int(s.n % chunkSize)
	if at+p.Len() > chunkSize {
		s.n += uint32(chunkSize - at) // they would not fit: the next chunk
		at = 0
	}
	c := int(s.n / chunkSize)
	if c >= maxChunks {
		return 0, false
	}
	if s.chunks[c] == nil {
		s.chunks[c] = &chunk{}
	}
	ch := s.chunks[c]
	if need := at + p.Len(); need > len(ch.scales) {
		// A chunk grows as it fills, so that a small index stays small. Views of the old arrays stay right: what was
		// written is never written again.
		size := min(chunkSize, max(need, 2*len(ch.scales), 64))
		scales, values := make([]float32, size), make([]int8, size*s.dims)
		copy(scales, ch.scales)
		copy(values, ch.values)
		ch.scales, ch.values = scales, values
	}
	copy(ch.scales[at:], p.Scales)
	copy(ch.values[at*s.dims:], p.Values)
	first := s.n
	s.n += uint32(p.Len()) // #nosec G115 -- at most chunkSize
	return first, true
}

// view is n vectors from first, without copying them.
func (s *slab) view(first uint32, n int) embed.Packed {
	ch, at := s.chunks[first/chunkSize], int(first%chunkSize)
	return embed.Packed{Dims: s.dims, Scales: ch.scales[at : at+n : at+n], Values: ch.values[at*s.dims : (at+n)*s.dims : (at+n)*s.dims]}
}

func (s *slab) row(n uint32) ([]int8, float32) {
	ch, at := s.chunks[n/chunkSize], int(n%chunkSize)
	return ch.values[at*s.dims : (at+1)*s.dims], ch.scales[at]
}

// dot is the similarity of q to the vector n.
func (s *slab) dot(n uint32, q []float32) float32 {
	row, scale := s.row(n)
	q = q[:len(row)]
	var a, b, c, d float32
	i := 0
	for ; i+4 <= len(row); i += 4 {
		a += q[i] * float32(row[i])
		b += q[i+1] * float32(row[i+1])
		c += q[i+2] * float32(row[i+2])
		d += q[i+3] * float32(row[i+3])
	}
	for ; i < len(row); i++ {
		a += q[i] * float32(row[i])
	}
	return (a + b + c + d) * scale
}

// float is the vector n, unpacked.
func (s *slab) float(n uint32) []float32 {
	row, scale := s.row(n)
	v := make([]float32, len(row))
	for i, x := range row {
		v[i] = float32(x) * scale
	}
	return v
}
