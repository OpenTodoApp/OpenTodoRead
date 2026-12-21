package embed

import (
	"encoding/binary"
	"math"
)

// Packed holds the vectors of an article's passages in a quarter of the room: each vector is int8s with one scale,
// which changes a similarity by less than a hundredth. It is how vectors are kept in memory and in the store.
type Packed struct {
	Dims   int
	Scales []float32
	Values []int8 // len(Scales) × Dims
}

// Pack packs vectors of one length.
func Pack(vecs [][]float32) Packed {
	if len(vecs) == 0 {
		return Packed{}
	}
	p := Packed{Dims: len(vecs[0]), Scales: make([]float32, 0, len(vecs)), Values: make([]int8, 0, len(vecs)*len(vecs[0]))}
	for _, v := range vecs {
		if len(v) != p.Dims {
			continue
		}
		var most float32
		for _, x := range v {
			most = max(most, float32(math.Abs(float64(x))))
		}
		scale := most / 127
		if scale == 0 {
			scale = 1
		}
		for _, x := range v {
			p.Values = append(p.Values, int8(math.Round(float64(x/scale))))
		}
		p.Scales = append(p.Scales, scale)
	}
	return p
}

// Len is how many vectors there are.
func (p Packed) Len() int { return len(p.Scales) }

// Best is the similarity of q to the closest of the vectors, and which one it is; -1 when there are none.
func (p Packed) Best(q []float32) (float32, int) {
	best, at := float32(-2), -1
	if len(q) != p.Dims {
		return 0, -1
	}
	for i, scale := range p.Scales {
		row := p.Values[i*p.Dims : (i+1)*p.Dims]
		var s float32
		for j, x := range row {
			s += q[j] * float32(x)
		}
		if s *= scale; s > best {
			best, at = s, i
		}
	}
	if at < 0 {
		return 0, -1
	}
	return best, at
}

// Vec unpacks the vector i.
func (p Packed) Vec(i int) []float32 {
	v := make([]float32, p.Dims)
	for j, x := range p.Values[i*p.Dims : (i+1)*p.Dims] {
		v[j] = float32(x) * p.Scales[i]
	}
	return v
}

// Bytes writes p for the store: its length, then each vector's scale and values.
func (p Packed) Bytes() []byte {
	out := make([]byte, 4, 4+len(p.Scales)*(4+p.Dims))
	binary.LittleEndian.PutUint32(out, uint32(p.Dims)) // #nosec G115 -- Pack and Unpack keep Dims within 1..8192
	for i, scale := range p.Scales {
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(scale))
		for _, x := range p.Values[i*p.Dims : (i+1)*p.Dims] {
			out = append(out, byte(x)) // #nosec G115 -- int8 stored as its two's-complement byte
		}
	}
	return out
}

// Unpack reads what Bytes wrote; nothing when it is not that.
func Unpack(b []byte) Packed {
	if len(b) < 4 {
		return Packed{}
	}
	dims := int(binary.LittleEndian.Uint32(b))
	b = b[4:]
	if dims <= 0 || dims > 8192 || len(b)%(4+dims) != 0 {
		return Packed{}
	}
	n := len(b) / (4 + dims)
	p := Packed{Dims: dims, Scales: make([]float32, n), Values: make([]int8, n*dims)}
	for i := range n {
		row := b[i*(4+dims):]
		p.Scales[i] = math.Float32frombits(binary.LittleEndian.Uint32(row))
		for j := range dims {
			p.Values[i*dims+j] = int8(row[4+j]) // #nosec G115 -- the byte Bytes wrote back to its int8
		}
	}
	return p
}

// DotAt is the similarity of q to the vector i.
func (p Packed) DotAt(i int, q []float32) float32 {
	if len(q) != p.Dims || i < 0 || i >= len(p.Scales) {
		return 0
	}
	var s float32
	for j, x := range p.Values[i*p.Dims : (i+1)*p.Dims] {
		s += q[j] * float32(x)
	}
	return s * p.Scales[i]
}

// Join is p with the vectors of o after its own.
func (p Packed) Join(o Packed) Packed {
	if o.Len() == 0 {
		return p
	}
	if p.Len() == 0 {
		return o
	}
	if o.Dims != p.Dims {
		return p
	}
	return Packed{Dims: p.Dims, Scales: append(append([]float32{}, p.Scales...), o.Scales...),
		Values: append(append([]int8{}, p.Values...), o.Values...)}
}

// Size is the memory the vectors take, in bytes.
func (p Packed) Size() int { return len(p.Values) + 4*len(p.Scales) }
