package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestMemoryOrdersItself(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	ids := map[string]any{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		ids[it.(map[string]any)["title"].(string)] = it.(map[string]any)["id"]
	}
	keep := func(title, category string) string {
		k := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": ids[title], "category": category})["kept"].(map[string]any)
		return fmt.Sprint(k["id"])
	}
	first := keep("Startup 0 raises funding round", "Soldi/Startup")
	second := keep("Startup 1 raises funding round", "")
	sqlite := keep("Why SQLite is enough", "")
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}

	// Without an AI: what is close to something placed goes beside it, marked as placed by a rule; the rest waits.
	if n, err := s.memoryPass(t.Context()); n != 1 || err != nil {
		t.Fatalf("placed %d %v", n, err)
	}
	if k := b.must(200, "GET", "/api/v1/memory/"+second, nil)["kept"].(map[string]any); k["category"] != "Soldi/Startup" || k["placedBy"] != "rule" {
		t.Fatalf("second %v %v", k["category"], k["placedBy"])
	}
	if k := b.must(200, "GET", "/api/v1/memory/"+sqlite, nil)["kept"].(map[string]any); k["category"] != "" {
		t.Fatalf("sqlite placed without an AI: %v", k["category"])
	}
	if n, _ := s.memoryPass(t.Context()); n != 0 {
		t.Fatalf("tried twice: %d", n)
	}

	// Related: the kept things closest to one, and the new articles that follow it up; the list and the five say so.
	rel := b.must(200, "GET", "/api/v1/memory/"+first+"/related", nil)
	related, echoes := rel["related"].([]any), rel["echoes"].([]any)
	if len(related) != 1 || fmt.Sprint(related[0].(map[string]any)["id"]) != second || len(echoes) == 0 {
		t.Fatalf("related %v", rel)
	}
	for _, e := range echoes {
		if title := e.(map[string]any)["item"].(map[string]any)["title"].(string); !strings.HasPrefix(title, "Startup") || strings.HasPrefix(title, "Startup 0 ") || strings.HasPrefix(title, "Startup 1 ") {
			t.Fatalf("echo %q", title)
		}
	}
	if r := b.must(200, "GET", "/api/v1/memory/"+sqlite+"/related", nil); len(r["related"].([]any)) != 0 || len(r["echoes"].([]any)) != 0 {
		t.Fatalf("sqlite related %v", r)
	}
	b.must(404, "GET", "/api/v1/memory/999999/related", nil)
	all := b.must(200, "GET", "/api/v1/memory/echoes", nil)["echoes"].([]any)
	seen := map[string]bool{} // the same articles echo both funding rounds, and are listed once
	for _, e := range all {
		id := fmt.Sprint(e.(map[string]any)["item"].(map[string]any)["id"])
		if seen[id] {
			t.Fatalf("echoes twice %v", all)
		}
		seen[id] = true
	}
	for _, e := range echoes {
		if !seen[fmt.Sprint(e.(map[string]any)["item"].(map[string]any)["id"])] {
			t.Fatalf("echoes %v miss %v", all, e)
		}
	}
	echoed := all[0].(map[string]any)["item"].(map[string]any)
	if it := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", echoed["id"]), nil)["item"].(map[string]any); it["echo"] == nil {
		t.Fatalf("item without its echo: %v", it)
	}
	picks := b.must(200, "GET", "/api/v1/today?lang=it", nil)["picks"].([]any)
	if why := picks[0].(map[string]any)["why"].(string); !strings.HasPrefix(why, "Riprende «Startup") {
		t.Fatalf("why %q", why)
	}

	// With an AI, ordering now places what is left, where the AI says.
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	out := b.must(200, "POST", "/api/v1/memory/order", nil)
	if out["placed"] != 1.0 || out["unplaced"] != 0.0 {
		t.Fatalf("order %v", out)
	}
	if k := b.must(200, "GET", "/api/v1/memory/"+sqlite, nil)["kept"].(map[string]any); k["category"] != "Tecnologia/Database" || k["placedBy"] != "ai" {
		t.Fatalf("sqlite %v %v", k["category"], k["placedBy"])
	}

	// An agent orders, relates and reads the echoes through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "order_memory", nil); failed || out["unplaced"] != 0.0 {
		t.Fatalf("order_memory %v", out)
	}
	if out, failed := tool(t, agent, "related_kept", map[string]any{"id": json.Number(first)}); failed || len(out["related"].([]any)) != 1 {
		t.Fatalf("related_kept %v", out)
	}
	if out, failed := tool(t, agent, "memory_echoes", nil); failed || len(out["echoes"].([]any)) != 3 {
		t.Fatalf("memory_echoes %v", out)
	}
}

func TestBestFoundKeepsOnlyWhatItAnswers(t *testing.T) {
	all := make([]found, 5000)
	for i := range all {
		all[i] = found{item: int64(i), score: float32(i%1000) / 1000}
	}
	got := bestFound(all)
	if want := []found{{4999, 0.999}, {3999, 0.999}, {2999, 0.999}}; !slices.Equal(got, want) {
		t.Fatalf("bestFound %v, want %v", got, want)
	}
	if cap(got) > 2*echoEach {
		t.Fatalf("bestFound holds room for %d articles, for %d", cap(got), len(got))
	}
	all[0] = found{item: -1} // the caller uses all again for the next kept article
	if got[0].item != 4999 {
		t.Fatal("bestFound answers a part of what it was given")
	}
	if got := bestFound(all[:0]); len(got) != 0 {
		t.Fatalf("bestFound of nothing %v", got)
	}
}
