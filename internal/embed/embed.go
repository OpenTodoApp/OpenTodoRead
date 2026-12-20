// Package embed turns articles into vectors, so that articles that say the same thing can be found together. Words
// makes them from the words of a text, with no model and no network; Remote asks the embedding model the owner
// configured, over the OpenAI protocol that OpenAI, Gemini, Ollama and most servers speak.
package embed

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Embedder makes one vector per text, of length 1.
type Embedder interface {
	// Name says which space the vectors are in: vectors of two names are never compared.
	Name() string
	Embed(ctx context.Context, texts []string) ([][]float32, error)
	// Threshold is how similar two vectors must be for their articles to be called similar.
	Threshold() float32
	// Same is how similar two vectors must be for their articles to be on the same news.
	Same() float32
}

// Words is the embedder that needs nothing: it hashes the words and pairs of words of a text into Dims dimensions.
type Words struct{}

// Dims is the length of a Words vector.
const Dims = 512

func (Words) Name() string       { return "words-1" }
func (Words) Threshold() float32 { return 0.25 }
func (Words) Same() float32      { return 0.45 }

func (Words) Embed(_ context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, len(texts))
	for i, t := range texts {
		out[i] = wordsVector(t)
	}
	return out, nil
}

func wordsVector(text string) []float32 {
	counts := map[string]int{}
	ws := words.Content(text)
	for i, w := range ws {
		counts[w]++
		if i > 0 {
			counts[ws[i-1]+" "+w]++
		}
	}
	v := make([]float32, Dims)
	for term, n := range counts {
		h := fnv.New32a()
		_, _ = h.Write([]byte(term))
		sum := h.Sum32()
		weight := float32(1 + math.Log(float64(n)))
		if strings.Contains(term, " ") {
			weight /= 2 // a pair says less than a word on its own
		}
		// The top bit picks the sign, so that two terms in one dimension cancel out on average instead of adding up.
		if sum&(1<<31) != 0 {
			weight = -weight
		}
		v[sum%Dims] += weight
	}
	return normal(v)
}

// Config is an embedding model: its address, model and key.
type Config struct {
	URL, Model, Key string
}

// ErrConfig says that the configuration is not complete.
var ErrConfig = errors.New("embedding config")

// Remote asks a model for vectors.
type Remote struct {
	Config
	HTTP *http.Client
}

// NewRemote checks c and makes its embedder.
func NewRemote(c Config, h *http.Client) (*Remote, error) {
	c.URL, c.Model = strings.TrimRight(strings.TrimSpace(c.URL), "/"), strings.TrimSpace(c.Model)
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || c.Model == "" || len(c.Model) > 200 {
		return nil, ErrConfig
	}
	return &Remote{Config: c, HTTP: h}, nil
}

func (r *Remote) Name() string       { return "remote:" + r.Model }
func (r *Remote) Threshold() float32 { return 0.5 }
func (r *Remote) Same() float32      { return 0.8 }

func (r *Remote) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{"model": r.Model, "input": texts})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.URL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if r.Key != "" {
		req.Header.Set("Authorization", "Bearer "+r.Key)
	}
	resp, err := r.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the embedding model answered %d", resp.StatusCode)
	}
	var out struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Data) != len(texts) {
		return nil, errors.New("the embedding model answered something unreadable")
	}
	vecs := make([][]float32, len(texts))
	dims := len(out.Data[0].Embedding)
	for _, d := range out.Data {
		if d.Index < 0 || d.Index >= len(texts) || vecs[d.Index] != nil || len(d.Embedding) != dims || dims == 0 || dims > 8192 {
			return nil, errors.New("the embedding model answered something unreadable")
		}
		vecs[d.Index] = normal(d.Embedding)
	}
	return vecs, nil
}

func normal(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	n := float32(1 / math.Sqrt(sum))
	for i := range v {
		v[i] *= n
	}
	return v
}

// Dot is the similarity of two vectors of length 1: 1 for the same direction, 0 for nothing in common.
func Dot(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var s float32
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// Encode writes v as little-endian float32s.
func Encode(v []float32) []byte {
	out := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(x))
	}
	return out
}

// Decode reads what Encode wrote.
func Decode(b []byte) []float32 {
	v := make([]float32, len(b)/4)
	for i := range v {
		v[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:]))
	}
	return v
}
