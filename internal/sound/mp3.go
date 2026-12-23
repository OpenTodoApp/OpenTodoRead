// Package sound turns speech into text and text into speech with the services the owner set up: any server that speaks
// OpenAI's audio protocol, at a provider or on their own network. It also cuts an MP3 in pieces, as services take only
// so much at a time.
package sound

import (
	"bufio"
	"bytes"
	"errors"
	"io"
)

// Piece is a stretch of an MP3 file that plays by itself, with the seconds it starts at and lasts.
type Piece struct {
	Data   []byte
	At     float64
	Length float64
}

// Cutter cuts an MP3 file in pieces between two of its frames, where it is quietest, without decoding it.
type Cutter struct {
	r     *bufio.Reader
	left  []frame // read already, after the last cut
	at    float64
	ended bool
	begun bool
}

type frame struct {
	data   []byte
	length float64
	loud   int
}

// ErrNotMP3 says that a file has no MP3 sound in it.
var ErrNotMP3 = errors.New("not an MP3 file")

// quietIn is the last seconds of a piece in which the quietest place is looked for, and quietFor how many frames (about
// an eighth of a second) must be quiet together: a pause between words.
const (
	quietIn  = 12.0
	quietFor = 5
	// noise is how many bytes that are no sound are passed over (tags, a picture, a damaged part) before giving up.
	noise = 32 << 20
)

// NewCutter reads the file r, passing over the tags at its start.
func NewCutter(r io.Reader) *Cutter { return &Cutter{r: bufio.NewReaderSize(r, 64<<10)} }

// Next is the next piece, of most seconds at the most; io.EOF after the last one.
func (c *Cutter) Next(most float64) (*Piece, error) {
	frames, length := c.left, 0.0
	for _, f := range frames {
		length += f.length
	}
	for !c.ended && length < most {
		f, err := c.frame()
		if errors.Is(err, io.EOF) {
			c.ended = true
			break
		} else if err != nil {
			return nil, err
		}
		frames, length = append(frames, *f), length+f.length
	}
	if len(frames) == 0 {
		if c.at == 0 {
			return nil, ErrNotMP3
		}
		return nil, io.EOF
	}
	cut := len(frames)
	if length >= most {
		cut = quietest(frames, length, most)
	}
	p := &Piece{At: c.at}
	for _, f := range frames[:cut] {
		p.Data, p.Length = append(p.Data, f.data...), p.Length+f.length
	}
	c.at += p.Length
	c.left = append([]frame(nil), frames[cut:]...)
	return p, nil
}

// quietest is where to cut frames, which last length: in the middle of the quietest stretch near the end of most
// seconds.
func quietest(frames []frame, length, most float64) int {
	last := len(frames)
	for last > 1 && length > most {
		last--
		length -= frames[last].length
	}
	from := last
	for in := min(quietIn, most/3); from > 1 && in > 0; from-- {
		in -= frames[from-1].length
	}
	best, least := last, -1
	for i := from; i+quietFor <= last; i++ {
		sum := 0
		for _, f := range frames[i : i+quietFor] {
			sum += f.loud
		}
		if least < 0 || sum < least {
			best, least = i+quietFor/2, sum
		}
	}
	return best
}

var (
	bitrates = [2][15]int{ // of Layer III, in kbit/s: MPEG 1, then 2 and 2.5
		{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320},
		{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
	}
	rates = [3]int{44100, 48000, 32000}
)

// frame reads the next frame, passing over what is not one.
func (c *Cutter) frame() (*frame, error) {
	for skipped := 0; skipped < noise; {
		head, err := c.r.Peek(10)
		if len(head) < 4 {
			if err == nil || errors.Is(err, io.EOF) {
				err = io.EOF
			}
			return nil, err
		}
		if len(head) == 10 && string(head[:3]) == "ID3" {
			size := int(head[6]&0x7f)<<21 | int(head[7]&0x7f)<<14 | int(head[8]&0x7f)<<7 | int(head[9]&0x7f)
			n, err := c.r.Discard(size + 10)
			skipped += n
			if err != nil {
				return nil, err
			}
			continue
		}
		h, ok := header(head)
		if !ok {
			_, _ = c.r.Discard(1)
			skipped++
			continue
		}
		data := make([]byte, h.size)
		if _, err := io.ReadFull(c.r, data); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				err = io.EOF // the file was cut short: its last frame is left out
			}
			return nil, err
		}
		// Two bytes that look like a frame's start inside something else: the next one is not where it should be.
		if next, _ := c.r.Peek(4); len(next) == 4 && string(next[:3]) != "TAG" && string(next[:3]) != "ID3" && string(next) != "APET" {
			if _, ok := header(next); !ok {
				skipped += h.size
				continue
			}
		}
		// The first frame may hold no sound but how long the whole file is, which is not true of a piece.
		first := !c.begun
		c.begun = true
		if about := data[:min(len(data), 64)]; first && (bytes.Contains(about, []byte("Xing")) || bytes.Contains(about, []byte("Info")) || bytes.Contains(about, []byte("VBRI"))) {
			continue
		}
		return &frame{data: data, length: h.length, loud: h.loudness(data)}, nil
	}
	return nil, ErrNotMP3
}

type head struct {
	size, channels int
	length         float64
	first, crc     bool // MPEG 1, and whether a checksum follows the header
}

func header(b []byte) (h head, ok bool) {
	version, layer := b[1]>>3&3, b[1]>>1&3
	rate, bits := b[2]>>2&3, b[2]>>4
	if b[0] != 0xff || b[1]>>5 != 7 || version == 1 || layer != 1 || rate == 3 || bits == 0 || bits == 15 {
		return h, false
	}
	h.first, h.crc, h.channels = version == 3, b[1]&1 == 0, 2
	if b[3]>>6 == 3 {
		h.channels = 1
	}
	table, samples, hertz := 1, 576, rates[rate]
	switch version {
	case 3:
		table, samples = 0, 1152
	case 2:
		hertz /= 2
	case 0:
		hertz /= 4
	}
	h.size = samples/8*bitrates[table][bits]*1000/hertz + int(b[2]>>1&1)
	h.length = float64(samples) / float64(hertz)
	return h, true
}

// loudness is how loud a frame is, on the scale of its own numbers: the gain each part of it is played at.
func (h head) loudness(data []byte) int {
	at := 32
	if h.crc {
		at += 16
	}
	parts, each := h.channels, 63
	switch {
	case h.first && h.channels == 1:
		at, parts, each = at+9+5+4, 2, 59
	case h.first:
		at, parts, each = at+9+3+8, 4, 59
	default:
		at += 8 + h.channels
	}
	loud := 0
	for i := range parts {
		p := at + i*each
		if bitsAt(data, p, 12) > 0 { // a part with nothing in it is silence, whatever its gain
			loud += bitsAt(data, p+21, 8)
		}
	}
	return loud
}

func bitsAt(data []byte, at, n int) int {
	v := 0
	for i := at; i < at+n; i++ {
		if i/8 >= len(data) {
			return 0
		}
		v = v<<1 | int(data[i/8]>>(7-i%8)&1)
	}
	return v
}
