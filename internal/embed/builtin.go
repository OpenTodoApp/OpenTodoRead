package embed

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	_ "embed" // the built-in model
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The built-in model is sentence-transformers/static-similarity-mrl-multilingual-v1 (Apache-2.0), made smaller by
// scripts/model/build.py: a vector for each word piece of a 105,879-piece vocabulary in 50 languages, of which a text's
// vector is the mean. It needs no network, no GPU and no native library, and makes thousands of vectors a second on
// one modest core. Texts in Italian and English that say the same thing get close vectors. model/about.json says
// where it comes from.
//
//go:embed model/multilingual.bin.gz
var builtinModel []byte

// Builtin is the embedder Read carries inside it: semantic and multilingual, and always there.
type Builtin struct{}

// BuiltinName is the name of the vectors the built-in model makes.
const BuiltinName = "builtin:multilingual-256"

func (Builtin) Name() string { return BuiltinName }

// Threshold and Same were measured on the retrieval evaluation's articles (internal/server/testdata/retrieval): nine
// pairs of articles in ten on unrelated subjects stay below 0.32, and none above 0.57.
func (Builtin) Threshold() float32 { return 0.55 }
func (Builtin) Same() float32      { return 0.75 }

func (Builtin) Embed(_ context.Context, texts []string) ([][]float32, error) {
	m, err := loadModel()
	if err != nil {
		return nil, err
	}
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = m.embed(t)
	}
	return out, nil
}

// staticModel is the model, read from builtinModel once.
type staticModel struct {
	dims    int
	pieces  map[string]int32
	unknown int32
	scale   []float32
	weights []int8 // len(pieces) × dims
}

var loadModel = sync.OnceValues(func() (*staticModel, error) {
	m, err := readModel(builtinModel)
	if err != nil {
		return nil, fmt.Errorf("the built-in model: %w", err)
	}
	return m, nil
})

func readModel(gz []byte) (*staticModel, error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(zr)
	magic := make([]byte, 6)
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != "OTRM1\n" {
		return nil, errors.New("not a model")
	}
	var head struct{ Vocab, Dims uint32 }
	if err := binary.Read(r, binary.LittleEndian, &head); err != nil {
		return nil, err
	}
	if head.Vocab == 0 || head.Vocab > 1<<20 || head.Dims == 0 || head.Dims > 4096 {
		return nil, errors.New("not a model")
	}
	m := &staticModel{dims: int(head.Dims), pieces: make(map[string]int32, head.Vocab), unknown: -1}
	for i := range int32(head.Vocab) {
		var n uint16
		if err := binary.Read(r, binary.LittleEndian, &n); err != nil {
			return nil, err
		}
		b := make([]byte, n)
		if _, err := io.ReadFull(r, b); err != nil {
			return nil, err
		}
		m.pieces[string(b)] = i
	}
	if u, ok := m.pieces["[UNK]"]; ok {
		m.unknown = u
	}
	m.scale = make([]float32, head.Vocab)
	if err := binary.Read(r, binary.LittleEndian, m.scale); err != nil {
		return nil, err
	}
	m.weights = make([]int8, int(head.Vocab)*m.dims)
	if err := binary.Read(r, binary.LittleEndian, m.weights); err != nil {
		return nil, err
	}
	return m, nil
}

// embed is the mean of the vectors of the text's pieces, of length 1; nothing for a text with no pieces.
func (m *staticModel) embed(text string) []float32 {
	sum := make([]float32, m.dims)
	n := 0
	m.eachPiece(text, func(id int32) {
		row := m.weights[int(id)*m.dims : int(id+1)*m.dims]
		s := m.scale[id]
		for j, w := range row {
			sum[j] += float32(w) * s
		}
		n++
	})
	if n == 0 {
		return sum
	}
	return normal(sum)
}

// pieces lists the ids of the word pieces of text, as the model's tokenizer (BERT, uncased, WordPiece) splits it.
func (m *staticModel) ids(text string) []int32 {
	var out []int32
	m.eachPiece(text, func(id int32) { out = append(out, id) })
	return out
}

func (m *staticModel) eachPiece(text string, each func(int32)) {
	for _, w := range bertWords(text) {
		m.wordPieces(w, each)
	}
}

// wordPieces splits one word into the longest pieces of the vocabulary, left to right; a word that cannot be split
// is unknown as a whole.
func (m *staticModel) wordPieces(word string, each func(int32)) {
	runes := []rune(word)
	if len(runes) > 100 {
		if m.unknown >= 0 {
			each(m.unknown)
		}
		return
	}
	var ids []int32
	for start := 0; start < len(runes); {
		end := len(runes)
		found := int32(-1)
		for ; end > start; end-- {
			piece := string(runes[start:end])
			if start > 0 {
				piece = "##" + piece
			}
			if id, ok := m.pieces[piece]; ok {
				found = id
				break
			}
		}
		if found < 0 {
			if m.unknown >= 0 {
				each(m.unknown)
			}
			return
		}
		ids = append(ids, found)
		start = end
	}
	for _, id := range ids {
		each(id)
	}
}

// bertWords normalises text as BERT's uncased tokenizer does (control characters out, lower case, no accents, each
// CJK character and each punctuation mark a word of its own) and splits it into words.
func bertWords(text string) []string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case r == 0 || r == 0xfffd || isControl(r):
			continue
		case unicode.IsSpace(r):
			b.WriteByte(' ')
		case isCJK(r):
			b.WriteByte(' ')
			b.WriteRune(r)
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}
	lower := strings.ToLower(b.String())
	var plain strings.Builder
	for _, r := range norm.NFD.String(lower) {
		if !unicode.Is(unicode.Mn, r) {
			plain.WriteRune(r)
		}
	}
	var words []string
	for _, field := range strings.Fields(plain.String()) {
		start := 0
		for i, r := range field {
			if isPunct(r) {
				if i > start {
					words = append(words, field[start:i])
				}
				words = append(words, string(r))
				start = i + len(string(r))
			}
		}
		if start < len(field) {
			words = append(words, field[start:])
		}
	}
	return words
}

func isControl(r rune) bool {
	if r == '\t' || r == '\n' || r == '\r' {
		return false
	}
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Co, unicode.Cs)
}

func isPunct(r rune) bool {
	if (r >= 33 && r <= 47) || (r >= 58 && r <= 64) || (r >= 91 && r <= 96) || (r >= 123 && r <= 126) {
		return true
	}
	return unicode.IsPunct(r)
}

func isCJK(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) || (r >= 0x20000 && r <= 0x2A6DF) ||
		(r >= 0x2A700 && r <= 0x2B73F) || (r >= 0x2B740 && r <= 0x2B81F) || (r >= 0x2B820 && r <= 0x2CEAF) ||
		(r >= 0xF900 && r <= 0xFAFF) || (r >= 0x2F800 && r <= 0x2FA1F)
}

