package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestMemory(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	first, second := items[0].(map[string]any), items[1].(map[string]any)

	// Kept: a copy with its text, in a category; the article says it is kept; keeping again gives the same one.
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first["id"], "category": " Tecnologia / Database "})["kept"].(map[string]any)
	if kept["category"] != "Tecnologia/Database" || kept["title"] != first["title"] {
		t.Fatalf("kept %v", kept)
	}
	again := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first["id"]})["kept"].(map[string]any)
	if again["id"] != kept["id"] {
		t.Fatalf("kept twice: %v %v", again["id"], kept["id"])
	}
	if it := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", first["id"]), nil)["item"].(map[string]any); it["kept"] != kept["id"] {
		t.Fatalf("item kept: %v", it["kept"])
	}
	b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": second["id"]})
	b.must(404, "POST", "/api/v1/memory", map[string]any{"itemId": 999999})
	b.must(400, "POST", "/api/v1/memory", map[string]any{"itemId": second["id"], "category": "a/b/c/d/e"})
	k := fmt.Sprintf("/api/v1/memory/%v", kept["id"])

	// A highlight is words of the text, with a note; search finds the note.
	one := b.must(200, "GET", k, nil)["kept"].(map[string]any)
	words := strings.Fields(first["summary"].(string))
	quote := strings.Join(words[:min(3, len(words))], " ")
	mark := b.must(201, "POST", k+"/marks", map[string]any{"quote": quote, "at": 0, "note": "zebrafish citation"})["mark"].(map[string]any)
	if mark["quote"] != quote || one["content"] == "" {
		t.Fatalf("mark %v, content %q", mark, one["content"])
	}
	b.must(400, "POST", k+"/marks", map[string]any{"quote": "words that are nowhere in it", "at": 0})
	found := b.must(200, "GET", "/api/v1/memory?q=zebrafish", nil)["kept"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["markCount"] != 1.0 || found[0].(map[string]any)["noteCount"] != 1.0 {
		t.Fatalf("search by note: %v", found)
	}
	if found[0].(map[string]any)["marks"].([]any)[0].(map[string]any)["quote"] != quote {
		t.Fatalf("first mark in the list: %v", found)
	}
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/marks/%v", mark["id"]), map[string]any{"note": "otter"})
	if n := len(b.must(200, "GET", "/api/v1/memory?q=zebrafish", nil)["kept"].([]any)); n != 0 {
		t.Fatalf("old note still found: %d", n)
	}

	// Categories: a tree with what is below; a place lists itself and below; "-" what is not placed.
	cats := b.must(200, "GET", "/api/v1/memory/categories", nil)
	if fmt.Sprint(cats["categories"]) != "[map[n:1 path:Tecnologia] map[n:1 path:Tecnologia/Database]]" || cats["unplaced"] != 1.0 {
		t.Fatalf("categories %v", cats)
	}
	if l := b.must(200, "GET", "/api/v1/memory?category=Tecnologia", nil)["kept"].([]any); len(l) != 1 {
		t.Fatalf("in Tecnologia: %v", l)
	}
	if l := b.must(200, "GET", "/api/v1/memory?category=-", nil)["kept"].([]any); len(l) != 1 || l[0].(map[string]any)["title"] != second["title"] {
		t.Fatalf("not placed: %v", l)
	}
	b.must(204, "PATCH", k, map[string]any{"category": "Scienza", "note": "for the talk"})
	if l := b.must(200, "GET", "/api/v1/memory?category=Scienza&q=talk", nil)["kept"].([]any); len(l) != 1 {
		t.Fatalf("moved with a note: %v", l)
	}

	// Someone else sees and changes none of it.
	other := &browser{t: t, s: s}
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	other.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "b@example.com", "name": "B", "password": "a long password"})
	if l := other.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any); len(l) != 0 {
		t.Fatalf("memory leak %v", l)
	}
	other.must(404, "GET", k, nil)
	other.must(404, "PATCH", k, map[string]any{"category": "Mine"})
	other.must(404, "POST", k+"/marks", map[string]any{"quote": quote})
	other.must(404, "DELETE", fmt.Sprintf("/api/v1/marks/%v", mark["id"]), nil)

	// Forgotten, with its highlights.
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/marks/%v", mark["id"]), nil)
	b.must(204, "DELETE", k, nil)
	b.must(404, "GET", k, nil)
	if l := b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any); len(l) != 1 {
		t.Fatalf("one left: %v", l)
	}

	// An agent keeps, finds, places and reads, through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, failed := tool(t, agent, "keep_articles", map[string]any{"ids": []any{first["id"], 999999}})
	if failed || len(out["kept"].([]any)) != 1 || len(out["notFound"].([]any)) != 1 {
		t.Fatalf("keep_articles %v", out)
	}
	id := out["kept"].([]any)[0].(map[string]any)["kept"]
	if out, _ = tool(t, agent, "place_kept", map[string]any{"ids": []any{id}, "category": "Scienza/Animali"}); out["changed"] != 1.0 {
		t.Fatalf("place_kept %v", out)
	}
	if out, _ = tool(t, agent, "search_memory", map[string]any{"category": "Scienza"}); len(out["kept"].([]any)) != 1 ||
		out["kept"].([]any)[0].(map[string]any)["placedBy"] != "ai" {
		t.Fatalf("search_memory %v", out)
	}
	if out, _ = tool(t, agent, "read_kept", map[string]any{"id": id}); out["text"] == "" {
		t.Fatalf("read_kept %v", out)
	}
	if out, _ = tool(t, agent, "list_categories", map[string]any{}); fmt.Sprint(out["categories"]) != "[map[n:1 path:Scienza] map[n:1 path:Scienza/Animali]]" {
		t.Fatalf("list_categories %v", out)
	}

	// Signed out: nothing.
	(&browser{t: t, s: s}).must(401, "GET", "/api/v1/memory", nil)
}
