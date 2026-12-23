package server

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// anyone asks for an address as a feed reader does: no cookie, no token.
func anyone(s *Server, address, etag string) *httptest.ResponseRecorder {
	u, _ := url.Parse(address)
	r := httptest.NewRequest("GET", u.Path, nil)
	if etag != "" {
		r.Header.Set("If-None-Match", etag)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestShareACollection(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "ada@example.com", "name": "Ada Secret", "password": "a long password"})
	now := s.Now()
	add := func(address, title, mine string, items ...store.NewItem) []int64 {
		t.Helper()
		src, err := s.Store.Subscribe(t.Context(), address, title, "https://a.example/", "", now)
		if err != nil {
			t.Fatal(err)
		}
		if mine != "" {
			b.must(204, "PATCH", "/api/v1/sources/"+src.ID, map[string]string{"name": mine})
		}
		if _, err := s.Store.AddItems(t.Context(), src.ID, items, now); err != nil {
			t.Fatal(err)
		}
		list, err := s.Store.Items(t.Context(), store.Query{SourceID: src.ID})
		if err != nil || len(list) != len(items) {
			t.Fatalf("%d articles, %v", len(list), err)
		}
		var ids []int64
		for _, it := range list {
			ids = append(ids, it.ID)
		}
		return ids
	}
	long := strings.Repeat("word ", 100) + "the end"
	image := s.Signer.ImagePath("https://a.example/pic.png?a=1&b=2")
	ids := add("https://a.example/feed?key=PAID", "The Site", "My boring one",
		store.NewItem{GUID: "1", URL: "https://a.example/new", Title: "New & <b>", Author: "Bea", Content: `<p>` + long + `</p><img src="` + strings.ReplaceAll(image, "&", "&amp;") + `">`,
			Summary: long, Text: long, Published: now.Add(-time.Hour), EnclosureURL: "https://a.example/ep.mp3?key=PAID", EnclosureType: "audio/mpeg"},
		store.NewItem{GUID: "2", URL: "javascript:alert(1)", Title: "Old", Summary: "Short", Published: now.AddDate(-1, 0, 0)},
		store.NewItem{GUID: "3", URL: "https://a.example/other", Title: "Not in it", Published: now.Add(-2 * time.Hour)})
	letter := add(store.MailSourcePrefix+"anna@example.com", "Letters", "",
		store.NewItem{GUID: "m", URL: "https://mail.example/view?you=ada", Title: "Only for Ada", Published: now})
	put := func(id int64) {
		b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%d/labels/For%%20Anna", id), nil)
	}
	const at = "/api/v1/labels/For%20Anna/feed"

	// Nothing is shared until it is asked for, and only what exists is.
	b.must(404, "PUT", at, map[string]any{})
	put(ids[0])
	put(letter[0])
	if got := b.must(200, "GET", at, nil); got["feed"] != nil {
		t.Fatalf("shared by itself: %v", got)
	}
	b.must(404, "DELETE", at, nil)
	b.must(404, "POST", at+"/renew", nil)
	out := &browser{t: t, s: s}
	out.must(401, "GET", at, nil)
	out.must(401, "PUT", at, map[string]any{})
	out.must(401, "DELETE", at, nil)
	out.must(401, "POST", at+"/renew", nil)

	shared := b.must(200, "PUT", at, map[string]any{})["feed"].(map[string]any)
	address := shared["url"].(string)
	if !strings.HasPrefix(address, "http://localhost:8080/feed/") || len(address) != len("http://localhost:8080/feed/")+44 || shared["whole"] != false {
		t.Fatalf("shared %v", shared)
	}
	w := anyone(s, address, "")
	body := w.Body.String()
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/atom+xml; charset=utf-8" ||
		w.Header().Get("X-Robots-Tag") != "noindex" || w.Header().Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	for _, never := range []string{"the end", "Only for Ada", "mail.example", "PAID", "boring", "Not in it", "Ada Secret", "ada@example.com", address, address[len(address)-44:]} {
		if strings.Contains(body, never) {
			t.Errorf("the feed has %q:\n%s", never, body)
		}
	}
	f, err := feed.Parse(w.Body.Bytes(), &url.URL{})
	if err != nil || f.Title != "For Anna" || len(f.Items) != 1 {
		t.Fatalf("Read itself cannot follow it: %+v %v", f, err)
	}
	if it := f.Items[0]; it.URL != "https://a.example/new" || it.Author != "Bea" || !it.Published.Equal(now.Add(-time.Hour).Truncate(time.Second)) {
		t.Fatalf("article %+v", it)
	}

	// Unchanged, it is not sent again; an old article put there now comes first, and an unsafe link is left out.
	if again := anyone(s, address, w.Header().Get("ETag")); again.Code != http.StatusNotModified || again.Body.Len() != 0 {
		t.Fatalf("again %d", again.Code)
	}
	s.Now = func() time.Time { return now.Add(time.Minute) }
	put(ids[2])
	next := anyone(s, address, w.Header().Get("ETag"))
	if next.Code != 200 || strings.Contains(next.Body.String(), "javascript:") {
		t.Fatalf("%d %s", next.Code, next.Body)
	}
	var atom atomFeed
	if err := xml.Unmarshal(next.Body.Bytes(), &atom); err != nil || len(atom.Entries) != 2 || atom.Entries[0].Title != "Old" || atom.Entries[0].Author != "The Site" {
		t.Fatalf("%+v %v", atom, err)
	}

	// Whole articles, with images from where they are; the address stays, also when it is shared again.
	if got := b.must(200, "PUT", at, map[string]any{"whole": true})["feed"].(map[string]any); got["url"] != address || got["whole"] != true {
		t.Fatalf("whole %v", got)
	}
	if got := b.must(200, "PUT", at, map[string]any{})["feed"].(map[string]any); got["url"] != address || got["whole"] != true {
		t.Fatalf("shared again %v", got)
	}
	whole := anyone(s, address, "").Body.String()
	if !strings.Contains(whole, "the end") || !strings.Contains(whole, "https://a.example/pic.png?a=1") || strings.Contains(whole, "/api/v1/image") || strings.Contains(whole, "Only for Ada") {
		t.Fatalf("whole:\n%s", whole)
	}

	// A new address ends the old one, and stopping ends it at once; an agent can do the same.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	renewed := b.must(200, "POST", at+"/renew", nil)["feed"].(map[string]any)["url"].(string)
	if renewed == address || anyone(s, address, "").Code != 404 || anyone(s, renewed, "").Code != 200 {
		t.Fatalf("renewed %s", renewed)
	}
	if got, failed := tool(t, agent, "collection_feed", map[string]any{"label": "For Anna"}); failed || got["feed"].(map[string]any)["url"] != renewed {
		t.Fatalf("an agent sees %v", got)
	}
	if _, failed := tool(t, agent, "share_collection", map[string]any{"label": "For Anna", "do": "nope"}); !failed {
		t.Fatal("an unknown do was accepted")
	}
	if got, failed := tool(t, agent, "share_collection", map[string]any{"label": "For Anna", "do": "renew"}); failed || got["feed"].(map[string]any)["url"] == renewed {
		t.Fatalf("an agent renewed %v", got)
	}
	last := b.must(200, "GET", at, nil)["feed"].(map[string]any)["url"].(string)
	if got, failed := tool(t, agent, "share_collection", map[string]any{"label": "For Anna", "do": "stop"}); failed || got["feed"] != nil {
		t.Fatalf("an agent stopped %v", got)
	}
	if anyone(s, last, "").Code != 404 {
		t.Fatal("it did not end")
	}
	if got, failed := tool(t, agent, "share_collection", map[string]any{"label": "For Anna"}); failed || got["feed"].(map[string]any)["whole"] != false {
		t.Fatalf("shared by an agent, from the start %v", got)
	}

	// Emptied, it stays listed so that it can be ended; ended, it is gone.
	for _, id := range []int64{ids[0], ids[2], letter[0]} {
		b.must(204, "DELETE", fmt.Sprintf("/api/v1/items/%d/labels/For%%20Anna", id), nil)
	}
	if got := fmt.Sprint(b.must(200, "GET", "/api/v1/labels", nil)["labels"]); got != "[map[label:For Anna shared:true unread:0]]" {
		t.Fatalf("labels %s", got)
	}
	b.must(204, "DELETE", at, nil)
	if got := fmt.Sprint(b.must(200, "GET", "/api/v1/labels", nil)["labels"]); got != "[]" {
		t.Fatalf("labels %s", got)
	}
}

// Made-up addresses find nothing, and asking too often is refused.
func TestSharedFeedIsNotGuessed(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	for _, a := range []string{"x", strings.Repeat("a", 44), strings.Repeat("é", 22)} {
		if w := anyone(s, "/feed/"+a, ""); w.Code != 404 {
			t.Errorf("%q: %d", a, w.Code)
		}
	}
	for range s.feedLimit.most {
		anyone(s, "/feed/"+strings.Repeat("a", 44), "")
	}
	if w := anyone(s, "/feed/"+strings.Repeat("a", 44), ""); w.Code != http.StatusTooManyRequests {
		t.Fatalf("asked too often: %d", w.Code)
	}
}

func TestTheDemoSharesNothing(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "GET", "/api/v1/labels/Mine/feed", nil)
	b.must(403, "PUT", "/api/v1/labels/Mine/feed", map[string]any{})
	if w := anyone(s, "/feed/"+strings.Repeat("a", 44), ""); w.Code != 403 {
		t.Fatalf("%d", w.Code)
	}
}
