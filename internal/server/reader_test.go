package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// browser keeps a cookie between requests, as a browser does.
type browser struct {
	t      *testing.T
	s      *Server
	cookie string
	// token, when set, signs in like a script: a bearer token, no cookie and no Origin.
	token string
	// prefer is the Prefer header, when set.
	prefer string
	// kind is the Content-Type header, when set.
	kind string
}

// keep holds a cookie as a browser does: in the place of the one of the same name, or not at all once it is over.
func (b *browser) keep(c *http.Cookie) {
	kept := slices.DeleteFunc(strings.Split(b.cookie, "; "), func(k string) bool { return k == "" || strings.HasPrefix(k, c.Name+"=") })
	if c.MaxAge >= 0 {
		kept = append(kept, c.Name+"="+c.Value)
	}
	b.cookie = strings.Join(kept, "; ")
}

func (b *browser) call(method, target string, body any) (*httptest.ResponseRecorder, map[string]any) {
	b.t.Helper()
	var sent string
	switch v := body.(type) {
	case nil:
	case string:
		sent = v
	default:
		j, _ := json.Marshal(v)
		sent = string(j)
	}
	r := httptest.NewRequest(method, target, strings.NewReader(sent))
	switch {
	case b.token != "":
		r.Header.Set("Authorization", "Bearer "+b.token)
	default:
		r.Header.Set("Origin", origin(b.s.PublicURL))
		if b.cookie != "" {
			r.Header.Set("Cookie", b.cookie)
		}
	}
	if b.prefer != "" {
		r.Header.Set("Prefer", b.prefer)
	}
	if b.kind != "" {
		r.Header.Set("Content-Type", b.kind)
	}
	w := httptest.NewRecorder()
	b.s.ServeHTTP(w, r)
	record(b.s, r, []byte(sent), w)
	for _, c := range w.Result().Cookies() {
		b.keep(c)
	}
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func (b *browser) must(status int, method, target string, body any) map[string]any {
	b.t.Helper()
	w, out := b.call(method, target, body)
	if w.Code != status {
		b.t.Fatalf("%s %s: %d, want %d: %s", method, target, w.Code, status, w.Body)
	}
	return out
}

func feedServer(t *testing.T) *httptest.Server {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			_, _ = fmt.Fprint(w, `<html><head><title>Site</title><link rel="alternate" type="application/rss+xml" href="/feed.xml"></head></html>`)
		case "/feed.xml":
			w.Header().Set("Content-Type", "application/rss+xml")
			_, _ = fmt.Fprint(w, strings.ReplaceAll(`<rss version="2.0"><channel><title>Test feed</title><link>http://site/</link>
<item><title>Two</title><guid>2</guid><link>http://site/2</link><description>Second</description><pubDate>Sat, 19 Dec 2026 10:00:00 +0000</pubDate></item>
<item><title>One</title><guid>1</guid><link>http://site/1</link><description>&lt;p&gt;First &lt;img src="/a.png"&gt;&lt;/p&gt;</description><pubDate>Fri, 18 Dec 2026 10:00:00 +0000</pubDate></item>
</channel></rss>`, "http://site", srv.URL))
		case "/a.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReader(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := feedServer(t)
	owner := &browser{t: t, s: s}

	if out := owner.must(200, "GET", "/api/v1/status", nil); out["setup"] != true {
		t.Fatalf("status %v", out)
	}
	owner.must(403, "POST", "/api/v1/setup", map[string]string{"code": "nope", "email": "ada@example.com", "name": "Ada", "password": "a long password"})
	owner.must(400, "POST", "/api/v1/setup", map[string]string{"code": "abcd efgh jkmn", "email": "ada", "name": "Ada", "password": "a long password"})
	owner.must(200, "POST", "/api/v1/setup", map[string]string{"code": "abcd efgh jkmn", "email": "ada@example.com", "name": "Ada", "password": "a long password"})
	owner.must(409, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "bo@example.com", "name": "Bo", "password": "a long password"})
	if out := owner.must(200, "GET", "/api/v1/status", nil); out["setup"] != false || out["me"].(map[string]any)["name"] != "Ada" {
		t.Fatalf("status %v", out)
	}

	// From the site's address: the feed it names is found.
	out := owner.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/", "folder": "Tech"})
	src := out["source"].(map[string]any)
	if src["name"] != "Test feed" || src["unread"].(float64) != 2 || src["folder"] != "Tech" || src["url"] != feeds.URL+"/feed.xml" {
		t.Fatalf("source %v", src)
	}
	owner.must(422, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/nothing"})

	items := owner.must(200, "GET", "/api/v1/items", nil)["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["title"] != "Two" {
		t.Fatalf("items %v", items)
	}
	first := items[1].(map[string]any)
	id := fmt.Sprint(first["id"])
	full := owner.must(200, "GET", "/api/v1/items/"+id, nil)["item"].(map[string]any)
	content := full["content"].(string)
	if !strings.Contains(content, "/api/v1/image?u=") {
		t.Fatalf("content %q", content)
	}
	// The image comes through this server, only with its signature.
	start := strings.Index(content, `src="`) + 5
	path := strings.ReplaceAll(content[start:start+strings.Index(content[start:], `"`)], "&amp;", "&")
	if w, _ := owner.call("GET", path, nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("image %d %v", w.Code, w.Header())
	}
	owner.must(404, "GET", path+"x", nil)

	owner.must(204, "PATCH", "/api/v1/items/"+id, map[string]bool{"read": true})
	owner.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": first["id"]})
	// Saving, up to 0.3 apart from the memory, says where it went.
	owner.must(400, "PATCH", "/api/v1/items/"+id, map[string]bool{"saved": true})
	owner.must(400, "GET", "/api/v1/items?show=saved", nil)
	if n := len(owner.must(200, "GET", "/api/v1/items", nil)["items"].([]any)); n != 1 {
		t.Fatalf("unread %d", n)
	}
	owner.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": 1 << 40})
	if n := len(owner.must(200, "GET", "/api/v1/items", nil)["items"].([]any)); n != 0 {
		t.Fatalf("unread after all read %d", n)
	}
	if n := len(owner.must(200, "GET", "/api/v1/items?show=all&limit=1", nil)["items"].([]any)); n != 1 {
		t.Fatalf("page %d", n)
	}

	// OPML out and in.
	w, _ := owner.call("GET", "/api/v1/opml", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `xmlUrl="`+feeds.URL+`/feed.xml"`) {
		t.Fatalf("opml %d %s", w.Code, w.Body)
	}
	imported := owner.must(200, "POST", "/api/v1/opml", `<opml version="2.0"><body><outline text="News"><outline text="X" xmlUrl="https://x.example/feed"/></outline>
<outline text="bad" xmlUrl="file:///etc/passwd"/></body></opml>`)
	if imported["added"].(float64) != 1 || imported["skipped"].(float64) != 1 {
		t.Fatalf("import %v", imported)
	}

	// Out and in again, with the address in any case.
	owner.must(204, "POST", "/api/v1/signout", nil)
	owner.must(401, "GET", "/api/v1/items", nil)
	owner.must(401, "POST", "/api/v1/signin", map[string]string{"email": "ada@example.com", "password": "wrong password"})
	owner.must(401, "POST", "/api/v1/signin", map[string]string{"email": "bo@example.com", "password": "a long password"})
	owner.must(200, "POST", "/api/v1/signin", map[string]string{"email": "ADA@example.com", "password": "a long password"})

	// Unfollowing leaves what was kept.
	owner.must(204, "DELETE", "/api/v1/sources/"+src["id"].(string), nil)
	if n := len(owner.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any)); n != 1 {
		t.Fatalf("kept after unfollow %d", n)
	}
}

func TestPrivateAddressesAreRefused(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.Fetcher.Client = outbound.New("test", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	_, out := b.call("POST", "/api/v1/sources", map[string]string{"url": "http://127.0.0.1:9/feed"})
	if out["error"].(map[string]any)["code"] != "private_address" {
		t.Fatalf("%v", out)
	}
}

func TestDemo(t *testing.T) {
	s := newServer(t, "https://demo-read.open-todo.app", true)
	b := &browser{t: t, s: s}
	b.must(403, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(403, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "x"})
	b.must(401, "GET", "/api/v1/sources", nil)
	me := b.must(200, "POST", "/api/v1/demo", nil)["me"].(map[string]any)
	if me["demo"] != true {
		t.Fatalf("%v", me)
	}
	if st := b.must(200, "GET", "/api/v1/status", nil); st["me"] == nil || st["demo"] != true || st["setup"] != false {
		t.Fatalf("status %v", st)
	}
	if n := len(b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)); n != len(DemoSources) {
		t.Fatalf("sources %d", n)
	}
	b.must(403, "POST", "/api/v1/sources", map[string]string{"url": "https://example.com/feed"})
	b.must(403, "POST", "/api/v1/opml", "<opml/>")
	b.must(403, "POST", "/api/v1/password", map[string]string{"old": "", "new": "a long password"})
	b.must(403, "POST", "/api/v1/watchers", map[string]string{"words": "go", "hook": "https://ntfy.sh/x"})
	b.must(201, "POST", "/api/v1/watchers", map[string]string{"words": "go"})
	if s := newServer(t, "http://localhost:8080", false); true {
		(&browser{t: t, s: s}).must(404, "POST", "/api/v1/demo", nil)
	}
}
