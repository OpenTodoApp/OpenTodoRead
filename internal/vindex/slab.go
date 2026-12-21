package vindex

import (
	"math"

	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
)

// chunkSize is how many vectors a chunk of the slab holds. The vectors of one id are always in one chunk.
const chunkSize = 1 << 14

// maxChunks bounds the slab: 4,096 chunks of 16,384 vectors are 67 million vectors, far more than a server holds.
const maxChunks = 1 << 12

// slab is where the vectors live, numbered in the order they came. Each is 4 bits a dimension with one scale: half
// the room of int8, and the retrieval evaluation finds the same with it (docs/search.md). A 256-dimension vector takes
// 132 bytes.
type slab struct {
	dims   int
	row    int // bytes a vector: two dimensions a byte
	chunks [maxChunks]*chunk
	n      uint32 // the next number
}

type chunk struct {
	scales []float32
	values []byte
}

// raw is vectors as the slab holds them, to copy them into another slab.
type raw struct {
	scales []float32
	values []byte
}

func (r raw) len() int { return len(r.scales) }

func (s *slab) setDims(dims int) {
	s.dims, s.row = dims, (dims+1)/2
}

// pack4 turns int8 vectors into the slab's 4 bits.
func (s *slab) pack4(p embed.Packed) raw {
	out := raw{scales: make([]float32, p.Len()), values: make([]byte, p.Len()*s.row)}
	for i := range p.Len() {
		row := p.Values[i*p.Dims : (i+1)*p.Dims]
		var most int
		for _, x := range row {
			most = max(most, abs8(x))
		}
		if most == 0 {
			most = 1
		}
		out.scales[i] = p.Scales[i] * float32(most) / 7
		dst := out.values[i*s.row : (i+1)*s.row]
		for j, x := range row {
			v := int(math.Round(float64(x) * 7 / float64(most)))
			nib := byte(max(-8, min(7, v))) & 0x0f // #nosec G115 -- within -8..7
			if j%2 == 0 {
				dst[j/2] = nib
			} else {
				dst[j/2] |= nib << 4
			}
		}
	}
	return out
}

func abs8(x int8) int {
	if x < 0 {
		return -int(x)
	}
	return int(x)
}

// add stores vectors and gives the number of the first; ok is false when the slab is full.
func (s *slab) add(r raw) (uint32, bool) {
	at := int(s.n % chunkSize)
	if at+r.len() > chunkSize {
		s.n += uint32(chunkSize - at) // #nosec G115 -- at most chunkSize; they would not fit: the next chunk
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
	if need := at + r.len(); need > len(ch.scales) {
		// A chunk grows as it fills, so that a small index stays small. What was taken from the old arrays stays
		// right: what was written is never written again.
		size := min(chunkSize, max(need, 2*len(ch.scales), 64))
		scales, values := make([]float32, size), make([]byte, size*s.row)
		copy(scales, ch.scales)
		copy(values, ch.values)
		ch.scales, ch.values = scales, values
	}
	copy(ch.scales[at:], r.scales)
	copy(ch.values[at*s.row:], r.values)
	first := s.n
	s.n += uint32(r.len()) // #nosec G115 -- at most chunkSize
	return first, true
}

// raw is n vectors from first, without copying them.
func (s *slab) raw(first uint32, n int) raw {
	ch, at := s.chunks[first/chunkSize], int(first%chunkSize)
	return raw{scales: ch.scales[at : at+n : at+n], values: ch.values[at*s.row : (at+n)*s.row : (at+n)*s.row]}
}

func (s *slab) vec(n uint32) ([]byte, float32) {
	ch, at := s.chunks[n/chunkSize], int(n%chunkSize)
	return ch.values[at*s.row : (at+1)*s.row], ch.scales[at]
}

// dot is the similarity of q to the vector n.
func (s *slab) dot(n uint32, q []float32) float32 {
	row, scale := s.vec(n)
	q = q[:s.dims]
	var a, b float32
	j := 0
	for _, x := range row[:s.dims/2] {
		a += q[j] * float32(lo(x))
		b += q[j+1] * float32(hi(x))
		j += 2
	}
	if s.dims%2 == 1 {
		a += q[j] * float32(lo(row[j/2]))
	}
	return (a + b) * scale
}

// float is the vector n, unpacked.
func (s *slab) float(n uint32) []float32 {
	row, scale := s.vec(n)
	v := make([]float32, s.dims)
	for j := range v {
		x := row[j/2]
		if j%2 == 0 {
			v[j] = float32(lo(x)) * scale
		} else {
			v[j] = float32(hi(x)) * scale
		}
	}
	return v
}

// packed is n vectors from first as int8, for those who read them.
func (s *slab) packed(first uint32, n int) embed.Packed {
	p := embed.Packed{Dims: s.dims, Scales: make([]float32, n), Values: make([]int8, n*s.dims)}
	for i := range n {
		row, scale := s.vec(first + uint32(i)) // #nosec G115 -- i < n, fewer than a chunk
		p.Scales[i] = scale
		for j := range s.dims {
			x := row[j/2]
			if j%2 == 0 {
				p.Values[i*s.dims+j] = lo(x)
			} else {
				p.Values[i*s.dims+j] = hi(x)
			}
		}
	}
	return p
}

// lo and hi are the two signed 4-bit values of a byte.
func lo(x byte) int8 { return int8(x<<4) >> 4 } // #nosec G115 -- the bits, read as two's complement
func hi(x byte) int8 { return int8(x) >> 4 }    // #nosec G115 -- the bits, read as two's complement
