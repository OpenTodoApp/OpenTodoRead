package server

import (
	"fmt"
	"testing"
)

func TestTagger(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, calls, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})

	// With a model but tagging off, nothing is read.
	b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	if n, err := s.tagPass(t.Context()); n != 0 || err != nil || calls.Load() != 0 {
		t.Fatalf("tagging off: %d %v %d calls", n, err, calls.Load())
	}

	// Turned on, the seven articles are read in one batch, and only once.
	if cfg := b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "tag": true}); cfg["tag"] != true {
		t.Fatalf("config %v", cfg)
	}
	if n, err := s.tagPass(t.Context()); n != 7 || err != nil || calls.Load() != 1 {
		t.Fatalf("tagging: %d %v %d calls", n, err, calls.Load())
	}
	if n, _ := s.tagPass(t.Context()); n != 0 || calls.Load() != 1 {
		t.Fatalf("tagged twice: %d", n)
	}

	// What is talked about: a topic of every article; SQLite, in one article only, is not listed.
	top := b.must(200, "GET", "/api/v1/entities", nil)["entities"].([]any)
	if len(top) != 1 || top[0].(map[string]any)["name"] != "databases" || top[0].(map[string]any)["count"] != float64(7) {
		t.Fatalf("entities %v", top)
	}
	b.must(400, "GET", "/api/v1/entities?kind=planet", nil)

	// The article on SQLite is about SQLite, once, and not about a person it does not name.
	var sqlite map[string]any
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		if it.(map[string]any)["title"] == "Why SQLite is enough" {
			sqlite = it.(map[string]any)
		}
	}
	item := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", sqlite["id"]), nil)["item"].(map[string]any)
	about := item["entities"].([]any)
	if len(about) != 2 || about[0].(map[string]any)["name"] != "SQLite" || about[0].(map[string]any)["kind"] != "org" {
		t.Fatalf("about %v", about)
	}
	org := about[0].(map[string]any)["id"]
	list := b.must(200, "GET", fmt.Sprintf("/api/v1/items?show=all&entity=%v", org), nil)["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["id"] != sqlite["id"] {
		t.Fatalf("items about SQLite %v", list)
	}
	b.must(400, "GET", "/api/v1/items?entity=x", nil)
	if e := b.must(200, "GET", fmt.Sprintf("/api/v1/entities/%v", org), nil)["entity"].(map[string]any); e["name"] != "SQLite" {
		t.Fatalf("entity %v", e)
	}

	// Agents ask by name.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	got, isErr := tool(t, agent, "list_articles", map[string]any{"show": "all", "about": "sqlite"})
	if isErr || len(got["articles"].([]any)) != 1 {
		t.Fatalf("list_articles about %v", got)
	}
	if got, _ := tool(t, agent, "list_entities", map[string]any{"kind": "topic"}); len(got["entities"].([]any)) != 1 {
		t.Fatalf("list_entities %v", got)
	}
}
