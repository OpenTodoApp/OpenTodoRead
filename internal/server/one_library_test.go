package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The lists of the library are on the API and MCP, and an article is moved from one to another by its state.
func TestOneLibrary(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/items?show=recent", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	if _, err := s.Store.AddItems(t.Context(), src, []store.NewItem{{GUID: "a", Title: "Bridges", Content: "<p>" + strings.Repeat("A bridge stands. ", 1000) + "</p>", Published: now}, {GUID: "b", Title: "Bread", Published: now}}, now); err != nil {
		t.Fatal(err)
	}
	ids := map[string]any{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		m := it.(map[string]any)
		ids[m["title"].(string)] = m["id"]
	}
	bridges, bread := fmt.Sprintf("/api/v1/items/%v", ids["Bridges"]), fmt.Sprintf("/api/v1/items/%v", ids["Bread"])
	list := func(show string) (all []string) {
		t.Helper()
		for _, it := range b.must(200, "GET", "/api/v1/items?show="+show, nil)["items"].([]any) {
			m := it.(map[string]any)
			all = append(all, fmt.Sprintf("%v %v", m["title"], m["state"]))
		}
		return all
	}
	expect := func(show string, want ...string) {
		t.Helper()
		if got := list(show); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", show, got, want)
		}
	}
	// Opening is not reading.
	b.must(200, "GET", bridges, nil)
	expect("recent", "Bridges started")
	expect("toread", "Bridges started")
	// A day with fewer than five goes on with what waits, each article once.
	today := b.must(200, "GET", "/api/v1/today", nil)
	var picked, waiting []any
	for _, p := range today["picks"].([]any) {
		picked = append(picked, p.(map[string]any)["id"])
	}
	if w, ok := today["waiting"].([]any); ok {
		for _, it := range w {
			waiting = append(waiting, it.(map[string]any)["id"])
		}
	}
	if !slices.Contains(waiting, ids["Bridges"]) || slices.ContainsFunc(waiting, func(id any) bool { return slices.Contains(picked, id) }) {
		t.Errorf("today: %v and waiting %v", picked, waiting)
	}
	if a := b.must(200, "GET", "/api/v1/items?show=recent", nil)["items"].([]any)[0].(map[string]any); a["touched"] != "2026-12-20T09:00:00Z" || a["readAt"] != nil {
		t.Errorf("touched: %v", a)
	}
	// Its row says how long there is to its end, and where it is kept.
	b.must(204, "PATCH", bridges, map[string]int{"place": 8000})
	b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": ids["Bridges"], "category": "Building"})
	if a := b.must(200, "GET", "/api/v1/items?show=recent", nil)["items"].([]any)[0].(map[string]any); a["minutes"] != 10.0 || a["left"] != 5.0 || a["keptIn"] != "Building" {
		t.Errorf("left: %v of %v, kept in %v", a["left"], a["minutes"], a["keptIn"])
	}
	now = now.Add(time.Hour)
	b.must(204, "PATCH", bread, map[string]string{"state": "read"})
	b.must(204, "PATCH", bridges, map[string]string{"state": "skipped"})
	expect("read", "Bread read")
	expect("recent", "Bread read", "Bridges skipped")
	// Opened after all, what was skipped is started.
	if a := b.must(200, "GET", bridges, nil)["item"].(map[string]any); a["state"] != "started" || a["read"] != false {
		t.Errorf("opened after it was skipped: %v", a["state"])
	}
	expect("toread", "Bridges started")
	b.must(204, "PATCH", bridges, map[string]string{"state": "skipped"})
	b.must(400, "PATCH", bread, map[string]string{"state": "later"})
	b.must(400, "PATCH", bread, map[string]string{"state": "lost"})
	b.must(404, "PATCH", "/api/v1/items/99999", map[string]string{"state": "read"})
	b.must(400, "GET", "/api/v1/items?show=lost", nil)
	(&browser{t: t, s: s}).must(401, "PATCH", bread, map[string]string{"state": "read"})

	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "mark_read", map[string]any{"ids": []any{ids["Bread"]}, "state": "new"}); failed || out["changed"] != 1.0 {
		t.Errorf("state on MCP: %v", out)
	}
	if out, failed := tool(t, agent, "mark_read", map[string]any{"ids": []any{ids["Bread"]}, "state": "lost"}); !failed {
		t.Errorf("no such state on MCP: %v", out)
	}
	if out, failed := tool(t, agent, "list_articles", map[string]any{"show": "recent"}); failed || len(out["articles"].([]any)) != 1 {
		t.Errorf("recent on MCP: %v", out)
	}
	if out, failed := tool(t, agent, "list_articles", map[string]any{"show": "lost"}); !failed {
		t.Errorf("no such list on MCP: %v", out)
	}
	// A collection says that its order is its own only when it has one.
	b.must(204, "PUT", bread+"/labels/"+"Do%20simple%20things%20last%20longer%20than%20clever%20ones%3F", nil)
	if got := b.must(200, "GET", "/api/v1/items?show=all&label=Do+simple+things+last+longer+than+clever+ones%3F", nil); got["order"] != "newest" || len(got["items"].([]any)) != 1 {
		t.Errorf("a collection: %v", got)
	}
}
