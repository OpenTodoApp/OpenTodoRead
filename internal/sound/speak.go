package sound

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"unicode/utf16"
)

// Speaker says a text.
type Speaker struct {
	Service
	HTTP *http.Client
}

// Say gives a text said by the service's voice, as MP3.
func (s *Speaker) Say(ctx context.Context, text string) ([]byte, error) {
	body, err := json.Marshal(map[string]string{"model": s.Model, "voice": s.Voice, "input": text, "response_format": "mp3"})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL+"/audio/speech", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	raw, err := send(s.HTTP, req, s.Key, 64<<20)
	if err != nil {
		return nil, err
	}
	p, err := NewCutter(bytes.NewReader(raw)).Next(math.Inf(1))
	if errors.Is(err, ErrNotMP3) {
		return nil, errors.New("the service answered with something that is not MP3")
	} else if err != nil {
		return nil, err
	}
	return p.Data, nil
}

// Passage is a piece of a text to say at once: whole paragraphs, or a part of a long one. Starts are where its paragraphs
// start in the whole text, and Offsets where in the passage; both in characters as browsers count them (UTF-16).
type Passage struct {
	Text            string
	Starts, Offsets []int
	Size            int // of the text, counted the same
}

// Services take up to 4,096 characters. Shorter passages lose less when one fails, and keep the times close to the truth;
// too short, each paragraph would start as a new talk does.
const (
	passageMost = 1500
	passageGood = 400
)

// Passages cuts a plain text, one paragraph a line, in what is said at once.
func Passages(text string) []Passage {
	var out []Passage
	place := 0
	add := func(t string, size int) {
		last := len(out) - 1
		if last >= 0 && length(out[last].Text) < passageGood && length(out[last].Text)+size < passageMost {
			p := &out[last]
			p.Text += "\n"
			p.Starts, p.Offsets = append(p.Starts, place), append(p.Offsets, length(p.Text))
			p.Text += t
			p.Size = length(p.Text)
			return
		}
		out = append(out, Passage{Text: t, Starts: []int{place}, Offsets: []int{0}, Size: size})
	}
	for _, line := range strings.Split(text, "\n") {
		size := length(line)
		if size <= passageMost {
			if line != "" {
				add(line, size)
			}
			place += size + 1
			continue
		}
		for _, part := range parts(line) {
			n := length(part)
			add(part, n)
			place += n
		}
		place++
	}
	return out
}

func length(s string) int { return len(utf16.Encode([]rune(s))) }

// parts cuts a long paragraph between sentences, and a sentence too long between words; joined again they are the paragraph.
func parts(line string) []string {
	var out []string
	now := ""
	for _, sentence := range sentences(line) {
		for _, piece := range short(sentence) {
			if now != "" && length(now)+length(piece) > passageMost {
				out, now = append(out, now), ""
			}
			now += piece
		}
	}
	return append(out, now)
}

func short(sentence string) []string {
	var out []string
	for r := []rune(sentence); len(r) > 0; {
		n := min(len(r), passageMost/2) // a character may count as two
		if n < len(r) {
			if at := strings.LastIndexByte(string(r[:n]), ' '); at > 0 {
				n = len([]rune(string(r[:n])[:at+1]))
			}
		}
		out, r = append(out, string(r[:n])), r[n:]
	}
	return out
}

// Length is how long an MP3 lasts, in seconds.
func Length(mp3 []byte) float64 {
	p, err := NewCutter(bytes.NewReader(mp3)).Next(math.Inf(1))
	if err != nil {
		return 0
	}
	return p.Length
}

// Join makes one MP3 of several, with a first frame that says how long it is and where each hundredth of it starts, so
// that a player goes to the right second.
func Join(pieces [][]byte) ([]byte, error) {
	c := NewCutter(io.MultiReader(readers(pieces)...))
	whole, err := c.Next(math.Inf(1))
	if err != nil {
		return nil, err
	}
	h, _ := header(whole.Data)
	info := h.infoFrame(whole.Data)
	total := len(info) + len(whole.Data)
	var starts [100]int
	at, frames := 0, 0
	var ends []int
	for at < len(whole.Data) {
		f, ok := header(whole.Data[at:])
		if !ok {
			return nil, ErrNotMP3
		}
		at += f.size
		frames++
		ends = append(ends, at)
	}
	for i := 1; i < 100; i++ {
		if n := i * frames / 100; n > 0 {
			starts[i] = len(info) + ends[n-1]
		}
	}
	toc := info[h.sideInfo():]
	copy(toc, "Xing")
	binary.BigEndian.PutUint32(toc[4:], 7)              // frames, bytes and the table follow
	binary.BigEndian.PutUint32(toc[8:], uint32(frames)) // #nosec G115 -- fewer than the bytes
	binary.BigEndian.PutUint32(toc[12:], uint32(total)) // #nosec G115 -- held in memory, far under 4 GiB
	for i, s := range starts {
		toc[16+i] = byte(min(255, s*256/total)) // #nosec G115 -- from 0 to 255
	}
	return append(info, whole.Data...), nil
}

func readers(pieces [][]byte) []io.Reader {
	var out []io.Reader
	for _, p := range pieces {
		out = append(out, bytes.NewReader(p))
	}
	return out
}

// sideInfo is where a frame's own data starts, after its header and what describes it, when it has no checksum.
func (h head) sideInfo() int {
	switch {
	case h.first && h.channels == 1, !h.first && h.channels == 2:
		return 4 + 17
	case h.first:
		return 4 + 32
	}
	return 4 + 9
}

// infoFrame is an empty frame of the same kind as the first of data, large enough for the table of Join.
func (h head) infoFrame(data []byte) []byte {
	f := []byte{data[0], data[1] | 1, data[2] &^ 2, data[3]}
	for bits := byte(1); bits < 15; bits++ {
		f[2] = bits<<4 | f[2]&0x0f
		if n, _ := header(f); n.size >= h.sideInfo()+16+100 {
			return append(f, make([]byte, n.size-4)...)
		}
	}
	return f
}
