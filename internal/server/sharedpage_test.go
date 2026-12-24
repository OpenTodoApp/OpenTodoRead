package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// keepOne keeps an article with a text, and gives its id in the memory.
func keepOne(t *testing.T, s *Server, b *browser, title, text string) int64 {
	t.Helper()
	src, err := s.Store.Subscribe(t.Context(), "https://a.example/feed", "The Site", "https://a.example/", "", s.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, []store.NewItem{{GUID: title, URL: "https://www.a.example/p?x=1&y=2", Title: title, Author: "Bea",
		Content: "<p>" + text + "</p>", Text: text, Summary: text, Published: s.Now()}}, s.Now()); err != nil {
		t.Fatal(err)
	}
	list, err := s.Store.Items(t.Context(), store.Query{SourceID: src.ID, Limit: 1, Now: s.Now()})
	if err != nil || len(list) == 0 {
		t.Fatal(list, err)
	}
	kept := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": list[0].ID})["kept"].(map[string]any)
	return int64(kept["id"].(float64))
}

func TestShareAPage(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "ada@example.com", "name": "Ada Secret", "password": "a long password"})
	id := keepOne(t, s, b, "One <script>alert(1)</script>", "The words I liked and the rest of it")
	at := fmt.Sprintf("/api/v1/memory/%d", id)
	b.must(201, "POST", at+"/marks", map[string]any{"quote": "words I liked", "at": 0, "note": "so <b>true</b>"})
	b.must(204, "PATCH", at, map[string]any{"note": "for Anna", "category": "Private/Place"})
	if got := b.must(200, "GET", at, nil); got["page"] != nil {
		t.Fatalf("shared before it was: %v", got["page"])
	}
	b.must(404, "DELETE", at+"/page", nil)
	b.must(404, "PUT", "/api/v1/memory/999/page", map[string]any{})

	address := b.must(200, "PUT", at+"/page", map[string]any{})["page"].(map[string]any)["url"].(string)
	if b.must(200, "PUT", at+"/page", map[string]any{})["page"].(map[string]any)["url"] != address || b.must(200, "GET", at, nil)["page"].(map[string]any)["url"] != address {
		t.Fatal("another address")
	}
	w := anyone(s, address, "")
	page := w.Body.String()
	for _, want := range []string{"words I liked", "so &lt;b&gt;true&lt;/b&gt;", "for Anna", "One &lt;script&gt;", `href="https://www.a.example/p?x=1&amp;y=2"`, "a.example ↗", "The Site", "Bea"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q:\n%s", want, page)
		}
	}
	for _, no := range []string{"the rest of it", "Private", "Ada", "ada@", "<script", "/api/"} {
		if strings.Contains(page, no) {
			t.Errorf("the page has %q", no)
		}
	}
	if h := w.Header(); w.Code != 200 || !strings.HasPrefix(h.Get("Content-Security-Policy"), "default-src 'none'; style-src 'unsafe-inline'") ||
		!strings.HasPrefix(h.Get("X-Robots-Tag"), "noindex") || h.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(h.Get("Cache-Control"), "no-cache") {
		t.Errorf("headers %v", h)
	}
	// The secret of a page opens no feed, nor the other way round.
	if anyone(s, strings.Replace(address, "/shared/", "/feed/", 1), "").Code != 404 {
		t.Error("a page's secret opened a feed")
	}

	// An agent renews and stops; a new address ends the old one, and forgetting it ends the page.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	got, failed := tool(t, agent, "share_kept", map[string]any{"id": id, "do": "renew"})
	renewed := got["page"].(map[string]any)["url"].(string)
	if failed || renewed == address || anyone(s, address, "").Code != 404 || anyone(s, renewed, "").Code != 200 {
		t.Fatalf("renewed %v", got)
	}
	if got, _ := tool(t, agent, "read_kept", map[string]any{"id": id}); got["page"].(map[string]any)["url"] != renewed {
		t.Fatalf("read_kept says %v", got["page"])
	}
	if _, failed := tool(t, agent, "share_kept", map[string]any{"id": id, "do": "nope"}); !failed {
		t.Error("an unknown do was accepted")
	}
	if got, failed := tool(t, agent, "share_kept", map[string]any{"id": id, "do": "stop"}); failed || got["page"] != nil || anyone(s, renewed, "").Code != 404 {
		t.Fatalf("stopped %v", got)
	}
	last := b.must(200, "PUT", at+"/page", map[string]any{})["page"].(map[string]any)["url"].(string)
	b.must(204, "DELETE", at+"/page", nil)
	if anyone(s, last, "").Code != 404 {
		t.Error("stopped, and still shared")
	}
	last = b.must(200, "PUT", at+"/page", map[string]any{})["page"].(map[string]any)["url"].(string)
	b.must(204, "DELETE", at, nil)
	if anyone(s, last, "").Code != 404 {
		t.Error("forgotten, and still shared")
	}
	for range s.feedLimit.most {
		anyone(s, "/shared/"+strings.Repeat("a", 44), "")
	}
	if w := anyone(s, "/shared/"+strings.Repeat("a", 44), ""); w.Code != http.StatusTooManyRequests {
		t.Errorf("asked too often: %d", w.Code)
	}
}

func TestTheDemoSharesNoPage(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "PUT", "/api/v1/memory/1/page", map[string]any{})
	if w := anyone(s, "/shared/"+strings.Repeat("a", 44), ""); w.Code != 403 {
		t.Fatalf("%d", w.Code)
	}
}

// An export asked with the cursor of the last one has only what changed.
func TestExportOnlyWhatChanged(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "ada@example.com", "name": "Ada", "password": "a long password"})
	one := keepOne(t, s, b, "One", "The words I liked")
	two := keepOne(t, s, b, "Two", "Other words here")
	cursor := int64(0)
	export := func(want string) {
		t.Helper()
		w, _ := b.call("GET", fmt.Sprintf("/api/v1/memory/export?since=%d", cursor), nil)
		var out struct {
			Cursor int64
			Gone   []int64
			Kept   []store.Exported
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err, w.Body)
		}
		var titles []string
		for _, k := range out.Kept {
			titles = append(titles, k.Title)
		}
		if got := fmt.Sprint(titles, out.Gone); got != want {
			t.Errorf("since %d: %s, want %s", cursor, got, want)
		}
		cursor = out.Cursor
	}
	export("[One Two] []")
	export("[] []")
	mark := b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%d/marks", one), map[string]any{"quote": "words I", "at": 0})["mark"].(map[string]any)["id"]
	export("[One] []")
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/marks/%v", mark), map[string]any{"again": "soon"}) // when it comes back is not a change of it
	export("[] []")
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/marks/%v", mark), map[string]any{"note": "mine"})
	export("[One] []")
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%d", two), map[string]any{"category": "Tech"})
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/marks/%v", mark), nil)
	export("[One Two] []")
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/memory/%d", two), nil)
	export(fmt.Sprintf("[] [%d]", two))
	three := keepOne(t, s, b, "Three", "New words") // which may take the id of the one forgotten
	if three == two {
		export("[Three] []")
	}
	b.must(400, "GET", "/api/v1/memory/export?since=x", nil)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if got, failed := tool(t, agent, "export_memory", map[string]any{"since": cursor}); failed || len(got["kept"].([]any)) != 0 || got["cursor"].(float64) != float64(cursor) {
		t.Errorf("an agent gets %v", got)
	}
}
