package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const quayPage = `<title>Quay</title><nav><a href="/">Home</a><a href="/about">About</a><a href="/jobs">Jobs</a></nav>
<main><ul class="news"><li><h2><a href="/s/1">The first ferry of the winter season</a></h2><time datetime="2026-12-20">20 Dec</time>
<li><h2><a href="/s/2">Who paints the boats when it rains</a></h2><time datetime="2026-12-10">10 Dec</time>
<li><h2><a href="/s/3">A map of the old warehouses</a></h2><time datetime="2026-12-01">1 Dec</time></ul>
<ol class="guides"><li><a href="/g/1">How to buy a season ticket</a><li><a href="/g/2">Where to leave a bicycle</a><li><a href="/g/3">When the bridge opens to boats</a></ol></main>`

func TestFollowingAPageWithoutAFeed(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/news":
			fmt.Fprint(w, quayPage)
		case "/empty":
			fmt.Fprint(w, "<p>Sign in</p>")
		default:
			fmt.Fprint(w, pageBody)
		}
	}))
	defer site.Close()
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	at := site.URL + "/news"

	// The preview shows the articles and the other parts of the page, and follows nothing.
	p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": at})["preview"].(map[string]any)
	lists := p["lists"].([]any)
	list := p["list"].(string)
	if len(lists) < 2 || lists[0].(map[string]any)["list"] != list || p["following"] != false || p["minutes"] != 0.0 || p["perDay"].(float64) <= 0 {
		t.Fatalf("preview %v", p)
	}
	if first := p["articles"].([]any)[0].(map[string]any); first["title"] != "The first ferry of the winter season" || first["published"] != "2026-12-20T00:00:00Z" {
		t.Fatalf("first %v", first)
	}
	guides := lists[1].(map[string]any)
	if guides["count"] != 3.0 || guides["perDay"] != 0.0 {
		t.Fatalf("the other part %v", guides)
	}
	if out := b.must(422, "POST", "/api/v1/sources/preview", map[string]string{"url": site.URL + "/empty"}); !strings.Contains(fmt.Sprint(out), "no_feed") {
		t.Fatalf("a page with nothing: %v", out)
	}
	if out := b.must(422, "POST", "/api/v1/sources/preview", map[string]string{"url": at, "list": "h6 > a"}); !strings.Contains(fmt.Sprint(out), "no_list") {
		t.Fatalf("a part that is not there: %v", out)
	}

	// Followed only with the part the person chose.
	if out := b.must(422, "POST", "/api/v1/sources", map[string]string{"url": at}); !strings.Contains(fmt.Sprint(out), "only_page") {
		t.Fatalf("followed blindly: %v", out)
	}
	b.must(422, "POST", "/api/v1/sources", map[string]string{"url": at, "list": "a:has(b)"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": at, "list": guides["list"].(string), "folder": "Sea"})["source"].(map[string]any)
	if src["list"] != guides["list"] || src["folder"] != "Sea" || src["url"] != at {
		t.Fatalf("source %v", src)
	}
	if n := b.found("bicycle"); n != 1 {
		t.Fatalf("%d guides", n)
	}

	// Corrected by an agent: the same source, by another part; the preview says which is followed.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "follow_source", map[string]any{"url": at, "list": list}); failed {
		t.Fatalf("follow_source: %v", out)
	}
	if got := only(t, b.must(200, "GET", "/api/v1/sources", nil)); got["list"] != list || got["id"] != src["id"] || got["folder"] != "Sea" {
		t.Fatalf("after the correction %v", got)
	}
	if n := b.found("ferry"); n != 1 {
		t.Fatalf("%d news", n)
	}
	if out, failed := tool(t, agent, "preview_source", map[string]any{"url": at}); failed || !strings.Contains(fmt.Sprint(out), "following:true") {
		t.Fatalf("preview_source: %v", out)
	}
	if out, failed := tool(t, agent, "follow_source", map[string]any{"url": at + "?x", "list": ""}); !failed {
		t.Fatalf("an agent followed a page blindly: %v", out)
	}

	// A part that is gone from the page is told apart from the one proposed.
	if err := s.Store.MoveList(t.Context(), src["id"].(string), "h6 > a"); err != nil {
		t.Fatal(err)
	}
	if p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": at})["preview"].(map[string]any); p["followed"] != "h6 > a" || p["list"] != list {
		t.Fatalf("a part that is gone: %v", p)
	}
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": at, "list": list})

	// Its list goes out with the OPML file, and comes back in.
	w, _ := b.call("GET", "/api/v1/opml", nil)
	b.must(204, "DELETE", "/api/v1/sources/"+src["id"].(string), nil)
	other := newServer(t, "http://localhost:8080", false)
	c := &browser{t: t, s: other}
	c.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	c.must(200, "POST", "/api/v1/opml", w.Body.String())
	if got := only(t, c.must(200, "GET", "/api/v1/sources", nil)); got["list"] != list || got["url"] != at {
		t.Fatalf("imported %v\n%s", got, w.Body)
	}

	stranger := &browser{t: t, s: s}
	stranger.must(401, "POST", "/api/v1/sources", map[string]string{"url": at, "list": list})
}
