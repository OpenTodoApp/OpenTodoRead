package embed

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// The built-in model splits and embeds texts as the reference implementation does (sentence-transformers), within
// what quantising to int8 costs.
func TestBuiltinMatchesTheReference(t *testing.T) {
	raw, err := os.ReadFile("model/testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden []struct {
		Text string
		IDs  []int32
		Vec  []float32
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	m, err := loadModel()
	if err != nil {
		t.Fatal(err)
	}
	vecs, err := Builtin{}.Embed(t.Context(), func() (out []string) {
		for _, g := range golden {
			out = append(out, g.Text)
		}
		return out
	}())
	if err != nil {
		t.Fatal(err)
	}
	for i, g := range golden {
		if ids := m.ids(g.Text); !slices.Equal(ids, g.IDs) {
			t.Errorf("%.40q: pieces %v, want %v", g.Text, ids, g.IDs)
		}
		if len(g.IDs) == 0 {
			continue
		}
		if d := Dot(vecs[i], normal(g.Vec)); d < 0.999 {
			t.Errorf("%.40q: %.4f like the reference", g.Text, d)
		}
	}
}

func TestBuiltinMeansAcrossLanguages(t *testing.T) {
	v, _ := Builtin{}.Embed(t.Context(), []string{
		"Electric car sales are growing in Europe",
		"Le vendite di auto elettriche crescono in Europa",
		"Hunters remove pythons from the Everglades",
	})
	if same, other := Dot(v[0], v[1]), Dot(v[0], v[2]); same < 0.6 || other > same-0.2 {
		t.Fatalf("same news in two languages %.2f, other news %.2f", same, other)
	}
}

func BenchmarkBuiltin(b *testing.B) {
	text := "Il ritorno del lupo sulle Alpi preoccupa gli allevatori di montagna, che chiedono recinzioni e indennizzi. "
	for len(text) < 2000 {
		text += text
	}
	_, _ = loadModel()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		_, _ = Builtin{}.Embed(b.Context(), []string{text})
	}
}
