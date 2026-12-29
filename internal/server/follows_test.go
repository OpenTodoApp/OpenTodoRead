package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// An account of Mastodon is followed with whole threads, and those it follows can be followed from it.
func TestFollows(t *testing.T) {
	hidden := false
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{file}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("file") != "@ada.rss" {
			w.WriteHeader(404)
			return
		}
		_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Ada</title>
			<item><guid>http://` + r.Host + `/@ada/2</guid><pubDate>Thu, 01 Jan 2026 10:01:00 +0000</pubDate><description>two</description></item>
			<item><guid>http://` + r.Host + `/@ada/1</guid><pubDate>Thu, 01 Jan 2026 10:00:00 +0000</pubDate><description>one</description></item></channel></rss>`))
	})
	mux.HandleFunc("GET /api/v1/accounts/lookup", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"id":"7"}`)) })
	mux.HandleFunc("GET /api/v1/accounts/7/statuses", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintf(w, `[{"id":"2","url":"http://%[1]s/@ada/2","in_reply_to_id":"1","created_at":"2026-01-01T10:01:00Z","content":"<p>two</p>","account":{"acct":"ada"}},
			{"id":"1","url":"http://%[1]s/@ada/1","created_at":"2026-01-01T10:00:00Z","content":"<p>one</p>","account":{"acct":"ada"}},
			{"id":"0","url":"http://%[1]s/@ada/0","created_at":"2025-01-01T10:00:00Z","content":"<p>before the feed</p>","account":{"acct":"ada"}}]`, r.Host)
	})
	mux.HandleFunc("GET /api/v1/accounts/7/following", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case hidden:
			_, _ = w.Write([]byte(`[]`))
		case r.URL.Query().Get("max_id") == "":
			w.Header().Set("Link", `<http://`+r.Host+`/api/v1/accounts/7/following?max_id=5>; rel="next", <http://x.example/>; rel="prev"`)
			_, _ = w.Write([]byte(`[{"acct":"bob@m.example","display_name":"Bob","url":"https://m.example/@bob"},{"acct":"x@t.example","url":"https://t.example/x"}]`))
		default:
			_, _ = w.Write([]byte(`[{"acct":"eve@m.example","display_name":"Eve","url":"https://m.example/@eve"}]`))
		}
	})
	site := httptest.NewServer(mux)
	defer site.Close()
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})

	p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": site.URL + "/@ada.rss"})["preview"].(map[string]any)
	if p["network"] != "Mastodon" || len(p["articles"].([]any)) != 1 {
		t.Fatalf("preview %v", p)
	}
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/@ada.rss"})
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["title"] != "one" {
		t.Fatalf("a thread is not one article: %v", items)
	}

	account := map[string]any{"account": site.URL + "/@ada.rss"}
	got := b.must(200, "GET", "/api/v1/sources/follows?account="+site.URL+"/@ada.rss", nil)
	if got["left"] != 1.0 || got["more"] != false || len(got["people"].([]any)) != 2 {
		t.Fatalf("follows %v", got)
	}
	b.must(400, "POST", "/api/v1/sources/follows", account)
	account["only"], account["folder"] = []string{"@eve@m.example", "@nobody@m.example"}, "Friends"
	if done := b.must(200, "POST", "/api/v1/sources/follows", account); done["added"] != 1.0 {
		t.Fatalf("followed %v", done)
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, bad := tool(t, agent, "list_follows", map[string]any{"account": site.URL + "/@ada.rss"})
	if bad || !strings.Contains(fmt.Sprint(out), "following") {
		t.Fatal(out)
	}
	if out, bad := tool(t, agent, "follow_follows", map[string]any{"account": site.URL + "/@ada.rss", "all": true}); bad || !strings.Contains(fmt.Sprint(out), "1 sources added") {
		t.Fatal(out)
	}
	hidden = true
	if out := b.must(409, "GET", "/api/v1/sources/follows?account="+site.URL+"/@ada.rss", nil); out["code"] == "" {
		t.Error(out)
	}
	b.must(400, "GET", "/api/v1/sources/follows?account=", nil)
}
