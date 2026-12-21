package server

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

func TestSimilar(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, calls, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	ids := map[string]any{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		ids[it.(map[string]any)["title"].(string)] = it.(map[string]any)["id"]
	}
	similar := func(title string) []string {
		var out []string
		for _, it := range b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v/similar", ids[title]), nil)["items"].([]any) {
			out = append(out, it.(map[string]any)["title"].(string))
		}
		return out
	}
	check := func(when string) {
		t.Helper()
		got := similar("Startup 0 raises funding round")
		if len(got) != 5 || strings.Contains(strings.Join(got, "|"), "SQLite") || strings.Contains(strings.Join(got, "|"), "Startup 0 ") {
			t.Fatalf("%s: similar to a funding round %v", when, got)
		}
		if got := similar("Why SQLite is enough"); len(got) != 0 {
			t.Fatalf("%s: similar to SQLite %v", when, got)
		}
	}

	// Without any AI the server makes the vectors itself, and asks no one.
	if n, err := s.vectorPass(t.Context()); n != 7 || err != nil {
		t.Fatalf("vectors: %d %v", n, err)
	}
	if n, _ := s.vectorPass(t.Context()); n != 0 {
		t.Fatalf("made twice: %d", n)
	}
	check("words")
	b.must(404, "GET", "/api/v1/items/999999/similar", nil)

	// An embedding model redoes them, on the chat provider's address and key.
	cfg := b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test", "embedModel": "nomic"})
	if cfg["embed"] != "nomic" {
		t.Fatalf("config %v", cfg)
	}
	if n, err := s.vectorPass(t.Context()); n != 7 || err != nil || calls.Load() != 0 {
		t.Fatalf("vectors of the model: %d %v, %d chat calls", n, err, calls.Load())
	}
	check("model")

	// Anthropic has no embedding model: one needs an address of its own.
	b.must(400, "PUT", "/api/v1/ai", map[string]any{"provider": "anthropic", "model": "claude-opus-5-5", "key": "k", "embedModel": "nomic"})

	// Agents ask too.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, isErr := tool(t, agent, "similar_articles", map[string]any{"id": ids["Startup 1 raises funding round"]}); isErr || len(got["articles"].([]any)) != 5 {
		t.Fatalf("similar_articles %v", got)
	}
	if _, isErr := tool(t, agent, "similar_articles", map[string]any{"id": 999999}); !isErr {
		t.Fatal("an unknown article was found")
	}

}

func TestFuse(t *testing.T) {
	a, b, c, d := store.Item{ID: 1}, store.Item{ID: 2}, store.Item{ID: 3}, store.Item{ID: 4}
	// a is second in both lists, so it beats what is first in one only.
	got := fuse(3, []store.Item{b, a, d}, []store.Item{c, a})
	if len(got) != 3 || got[0].ID != 1 || got[1].ID != 2 || got[2].ID != 3 {
		t.Fatalf("fused %v", got)
	}
	if len(fuse(3, nil, nil)) != 0 {
		t.Fatal("fused nothing into something")
	}
}

func TestTheSearchGraphIsSavedAndUsedAgain(t *testing.T) {
	defer func(from int) { vindex.GraphFrom = from }(vindex.GraphFrom)
	vindex.GraphFrom = 1
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	if n, err := s.vectorPass(t.Context()); n == 0 || err != nil {
		t.Fatalf("vectors: %d %v", n, err)
	}
	index := s.vecs.index.(*vindex.Memory)
	index.Tidy()
	index.Wait()
	path := s.graphFile(s.vecs.model)
	for range 200 { // saved by the rebuild, a moment after it is in place
		if _, err := os.Stat(path); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("not saved: %v", err)
	}

	// The next start reads the vectors from the store and the graph from the file: no build.
	s.vecs.model = ""
	if err := s.loadVectors(t.Context(), s.embedder(t.Context()).Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, _, graph := s.vecs.index.(*vindex.Memory).Stats(); !graph {
		t.Fatal("the saved graph was not used")
	}
}
