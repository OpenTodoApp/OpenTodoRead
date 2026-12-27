package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const secretPassword = "low tide at nine"

// closedSite is a site whose every address wants a name and a password, and a site beside it that is told if it is ever
// given them.
type closedSite struct {
	*httptest.Server
	elsewhere *httptest.Server
	mu        sync.Mutex
	password  string
	leaked    atomic.Bool
}

func (c *closedSite) change(password string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.password = password
}

func newClosedSite(t *testing.T) *closedSite {
	t.Helper()
	c := &closedSite{password: secretPassword}
	c.elsewhere = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			c.leaked.Store(true)
		}
		if r.URL.Path == "/feed" { // an open address that leads to the closed site
			http.Redirect(w, r, c.URL+"/feed", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		fmt.Fprint(w, "a picture")
	}))
	t.Cleanup(c.elsewhere.Close)
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		want := c.password
		c.mu.Unlock()
		if name, password, _ := r.BasicAuth(); name != "ann" || password != want {
			w.Header().Set("WWW-Authenticate", `Basic realm="quay"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/feed":
			fmt.Fprintf(w, `<rss version="2.0"><channel><title>Closed</title><item><title>One</title><guid>1</guid><link>%[1]s/one</link>
				<pubDate>%[3]s</pubDate><enclosure url="%[1]s/one.mp3" type="audio/mpeg" length="5"/>
				<description><![CDATA[The harbour wakes before […] <img src="%[1]s/in.png"><img src="%[2]s/out.png">]]></description></item></channel></rss>`,
				c.URL, c.elsewhere.URL, time.Now().UTC().Format(time.RFC1123Z))
		case "/in.png":
			w.Header().Set("Content-Type", "image/png")
			fmt.Fprint(w, "a picture")
		case "/one.mp3":
			w.Header().Set("Content-Type", "audio/mpeg")
			fmt.Fprint(w, "sound")
		default:
			fmt.Fprint(w, pageBody)
		}
	}))
	t.Cleanup(c.Close)
	return c
}

func signedUp(t *testing.T, s *Server) *browser {
	t.Helper()
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	return b
}

func TestASourceWithANameAndPassword(t *testing.T) {
	s, site := newServer(t, "http://localhost:8080", false), newClosedSite(t)
	b := signedUp(t, s)
	login := map[string]string{"name": "ann", "password": secretPassword}
	feed := site.URL + "/feed"

	// Asked for only when the site wants them, with the address that does, also after a redirect.
	for _, address := range []string{feed, site.elsewhere.URL + "/feed"} {
		for _, route := range []string{"/api/v1/sources/preview", "/api/v1/sources"} {
			out := b.must(422, "POST", route, map[string]any{"url": address})["error"].(map[string]any)
			if out["code"] != "login_wanted" || out["url"] != feed {
				t.Fatalf("%s %s: %v", route, address, out)
			}
		}
	}
	// Given with an address of another site they are that one's, and do not follow the redirect.
	if out := b.must(422, "POST", "/api/v1/sources", map[string]any{"url": site.elsewhere.URL + "/feed", "login": login}); !strings.Contains(fmt.Sprint(out), "login_wanted") {
		t.Fatalf("redirected: %v", out)
	}
	site.leaked.Store(false)
	if out := b.must(422, "POST", "/api/v1/sources/preview", map[string]any{"url": feed, "login": map[string]string{"name": "ann", "password": "wrong"}}); !strings.Contains(fmt.Sprint(out), "login_refused") {
		t.Fatalf("a wrong password: %v", out)
	}
	for _, bad := range []map[string]string{{"name": "", "password": ""}, {"name": "a:b", "password": "x"}, {"name": "a", "password": "x\ny"}, {"name": strings.Repeat("a", 501)}} {
		b.must(400, "POST", "/api/v1/sources/preview", map[string]any{"url": feed, "login": bad})
	}

	p := b.must(200, "POST", "/api/v1/sources/preview", map[string]any{"url": feed, "login": login})["preview"].(map[string]any)
	if p["title"] != "Closed" {
		t.Fatalf("preview %v", p)
	}
	src := b.must(201, "POST", "/api/v1/sources", map[string]any{"url": feed, "login": login})["source"].(map[string]any)
	id := src["id"].(string)
	if src["login"] != "kept" || src["url"] != feed {
		t.Fatalf("source %v", src)
	}
	if got := only(t, b.must(200, "POST", "/api/v1/sources/"+id+"/refresh", nil)); got["error"] != nil {
		t.Fatalf("refresh: %v", got)
	}
	// Known now, it is looked at again with what is kept.
	b.must(200, "POST", "/api/v1/sources/preview", map[string]any{"url": feed})

	// The page, the images and the sound of its articles, from its own site; another site gets nothing.
	it := b.must(200, "GET", "/api/v1/items?show=all&source="+id, nil)["items"].([]any)[0].(map[string]any)
	at := fmt.Sprintf("/api/v1/items/%.0f", it["id"])
	_, html := item(b.must(200, "GET", at, nil))
	images := strings.Split(html, `src="`)[1:]
	if len(images) != 2 {
		t.Fatalf("images in %s", html)
	}
	for _, img := range images {
		img, _, _ = strings.Cut(img, `"`)
		img = strings.ReplaceAll(img, "&amp;", "&")
		if w, _ := b.call("GET", img, nil); w.Code != 200 || w.Body.String() != "a picture" {
			t.Fatalf("%s: %d %s", img, w.Code, w.Body)
		}
		if w, _ := b.call("GET", strings.Split(img, "&f=")[0], nil); w.Code != 404 {
			t.Fatalf("without its source the signature still holds: %d", w.Code)
		}
	}
	if w, _ := b.call("GET", at+"/audio", nil); w.Code != 200 || w.Body.String() != "sound" {
		t.Fatalf("sound: %d %s", w.Code, w.Body)
	}
	if page, _ := item(b.must(200, "POST", at+"/page", nil)); page != "read" {
		t.Fatalf("page %q", page)
	}
	if site.leaked.Load() {
		t.Fatal("another site was given the password")
	}

	// The site changes the password: the source says so, and a wrong new one changes nothing.
	site.change("high tide")
	if out := b.must(422, "POST", "/api/v1/sources/"+id+"/refresh", nil); !strings.Contains(fmt.Sprint(out), "login_refused") {
		t.Fatalf("refresh: %v", out)
	}
	if got := only(t, b.must(200, "GET", "/api/v1/sources", nil)); got["login"] != "refused" || got["care"] != "broken" {
		t.Fatalf("source %v", got)
	}
	b.must(422, "PUT", "/api/v1/sources/"+id+"/login", login)
	if got := only(t, b.must(200, "PUT", "/api/v1/sources/"+id+"/login", map[string]string{"name": "ann", "password": "high tide"})); got["login"] != "kept" || got["error"] != nil {
		t.Fatalf("source %v", got)
	}

	// The export leaves them out and says so.
	w, _ := b.call("GET", "/api/v1/opml", nil)
	if out := w.Body.String(); !strings.Contains(out, "a name and a password: 1") || strings.Contains(out, "tide") {
		t.Fatalf("export %s", out)
	}

	// Forgotten, the source asks for them again; unfollowed, they go at once.
	if got := only(t, b.must(200, "DELETE", "/api/v1/sources/"+id+"/login", nil)); got["login"] != nil {
		t.Fatalf("source %v", got)
	}
	b.must(422, "POST", "/api/v1/sources/"+id+"/refresh", nil)
	if got := only(t, b.must(200, "GET", "/api/v1/sources", nil)); got["login"] != "wanted" {
		t.Fatalf("source %v", got)
	}
	// Written in the address, they are taken out of it.
	inside := strings.Replace(feed, "http://", "http://ann:high%20tide@", 1)
	if got := b.must(201, "POST", "/api/v1/sources", map[string]any{"url": inside})["source"].(map[string]any); got["url"] != feed || got["login"] != "kept" && got["login"] != "wanted" {
		t.Fatalf("source %v", got)
	}
	if l, err := s.Store.SourceLogin(id); err != nil || l == nil || l.Password != "high tide" {
		t.Fatalf("kept %v %v", l, err)
	}
	b.must(204, "DELETE", "/api/v1/sources/"+id, nil)
	if l, err := s.Store.SourceLogin(id); err != nil || l != nil {
		t.Fatalf("after unfollowing: %v %v", l, err)
	}
	b.must(404, "PUT", "/api/v1/sources/"+id+"/login", map[string]string{"name": "ann", "password": "high tide"})
	b.must(404, "DELETE", "/api/v1/sources/nothing/login", nil)
}

func TestTheNameAndPasswordStayInTheSecrets(t *testing.T) {
	s, site := newServer(t, "http://localhost:8080", false), newClosedSite(t)
	b := signedUp(t, s)
	id := b.must(201, "POST", "/api/v1/sources", map[string]any{"url": site.URL + "/feed", "login": map[string]string{"name": "ann", "password": secretPassword}})["source"].(map[string]any)["id"].(string)
	for _, path := range []string{"/api/v1/sources", "/api/v1/health", "/api/v1/opml", "/api/v1/items?show=all"} {
		if w, _ := b.call("GET", path, nil); w.Code != 200 || strings.Contains(w.Body.String(), secretPassword) {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
	dir := s.Store.Dir()
	files, _ := filepath.Glob(filepath.Join(dir, "read.db*"))
	for _, f := range files {
		if raw, err := os.ReadFile(f); err != nil || strings.Contains(string(raw), secretPassword) {
			t.Errorf("%s holds the password (%v)", f, err)
		}
	}
	kept := filepath.Join(dir, "secrets", "sources.json")
	if st, err := os.Stat(kept); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("the secrets file: %v %v", st, err)
	}

	// Those of a source no longer followed go when the server starts.
	raw, err := os.ReadFile(kept)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(kept, []byte(strings.Replace(string(raw), "{", `{"gone":"{}",`, 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := s.Store.Close(); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	raw, _ = os.ReadFile(kept)
	if l, err := st.SourceLogin(id); err != nil || l == nil || strings.Contains(string(raw), "gone") {
		t.Errorf("after a start: %v %v", l, err)
	}
}

func TestAnAgentGivesANameAndPassword(t *testing.T) {
	s, site := newServer(t, "http://localhost:8080", false), newClosedSite(t)
	b := signedUp(t, s)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	feed, login := site.URL+"/feed", map[string]string{"name": "ann", "password": secretPassword}
	if out, failed := tool(t, agent, "follow_source", map[string]any{"url": feed}); !failed || !strings.Contains(fmt.Sprint(out), feed) {
		t.Fatalf("without: %v", out)
	}
	if out, failed := tool(t, agent, "preview_source", map[string]any{"url": feed, "login": login}); failed {
		t.Fatalf("preview: %v", out)
	}
	out, failed := tool(t, agent, "follow_source", map[string]any{"url": feed, "login": login})
	if failed || strings.Contains(fmt.Sprint(out), secretPassword) {
		t.Fatalf("follow: %v", out)
	}
	id := only(t, b.must(200, "GET", "/api/v1/sources", nil))["id"]
	if out, failed := tool(t, agent, "set_source_login", map[string]any{"id": id}); !failed {
		t.Fatalf("neither: %v", out)
	}
	if out, failed := tool(t, agent, "set_source_login", map[string]any{"id": id, "login": map[string]string{"name": "ann", "password": "wrong"}}); !failed {
		t.Fatalf("wrong: %v", out)
	}
	if out, failed := tool(t, agent, "set_source_login", map[string]any{"id": id, "login": login}); failed {
		t.Fatalf("right: %v", out)
	}
	if out, failed := tool(t, agent, "set_source_login", map[string]any{"id": id, "forget": true}); failed {
		t.Fatalf("forget: %v", out)
	}
	if got := only(t, b.must(200, "GET", "/api/v1/sources", nil)); got["login"] != nil {
		t.Fatalf("source %v", got)
	}
}

func TestSourceLoginsSignedOutAndOnTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	for _, method := range []string{"PUT", "DELETE"} {
		if w := do(s, method, "/api/v1/sources/x/login", "http://localhost:8080"); w.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out: %d", method, w.Code)
		}
	}
	demo := newServer(t, "http://localhost:8080", true)
	if err := demo.changeLogin(t.Context(), "x", &login{Name: "a"}); err != errDemo {
		t.Errorf("the demo: %v", err)
	}
	if _, err := demo.follow(t.Context(), following{URL: DemoSources[0].URL, Login: &login{Name: "a"}}); err != errDemo {
		t.Errorf("following on the demo: %v", err)
	}
}

// An app has one field for the address: the name and password go in it, and never come back.
func TestAnAppFollowsWithANameAndPassword(t *testing.T) {
	_, _, app, password := withApp(t)
	app.signIn(password)
	site := newClosedSite(t)
	add := func(login string) string {
		return app.must(200, "POST", "/reader/api/0/subscription/quickadd",
			url.Values{"quickadd": {strings.Replace(site.URL, "://", "://"+login, 1) + "/feed"}})
	}
	if out := add(""); !strings.Contains(out, `"numResults":0`) || !strings.Contains(out, "asks for a name") {
		t.Errorf("without a login: %s", out)
	}
	if out := add("ann:wrong-one@"); !strings.Contains(out, `"numResults":0`) || strings.Contains(out, "wrong-one") {
		t.Errorf("a wrong one: %s", out)
	}
	if out := add("ann:" + url.PathEscape(secretPassword) + "@"); !strings.Contains(out, `"numResults":1`) || strings.Contains(out, "low") {
		t.Errorf("the right one: %s", out)
	}
	if out := app.must(200, "GET", "/reader/api/0/subscription/list?output=json", nil); !strings.Contains(out, "/feed") || strings.Contains(out, "low") {
		t.Errorf("the list: %s", out)
	}
}

func TestWithoutLogin(t *testing.T) {
	for in, want := range map[string]string{
		"https://ann:pw@quay.example/feed?a=b@c": "https://quay.example/feed?a=b@c",
		"ann:p@w@quay.example":                   "quay.example",
		"https://quay.example/@ann":              "https://quay.example/@ann",
		"not an address":                         "not an address",
	} {
		if got := withoutLogin(in); got != want {
			t.Errorf("%s: %s, not %s", in, got, want)
		}
	}
}

// The name in @name@server says whose posts to follow; it is not one to sign in to the server with.
func TestAnAccountIsNotALogin(t *testing.T) {
	address, login, err := (&Server{}).loginFor(t.Context(), "@ada@social.example", nil)
	if address != "@ada@social.example" || login != nil || err != nil {
		t.Errorf("%q, %v, %v", address, login, err)
	}
}
