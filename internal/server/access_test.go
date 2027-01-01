package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// pressSite is a newspaper where some articles are for those who pay, and says so: /paid… does, /free… says the
// opposite, /silent… nothing, /shut… does not open, /slow… does not for now.
type pressSite struct {
	*httptest.Server
	mu    sync.Mutex
	names []string
	asked map[string]int
	open  bool // /slow… answers
}

func newPress(t *testing.T, names ...string) *pressSite {
	f := &pressSite{names: names, asked: map[string]int{}}
	words := strings.TrimSpace(strings.Repeat("The feed gives every word of this one. ", 20))
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.asked[r.URL.Path]++
		says := func(free string) {
			fmt.Fprintf(w, `<html><head><script type="application/ld+json">{"@type":"NewsArticle","isAccessibleForFree":%s}</script></head><body><p>A start.</p></body></html>`, free)
		}
		switch p := r.URL.Path; {
		case p == "/feed":
			fmt.Fprint(w, `<rss version="2.0"><channel><title>Press</title>`)
			for i, name := range f.names {
				at := time.Now().Add(-time.Duration(i) * time.Minute).UTC().Format(time.RFC1123Z)
				fmt.Fprintf(w, `<item><title>%[1]s</title><guid>%[1]s</guid><link>http://%[2]s/%[1]s</link><pubDate>%[3]s</pubDate><description>%[4]s</description></item>`, name, r.Host, at, words)
			}
			fmt.Fprint(w, `</channel></rss>`)
		case strings.HasPrefix(p, "/paid"):
			says("false")
		case strings.HasPrefix(p, "/free"):
			says("true")
		case strings.HasPrefix(p, "/shut"):
			http.Error(w, "no", http.StatusForbidden)
		case strings.HasPrefix(p, "/slow") && !f.open:
			http.Error(w, "later", http.StatusServiceUnavailable)
		default:
			fmt.Fprint(w, `<html><body><p>A page.</p></body></html>`)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *pressSite) times(name string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked["/"+name]
}

func (f *pressSite) add(names ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.names = append(names, f.names...)
}

func pressReader(t *testing.T, f *pressSite) (*Server, *browser, string) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	return s, b, b.must(201, "POST", "/api/v1/sources", map[string]string{"url": f.URL + "/feed"})["source"].(map[string]any)["id"].(string)
}

// unread is the titles of the unread articles, the newest first.
func (b *browser) unread() string {
	b.t.Helper()
	var all []string
	for _, it := range b.must(200, "GET", "/api/v1/items", nil)["items"].([]any) {
		all = append(all, fmt.Sprint(it.(map[string]any)["title"]))
	}
	return strings.Join(all, " ")
}

func looksAt(t *testing.T, s *Server, want int) {
	t.Helper()
	if n, err := s.looksPass(context.Background(), 0); err != nil || n != want {
		t.Fatalf("looked at %d pages, want %d: %v", n, want, err)
	}
}

func TestARuleOnWhatIsBehindAPaywall(t *testing.T) {
	f := newPress(t, "paid1", "free1", "silent1", "shut1", "slow1", "paid2")
	s, b, src := pressReader(t, f)
	now := time.Now()
	s.Now = func() time.Time { return now }
	paid := map[string]any{"field": "paid"}
	read := []map[string]any{{"do": "read"}}
	body := map[string]any{"when": []any{paid}, "then": read}

	// Only what is not paid says nothing of what to take.
	b.must(400, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "paid", "not": true}}, "then": read})

	// A preview asks no site until it is told to.
	seen := b.must(200, "POST", "/api/v1/rules/preview", body)
	if seen["matches"] != 0.0 || seen["unseen"] != 6.0 || f.times("paid1") != 0 {
		t.Fatalf("preview %v", seen)
	}
	body["ask"] = true
	seen = b.must(200, "POST", "/api/v1/rules/preview", body)
	delete(body, "ask")
	// The one that did not answer may still be: it is not known.
	if seen["matches"] != 2.0 || seen["unread"] != 2.0 || seen["unseen"] != 1.0 || len(seen["items"].([]any)) != 2 {
		t.Fatalf("looked preview %v", seen)
	}
	if got := seen["items"].([]any)[0].(map[string]any); got["title"] != "paid1" || got["paid"] != true {
		t.Fatalf("item %v", got)
	}

	// Kept, it acts at once on what is known, and waits for the rest.
	made := b.must(201, "POST", "/api/v1/rules", body)
	if made["applied"] != 2.0 || made["rule"].(map[string]any)["waiting"] != 1.0 || b.unread() != "free1 silent1 shut1 slow1" {
		t.Fatalf("made %v, unread %s", made, b.unread())
	}
	looksAt(t, s, 0) // not before an hour
	now = now.Add(2 * time.Hour)
	looksAt(t, s, 1) // and then no more
	now = now.Add(2 * time.Hour)
	looksAt(t, s, 0)
	if f.times("slow1") != 2 || f.times("paid1") != 1 {
		t.Fatalf("slow %d, paid %d", f.times("slow1"), f.times("paid1"))
	}

	// What arrives waits for its page; one the person read meanwhile is left alone.
	f.add("paid3", "free2", "paid4")
	b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	if got := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)[0].(map[string]any); got["waiting"] != 3.0 || got["hits"] != 2.0 {
		t.Fatalf("rule %v", got)
	}
	for _, it := range b.must(200, "GET", "/api/v1/items", nil)["items"].([]any) {
		if it := it.(map[string]any); it["title"] == "paid4" {
			b.must(204, "PATCH", "/api/v1/items/"+fmt.Sprint(it["id"]), map[string]any{"read": true})
		}
	}
	looksAt(t, s, 2)
	if got := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)[0].(map[string]any); got["waiting"] != nil || got["hits"] != 3.0 || b.unread() != "free2 free1 silent1 shut1 slow1" {
		t.Fatalf("rule %v, unread %s", got, b.unread())
	}

	// Turned around, it takes what its site does not say is paid; what did not open is neither.
	made = b.must(201, "POST", "/api/v1/rules", map[string]any{"then": []map[string]any{{"do": "label", "label": "Open"}},
		"when": []any{map[string]any{"field": "paid", "not": true}, map[string]any{"field": "source", "values": []string{src}}}})
	if made["applied"] != 3.0 {
		t.Fatalf("turned around %v", made)
	}

	// Opening an article reads its page, which says it too: the rule leaves what one is reading alone.
	f.add("paid5")
	b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	id := fmt.Sprint(b.must(200, "GET", "/api/v1/items", nil)["items"].([]any)[0].(map[string]any)["id"])
	b.must(200, "GET", "/api/v1/items/"+id, nil)
	b.must(422, "POST", "/api/v1/items/"+id+"/page", nil)
	if got := b.must(200, "GET", "/api/v1/items/"+id, nil)["item"].(map[string]any); got["paid"] != true || got["read"] != false {
		t.Fatalf("opened %v", got)
	}
	if got := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)[0].(map[string]any); got["waiting"] != nil {
		t.Fatalf("rule %v", got)
	}
	looksAt(t, s, 0)
}

func TestASiteThatNeverSaysIsLeftAlone(t *testing.T) {
	var names []string
	for i := range 12 {
		names = append(names, fmt.Sprint("silent", i))
	}
	f := newPress(t, names...)
	s, b, src := pressReader(t, f)
	now := time.Now()
	s.Now = func() time.Time { return now }
	b.must(201, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "paid"}}, "then": []map[string]any{{"do": "read"}}})
	looksAt(t, s, 10) // the other two are taken to be as these
	if got := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)[0].(map[string]any); got["waiting"] != nil {
		t.Fatalf("rule %v", got)
	}
	// After a week it looks again, and finds that there is a paywall now.
	now = now.Add(8 * 24 * time.Hour)
	f.add("paid1", "paid2")
	b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	looksAt(t, s, 2)
	if got := b.unread(); strings.Contains(got, "paid") {
		t.Fatalf("unread %s", got)
	}
}

func TestARuleOnAPaywallAndASubject(t *testing.T) {
	f := newPress(t, "paid1", "free1")
	s, b, _ := pressReader(t, f)
	model, calls, last := fakeModel(t)
	b.must(200, "PUT", "/api/v1/ai", map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"})
	b.must(201, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "paid"}, map[string]any{"field": "about", "values": []string{"how data is stored"}}},
		"then": []map[string]any{{"do": "read"}}})
	// The AI reads nothing before the page was looked at, and then only what is paid.
	if n, err := s.rulesPass(t.Context()); n != 0 || err != nil || calls.Load() != 0 {
		t.Fatalf("read %d: %v", n, err)
	}
	looksAt(t, s, 2)
	if n, err := s.rulesPass(t.Context()); n != 1 || err != nil || !strings.Contains(fmt.Sprint(last.Load()), "paid1") || strings.Contains(fmt.Sprint(last.Load()), "free1") {
		t.Fatalf("read %d: %v", n, err)
	}
}

func TestTheDemoLooksAtNoPage(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	rule := map[string]any{"when": []any{map[string]any{"field": "paid"}}, "then": []map[string]any{{"do": "read"}}}
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "POST", "/api/v1/rules", rule)
}
