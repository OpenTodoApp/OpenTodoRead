package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// smallWeb is an engine (a SearXNG), a page that recommends sites, and sites with and without what makes one worth following.
func smallWeb(t *testing.T) (engine *httptest.Server, gulls, owls string, asked *[]string) {
	site := func(title, about string, age time.Duration, titles ...string) string {
		mux := http.NewServeMux()
		mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `<html><head><link rel="alternate" type="application/rss+xml" href="/feed"></head><body>Hello</body></html>`)
		})
		mux.HandleFunc("GET /feed", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title><description>&lt;b&gt;%s&lt;/b&gt;</description>`, title, about)
			for i, name := range titles {
				_, _ = fmt.Fprintf(w, `<item><title>%s</title><link>http://a.test/%d</link><pubDate>%s</pubDate></item>`, name, i, time.Now().Add(-age).Format(time.RFC1123Z))
			}
			_, _ = fmt.Fprint(w, `</channel></rss>`)
		})
		s := httptest.NewServer(mux)
		t.Cleanup(s.Close)
		return s.URL
	}
	const day = 24 * time.Hour
	gulls = site("Gulls of the harbour", "Birds seen from the quay", day, "A gull in winter", "Counting terns", "Birds at dusk")
	owls = site("Owls", "Night notes", day, "The barn owl", "In the wood", "A call")
	old := site("Old birds", "Birds", 400*day, "Bird", "Birds", "Birding")
	forms := site("Tax forms", "Invoices", day, "Invoice 12", "Deadlines", "Ledger")
	list := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `<html><body><nav><a href="http://menu.invalid/">m</a></nav><main><a href="%s">Owls</a>`, owls)
		for i := range fewLinks {
			_, _ = fmt.Fprintf(w, `<a href="http://none%d.invalid/">none</a>`, i)
		}
		_, _ = fmt.Fprint(w, `<a href="https://www.facebook.com/x">f</a></main></body></html>`)
	}))
	t.Cleanup(list.Close)
	var mu sync.Mutex
	asked = &[]string{}
	engine = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		mu.Lock()
		*asked = append(*asked, q)
		mu.Unlock()
		found := []string{gulls, old, forms, "https://en.wikipedia.org/wiki/Bird"}
		if strings.HasPrefix(q, "best ") {
			found = []string{strings.Replace(list.URL, "127.0.0.1", "localhost", 1) + "/best"}
		}
		results := []map[string]string{}
		for _, u := range found {
			results = append(results, map[string]string{"url": u, "title": "x"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	}))
	t.Cleanup(engine.Close)
	return engine, gulls, owls, asked
}

// fewLinks are the other sites the page that recommends some links to.
const fewLinks = 5

// New sites are found with the owner's engine: those that have a feed, are written these days and are about the subject,
// or that a page about it recommends; not those followed or refused.
func TestDiscover(t *testing.T) {
	engine, gulls, owls, asked := smallWeb(t)
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	about := map[string]string{"about": " birds  watching "}
	if got := b.must(200, "GET", "/api/v1/discover/engine", nil); got["ready"] != false {
		t.Fatal(got)
	}
	b.must(409, "POST", "/api/v1/discover", about)
	b.must(400, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "searxng"})
	b.must(400, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "brave"})
	set := map[string]string{"engine": "searxng", "url": engine.URL + "/"}
	if got := b.must(200, "POST", "/api/v1/discover/engine/try", set); got["found"] != 4.0 {
		t.Fatal(got)
	}
	if got := b.must(200, "PUT", "/api/v1/discover/engine", set); got["ready"] != true || got["url"] != engine.URL {
		t.Fatal(got)
	}
	b.must(400, "POST", "/api/v1/discover", map[string]string{"about": " "})

	*asked = nil
	found := func() map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, x := range b.must(200, "POST", "/api/v1/discover", about)["sites"].([]any) {
			site := x.(map[string]any)
			out[site["url"].(string)] = site
		}
		return out
	}
	got := found()
	if len(got) != 2 || got[gulls+"/feed"] == nil || got[owls+"/feed"] == nil {
		t.Fatalf("found %v", got)
	}
	if len(*asked) != 2 || !slices.Contains(*asked, "birds watching blog") {
		t.Errorf("asked %q", *asked)
	}
	if x := got[gulls+"/feed"]; x["description"] != "Birds seen from the quay" || len(x["articles"].([]any)) != 3 || len(x["by"].([]any)) != 0 {
		t.Errorf("the gulls: %v", x)
	}
	if by := got[owls+"/feed"]["by"].([]any); len(by) != 1 || !strings.HasPrefix(by[0].(string), "localhost") {
		t.Errorf("who recommends the owls: %v", by)
	}

	// Each on a line of its own, for who reads as they come.
	r := httptest.NewRequest("POST", "/api/v1/discover", strings.NewReader(`{"about":"birds"}`))
	r.Header.Set("Accept", "application/x-ndjson, application/json")
	r.Header.Set("Authorization", "Bearer "+b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	lines := strings.Split(strings.TrimSpace(w.Body.String()), "\n")
	if w.Code != 200 || w.Header().Get("Content-Type") != ndjson || len(lines) != 3 || lines[2] != `{"done":true}` || !strings.HasPrefix(lines[0], `{"site":{`) {
		t.Errorf("lines: %d %q", w.Code, lines)
	}

	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": gulls + "/feed"})
	b.must(204, "POST", "/api/v1/discover/refused", map[string]any{"url": owls + "/feed"})
	b.must(400, "POST", "/api/v1/discover/refused", map[string]any{"url": "owls"})
	if got := found(); len(got) != 0 {
		t.Errorf("followed or refused, and proposed again: %v", got)
	}
	agent := &browser{t: t, s: s, token: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")}
	if out, bad := tool(t, agent, "refuse_site", map[string]any{"url": owls + "/feed", "back": true}); bad {
		t.Fatal(out)
	}
	if out, bad := tool(t, agent, "find_sources", map[string]any{"about": "birds"}); bad || !strings.Contains(fmt.Sprint(out), "Owls") {
		t.Fatal(out)
	}
	if got := agent.must(200, "GET", "/api/v1/discover/engine", nil); got["url"] != nil {
		t.Errorf("an agent is told the address: %v", got)
	}
	agent.must(403, "PUT", "/api/v1/discover/engine", set)
	b.must(204, "DELETE", "/api/v1/discover/engine", nil)
	b.must(409, "POST", "/api/v1/discover", about)
}

// A key is kept apart from the database, never shown, and kept only for its own engine.
func TestDiscoverKey(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	got := b.must(200, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "brave", "key": "secret-key"})
	if got["hasKey"] != true || strings.Contains(fmt.Sprint(got), "secret-key") {
		t.Fatal(got)
	}
	if raw, err := s.Store.Setting(t.Context(), engineSetting); err != nil || strings.Contains(string(raw), "secret-key") {
		t.Errorf("the key is in the database: %s %v", raw, err)
	}
	b.must(200, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "brave"})
	b.must(400, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "tavily"})
	if key, _ := s.Store.WebKey(); key != "secret-key" {
		t.Errorf("the key is now %q", key)
	}
}
