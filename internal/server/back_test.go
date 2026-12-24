package server

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// What was left halfway comes back, the last touched first, until it is finished, put off or two weeks old.
func TestHalfway(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/halfway", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	if _, err := s.Store.AddItems(t.Context(), src, []store.NewItem{
		{GUID: "read", Title: "Half read", Published: now}, {GUID: "looked", Title: "Only looked at", Published: now},
		{GUID: "heard", Title: "Half heard", Published: now, EnclosureURL: "https://a.example/1.mp3", EnclosureType: "audio/mpeg", Seconds: 3600},
	}, now); err != nil {
		t.Fatal(err)
	}
	at := map[string]string{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		m := it.(map[string]any)
		at[m["title"].(string)] = fmt.Sprintf("/api/v1/items/%v", m["id"])
	}
	titles := func() (all []string) {
		t.Helper()
		for _, it := range b.must(200, "GET", "/api/v1/halfway", nil)["items"].([]any) {
			all = append(all, it.(map[string]any)["title"].(string))
		}
		return all
	}
	expect := func(when string, want ...string) {
		t.Helper()
		if got := titles(); !slices.Equal(got, want) {
			t.Errorf("%s: %v", when, got)
		}
	}
	expect("nothing started")
	b.must(200, "GET", at["Half read"], nil)
	b.must(204, "PATCH", at["Half read"], map[string]any{"place": 1200, "read": true})
	b.must(200, "GET", at["Only looked at"], nil)
	b.must(204, "PATCH", at["Only looked at"], map[string]any{"place": 80, "read": true})
	now = now.Add(time.Hour)
	b.must(204, "PATCH", at["Half heard"], map[string]any{"position": 900})
	expect("one of each", "Half heard", "Half read")
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "halfway", nil); failed || len(out["articles"].([]any)) != 2 {
		t.Errorf("halfway on MCP: %v", out)
	}

	b.must(204, "PATCH", at["Half heard"], map[string]any{"finished": true})
	expect("heard to the end", "Half read")
	b.must(204, "PATCH", at["Half read"], map[string]any{"later": "someday"})
	expect("put off")
	b.must(204, "PATCH", at["Half read"], map[string]any{"later": ""})
	expect("back", "Half read")
	now = now.AddDate(0, 0, 15)
	expect("two weeks later")
}

// A few highlights come back: the same all day, others the next, those older than a week first.
func TestGivenBack(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/memory/given-back", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	words := []string{"one", "two", "three", "four", "five", "six", "seven", "eight", "fresh"}
	text := "<p>one two three four five six seven eight fresh</p>"
	if _, err := s.Store.AddItems(t.Context(), src, []store.NewItem{{GUID: "k", Title: "Kept", Content: text, Text: "one two three four five six seven eight fresh", Published: now}}, now); err != nil {
		t.Fatal(err)
	}
	var item any
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		if m := it.(map[string]any); m["title"] == "Kept" {
			item = m["id"]
		}
	}
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": item})["kept"].(map[string]any)["id"]
	mark := func(w string) {
		b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept), map[string]any{"quote": w, "at": 0})
	}
	quotes := func(limit int) (all []string) {
		t.Helper()
		for _, m := range b.must(200, "GET", fmt.Sprintf("/api/v1/memory/given-back?limit=%d", limit), nil)["marks"].([]any) {
			all = append(all, m.(map[string]any)["quote"].(string))
		}
		return all
	}
	if got := quotes(3); len(got) != 0 {
		t.Errorf("none yet: %v", got)
	}
	for _, w := range words[:8] {
		mark(w)
	}
	now = now.AddDate(0, 0, 10)
	mark("fresh")
	first := quotes(20)
	if len(first) != 9 || first[8] != "fresh" {
		t.Errorf("the newest one comes last: %v", first)
	}
	now = now.Add(3 * time.Hour)
	if again := quotes(20); !slices.Equal(first, again) {
		t.Errorf("not the same all day: %v then %v", first, again)
	}
	now = now.AddDate(0, 0, 1)
	if next := quotes(20); slices.Equal(first, next) {
		t.Errorf("the same the next day: %v", next)
	}
	b.must(400, "GET", "/api/v1/memory/given-back?limit=0", nil)
	b.must(400, "GET", "/api/v1/memory/given-back?limit=many", nil)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "highlights_of_today", map[string]any{"limit": 2}); failed || len(out["highlights"].([]any)) != 2 {
		t.Errorf("highlights_of_today: %v", out)
	}
}
