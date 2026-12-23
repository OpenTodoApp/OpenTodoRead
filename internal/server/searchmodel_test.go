package server

import (
	"net/url"
	"strings"
	"testing"
)

func TestSearchModel(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	// The built-in model by default: nothing to set up, nothing leaves the server.
	got := b.must(200, "GET", "/api/v1/search", nil)
	if got["use"] != "builtin" || got["name"] != "builtin:multilingual-256" || got["articles"].(map[string]any)["all"] != 7.0 ||
		got["articles"].(map[string]any)["done"] != 0.0 {
		t.Fatalf("default %v", got)
	}
	if n, err := s.vectorPass(t.Context()); n != 7 || err != nil {
		t.Fatalf("vectors: %d %v", n, err)
	}
	if got := b.must(200, "GET", "/api/v1/search", nil); got["articles"].(map[string]any)["done"] != 7.0 {
		t.Fatalf("made %v", got)
	}

	// Words, chosen by an agent: every vector is made again.
	if out, isErr := tool(t, agent, "set_search_model", map[string]any{"use": "words"}); isErr || out["name"] != "words-1" || out["articles"].(map[string]any)["done"] != 0.0 {
		t.Fatalf("set_search_model %v", out)
	}
	if n, _ := s.vectorPass(t.Context()); n != 7 {
		t.Fatalf("redone: %d", n)
	}
	if out, isErr := tool(t, agent, "search_model", nil); isErr || out["use"] != "words" || out["articles"].(map[string]any)["done"] != 7.0 {
		t.Fatalf("search_model %v", out)
	}

	// An external model is chosen by a person: an agent would choose where articles are sent.
	external := map[string]any{"use": "external", "url": model.URL + "/v1/", "model": "nomic", "key": "sk-test"}
	agent.must(403, "PUT", "/api/v1/search", external)
	agent.must(403, "POST", "/api/v1/search/try", external)
	b.must(400, "PUT", "/api/v1/search", map[string]any{"use": "external", "url": "ftp://x", "model": "m"})
	b.must(400, "PUT", "/api/v1/search", map[string]any{"use": "magic"})
	if got := b.must(200, "POST", "/api/v1/search/try", external); got["ok"] != true || got["dims"] != 2.0 {
		t.Fatalf("try %v", got)
	}
	if got := b.must(200, "POST", "/api/v1/search/try", map[string]any{"use": "external", "url": model.URL + "/v1", "model": "nomic", "key": "wrong"}); got["ok"] != false || got["why"] != "key" {
		t.Fatalf("a wrong key %v", got)
	}
	got = b.must(200, "PUT", "/api/v1/search", external)
	if got["use"] != "external" || got["name"] != "remote:nomic" || got["url"] != model.URL+"/v1" || got["hasKey"] != true {
		t.Fatalf("external %v", got)
	}
	if raw, _ := s.Store.Setting(t.Context(), "search"); strings.Contains(string(raw), "sk-test") {
		t.Fatalf("a key in the database: %s", raw)
	}
	// Agents see which model, not where it is.
	if out, _ := tool(t, agent, "search_model", nil); out["url"] != nil || out["hasKey"] != nil || out["model"] != "nomic" {
		t.Fatalf("search_model for an agent %v", out)
	}
	// Saved again without the key, the key stays; the AI's settings do not touch it.
	b.must(200, "PUT", "/api/v1/search", map[string]any{"use": "external", "url": model.URL + "/v1", "model": "nomic"})
	b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	if got := b.must(200, "GET", "/api/v1/search", nil); got["hasKey"] != true || got["use"] != "external" {
		t.Fatalf("key kept %v", got)
	}
	if n, err := s.vectorPass(t.Context()); n != 7 || err != nil {
		t.Fatalf("vectors of the external model: %d %v", n, err)
	}
	b.must(204, "DELETE", "/api/v1/ai", nil)
	if got := b.must(200, "GET", "/api/v1/search", nil); got["hasKey"] != true || got["use"] != "external" {
		t.Fatalf("the AI removed, the search model stays: %v", got)
	}
	// An agent may go back to the built-in model.
	agent.must(200, "PUT", "/api/v1/search", map[string]any{"use": "builtin"})
	if _, embed, _ := s.Store.AIKeys(); embed != "" {
		t.Fatal("the external model's key outlived it")
	}
}

// An embedding model set up with the AI, as before the search model had a setting of its own, stays in use.
func TestSearchModelOfOld(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	model, _, _ := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test", "embedModel": "nomic"})
	if got := b.must(200, "GET", "/api/v1/search", nil); got["use"] != "external" || got["model"] != "nomic" || got["hasKey"] != true {
		t.Fatalf("old embedding model %v", got)
	}
	// Saving the AI without it keeps it as the search model.
	b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny2"})
	if got := b.must(200, "GET", "/api/v1/search", nil); got["use"] != "external" || got["model"] != "nomic" || got["hasKey"] != true {
		t.Fatalf("kept %v", got)
	}
}

// The memory's search finds by meaning, in another language, best first.
func TestMemorySearchByMeaning(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": it.(map[string]any)["id"]})
	}
	if _, err := s.memoryPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	found := b.must(200, "GET", "/api/v1/memory?q="+strings.ReplaceAll("un database in un solo file", " ", "+"), nil)["kept"].([]any)
	if len(found) == 0 || found[0].(map[string]any)["title"] != "Why SQLite is enough" {
		t.Fatalf("by meaning, in Italian: %v", found)
	}
	if found := b.must(200, "GET", "/api/v1/memory?q=zebrafish", nil)["kept"].([]any); len(found) != 0 {
		t.Fatalf("nothing about zebrafish: %v", found)
	}
	// Exact words, fields and words left out must hold; meaning stands in only for the plain words.
	for q, want := range map[string]int{
		"un database in un solo file -title:sqlite": 0, `"funding round"`: 6, `"funding round" -"startup 3"`: 5, "author:ada": 1, "source:news -funding": 1, `"round funding"`: 0,
	} {
		if got := b.must(200, "GET", "/api/v1/memory?q="+url.QueryEscape(q), nil)["kept"].([]any); len(got) != want {
			t.Errorf("memory %q: %d, want %d", q, len(got), want)
		}
	}
	if found := b.must(200, "GET", "/api/v1/memory?q="+url.QueryEscape("un database in un solo file author:ada"), nil)["kept"].([]any); len(found) != 1 {
		t.Fatalf("by meaning, of an author: %v", found)
	}
}
