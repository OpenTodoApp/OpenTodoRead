package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestAskMemory(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, _, last := fakeModel(t)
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
	sqlite := keep("Why SQLite is enough", "Tecnologia/Database")
	keep("Startup 0 raises funding round", "Soldi")
	keep("Startup 1 raises funding round", "Soldi")
	b.must(201, "POST", "/api/v1/memory/"+sqlite+"/marks", map[string]any{"quote": "A single file", "at": 0, "note": "enough for my app"})
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.memoryPass(t.Context()); err != nil { // kept things get their vectors
		t.Fatal(err)
	}

	// Without a key: the kept things that speak of it, the highlight with its note, the places, when.
	d := b.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": " sqlite "})
	kept := d["kept"].([]any)
	if d["subject"] != "sqlite" || len(kept) != 1 || fmt.Sprint(kept[0].(map[string]any)["id"]) != sqlite || d["ai"] != false {
		t.Fatalf("dossier %v", d)
	}
	quotes := d["quotes"].([]any)
	if len(quotes) != 1 || quotes[0].(map[string]any)["note"] != "enough for my app" || quotes[0].(map[string]any)["title"] != "Why SQLite is enough" {
		t.Fatalf("quotes %v", quotes)
	}
	if fmt.Sprint(d["categories"]) != "[map[n:1 path:Tecnologia/Database]]" || d["first"] == nil || d["first"] != d["last"] {
		t.Fatalf("categories %v, first %v last %v", d["categories"], d["first"], d["last"])
	}
	if c := d["counts"].(map[string]any); c["kept"] != 1.0 || c["quotes"] != 1.0 || c["notes"] != 1.0 {
		t.Fatalf("counts %v", c)
	}
	if _, ok := d["answer"]; ok {
		t.Fatalf("an answer without asking %v", d)
	}

	// A sentence finds by any longer word; the new articles about it that are not kept come along.
	d = b.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": "cosa so di funding?"})
	if n := len(d["kept"].([]any)); n != 2 {
		t.Fatalf("funding kept %d: %v", n, d["kept"])
	}
	fresh := d["fresh"].([]any)
	if len(fresh) == 0 {
		t.Fatalf("no fresh %v", d)
	}
	for _, f := range fresh {
		title := f.(map[string]any)["title"].(string)
		if title == "Startup 0 raises funding round" || title == "Startup 1 raises funding round" {
			t.Fatalf("a kept one is fresh: %q", title)
		}
	}

	// Nothing kept about it: empty, not an error. Bad subjects and strangers are refused.
	if d := b.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": "zebrafish"}); len(d["kept"].([]any)) != 0 || len(d["quotes"].([]any)) != 0 {
		t.Fatalf("zebrafish %v", d)
	}
	b.must(400, "POST", "/api/v1/memory/ask", map[string]any{"subject": "  "})
	b.must(400, "POST", "/api/v1/memory/ask", map[string]any{"subject": strings.Repeat("a", 201)})
	b.must(409, "POST", "/api/v1/memory/ask", map[string]any{"subject": "sqlite", "answer": true})
	(&browser{t: t, s: s}).must(401, "POST", "/api/v1/memory/ask", map[string]any{"subject": "sqlite"})

	// With an AI: an answer from what was kept, the notes given as data, only real citations listed.
	b.must(200, "PUT", "/api/v1/ai", map[string]string{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	d = b.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": "sqlite", "answer": true, "lang": "it"})
	cited := d["cited"].([]any)
	if !strings.Contains(d["answer"].(string), "[1]") || len(cited) != 1 || fmt.Sprint(cited[0].(map[string]any)["id"]) != sqlite || d["ai"] != true {
		t.Fatalf("answer %v", d)
	}
	prompt := last.Load().(string)
	if !strings.Contains(prompt, "<their-note>enough for my app</their-note>") || !strings.Contains(prompt, "Answer in Italian") {
		t.Fatalf("prompt %s", prompt)
	}

	// What is already known of an article: the kept one closest to it, with its highlight; never itself.
	newer := ids["Startup 2 raises funding round"]
	known := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v/known", newer), nil)["known"].([]any)
	if len(known) == 0 || !strings.HasPrefix(known[0].(map[string]any)["title"].(string), "Startup") {
		t.Fatalf("known %v", known)
	}
	self := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v/known", ids["Why SQLite is enough"]), nil)["known"].([]any)
	for _, k := range self {
		if fmt.Sprint(k.(map[string]any)["id"]) == sqlite {
			t.Fatalf("itself %v", self)
		}
	}
	b.must(404, "GET", "/api/v1/items/999999/known", nil)

	// An agent asks through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "what_do_i_know", map[string]any{"subject": "sqlite"}); failed || len(out["kept"].([]any)) != 1 {
		t.Fatalf("what_do_i_know %v", out)
	}
	if out, failed := tool(t, agent, "known_of_article", map[string]any{"id": json.Number(fmt.Sprint(newer))}); failed || len(out["known"].([]any)) == 0 {
		t.Fatalf("known_of_article %v", out)
	}

	// Someone else knows nothing of it.
	other := &browser{t: t, s: s}
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	other.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "b@example.com", "name": "B", "password": "a long password"})
	if d := other.must(200, "POST", "/api/v1/memory/ask", map[string]any{"subject": "sqlite"}); len(d["kept"].([]any)) != 0 {
		t.Fatalf("leak %v", d)
	}
}
