package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const webPage = `<html><head><title>The harbour wakes | Coast</title><meta property="og:title" content="The harbour wakes">
<meta property="og:site_name" content="Coast"><meta name="author" content="Ada Reyes">
<meta property="article:published_time" content="2026-03-02T08:00:00Z"></head><body>
<nav><a href="/">Home</a></nav><article><h1>The harbour wakes</h1>
<p>The harbour wakes before the town does. By four the boats are back, and the first crates are on the quay.</p>
<p>Nobody shouts any more: a screen counts down, and a thumb decides what the octopus is worth today.</p>
<script>alert(1)</script><p onclick="alert(2)">What is left goes to the cannery, which has bought the rest since nineteen fifty-two.</p>
</article></body></html>`

func TestKeepAnyPage(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	asked, down := map[string]int{}, true
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch r.URL.Path {
		case "/post":
			fmt.Fprint(w, webPage)
		case "/short":
			http.Redirect(w, r, "/post?utm_source=short", http.StatusFound)
		case "/private":
			http.Redirect(w, r, "/login?next=private", http.StatusFound)
		case "/login":
			fmt.Fprint(w, `<html><head><title>Sign in</title></head><body><form><input name="p"></form></body></html>`)
		case "/later":
			if down {
				http.Error(w, "later", http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, webPage)
		case "/paper.pdf":
			w.Header().Set("Content-Type", "application/pdf")
			fmt.Fprint(w, "%PDF-1.7")
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	b := &browser{t: t, s: s}
	b.must(401, "POST", "/api/v1/memory", map[string]any{"url": site.URL + "/post"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	keep := func(in map[string]any) map[string]any {
		t.Helper()
		return b.must(201, "POST", "/api/v1/memory", in)["kept"].(map[string]any)
	}

	// Its text, title, author, site and date, safe to show, in the category given; no source comes of it.
	k := keep(map[string]any{"url": site.URL + "/post?utm_source=mail#quay", "title": "What a phone said", "category": "Mare / Porti"})
	html := k["content"].(string)
	if k["title"] != "The harbour wakes" || k["author"] != "Ada Reyes" || k["source"] != "Coast" || k["category"] != "Mare/Porti" ||
		k["url"] != site.URL+"/post" || !strings.HasPrefix(k["published"].(string), "2026-03-02") || k["linkOnly"] != nil {
		t.Fatalf("kept %v", k)
	}
	if !strings.Contains(html, "the cannery") || strings.Contains(html, "alert") || strings.Contains(html, "Home") {
		t.Fatalf("content %q", html)
	}
	if n := len(b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)); n != 0 {
		t.Fatalf("%d sources", n)
	}

	// Kept once: by the same address without asking the site again, and by one that leads there.
	if again := keep(map[string]any{"url": site.URL + "/post/"}); again["id"] != k["id"] || asked["/post"] != 1 {
		t.Fatalf("again %v, asked %d", again["id"], asked["/post"])
	}
	if short := keep(map[string]any{"url": site.URL + "/short"}); short["id"] != k["id"] {
		t.Fatalf("by a short address: %v", short["id"])
	}

	// Like anything else kept: found, highlighted, exported.
	b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", k["id"]), map[string]any{"quote": "before the town does", "at": 0})
	if l := b.must(200, "GET", "/api/v1/memory?q=octopus", nil)["kept"].([]any); len(l) != 1 {
		t.Fatalf("search: %v", l)
	}
	if e := b.must(200, "GET", "/api/v1/memory/export", nil); !strings.Contains(fmt.Sprint(e["kept"]), "the cannery") {
		t.Fatalf("export: %v", e)
	}

	// Not readable: a title and a link, and it says so.
	for path, title := range map[string]string{"/private": "Sign in", "/paper.pdf": "127.0.0.1/paper.pdf", "/gone": "127.0.0.1/gone"} {
		l := keep(map[string]any{"url": site.URL + path})
		if l["linkOnly"] != true || l["url"] != site.URL+path || l["title"] != title || l["published"] != nil {
			t.Errorf("%s: %v", path, l)
		}
	}
	l := keep(map[string]any{"url": site.URL + "/later", "title": "Shared by a friend"})
	if l["linkOnly"] != true || l["title"] != "Shared by a friend" {
		t.Fatalf("while down: %v", l)
	}
	down = false
	if r := keep(map[string]any{"url": site.URL + "/later"}); r["id"] != l["id"] || r["linkOnly"] != nil || r["title"] != "The harbour wakes" {
		t.Fatalf("tried again: %v", r)
	}

	for _, bad := range []string{"javascript:alert(1)", "not an address", "file:///etc/passwd"} {
		b.must(400, "POST", "/api/v1/memory", map[string]any{"url": bad})
	}
	b.must(400, "POST", "/api/v1/memory", map[string]any{"url": site.URL + "/other", "category": "a/b/c/d/e"})
	if asked["/other"] != 0 {
		t.Fatal("asked for a page that would not be kept")
	}
}

func TestKeepThePageOfAnArticle(t *testing.T) {
	_, b, f, ids, src := cutReader(t)
	kept := func(in map[string]any) map[string]any {
		t.Helper()
		return b.must(201, "POST", "/api/v1/memory", in)["kept"].(map[string]any)
	}
	// By its address an article of a source is kept as the article.
	k := kept(map[string]any{"url": f.URL + "/cut?utm_campaign=x"})
	if fmt.Sprint(k["itemId"]) != ids["cut"] || k["title"] != "cut" {
		t.Fatalf("kept %v", k)
	}
	// A page kept before its site was followed is the article's kept copy, once the article is kept.
	b.must(204, "DELETE", "/api/v1/sources/"+src, nil)
	page := kept(map[string]any{"url": f.URL + "/kept"})
	if page["itemId"] != nil {
		t.Fatalf("not followed: %v", page)
	}
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": f.URL + "/feed"})
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		if it := it.(map[string]any); it["title"] == "kept" {
			if a := kept(map[string]any{"itemId": it["id"]}); a["id"] != page["id"] || a["itemId"] != it["id"] {
				t.Fatalf("the article %v, the page %v", a, page)
			}
		}
	}
}

// A private address is never asked for: the link is kept, as of any page that cannot be read.
func TestKeepPageKeepsToPublicAddresses(t *testing.T) {
	var asked atomic.Int32
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { asked.Add(1); fmt.Fprint(w, webPage) }))
	defer site.Close()
	s := newServer(t, "http://localhost:8080", false)
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	k, err := s.keepPage(t.Context(), site.URL+"/post", "", "")
	if err != nil || !k.LinkOnly || asked.Load() != 0 {
		t.Fatalf("kept %+v, asked %d, %v", k, asked.Load(), err)
	}
}

func TestKeepAPageThroughTheProxy(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	address, _ := aProxy(t)
	s.Client = outbound.New("test", true)
	s.Client.Lookup = farSites
	s.Client.Through(address)
	k, err := s.keepPage(t.Context(), "http://far.test/post", "", "")
	if err != nil || k.LinkOnly || !strings.Contains(k.Content, "cannery") {
		t.Fatalf("kept %+v, %v", k, err)
	}
}

func TestTheDemoKeepsNoPage(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "POST", "/api/v1/memory", map[string]any{"url": "https://example.org/post"})
}

func TestAnAgentKeepsAPage(t *testing.T) {
	_, b, f, _, _ := cutReader(t)
	agent := &browser{t: t, s: b.s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, failed := tool(t, agent, "keep_page", map[string]any{"url": f.URL + "/elsewhere", "category": "Mare"})
	k, _ := out["kept"].(map[string]any)
	if failed || k["category"] != "Mare" || k["linkOnly"] != nil || k["content"] != nil {
		t.Fatalf("keep_page %v", out)
	}
	if _, failed := tool(t, agent, "keep_page", map[string]any{"url": "nothing"}); !failed {
		t.Fatal("kept what is no address")
	}
}

// The article of a page kept by its address is not news about it.
func TestAKeptPageIsNoEchoOfItself(t *testing.T) {
	s, b, f, ids, _ := cutReader(t)
	k, err := s.Store.KeepPage(t.Context(), store.Page{URL: f.URL + "/whole?utm_source=x", Title: "whole", Text: "words"}, "", s.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"whole", "cut"} {
		var id int64
		_, _ = fmt.Sscan(ids[title], &id)
		if err := s.Store.AddEcho(t.Context(), k.ID, id, 0.9, s.Now()); err != nil {
			t.Fatal(err)
		}
	}
	echoes := b.must(200, "GET", "/api/v1/memory/echoes", nil)["echoes"].([]any)
	if len(echoes) != 1 || echoes[0].(map[string]any)["item"].(map[string]any)["title"] != "cut" {
		t.Fatalf("echoes %v", echoes)
	}
}
