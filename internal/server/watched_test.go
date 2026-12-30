package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// A shop's page: its price and stock are what the test says.
func aShop(t *testing.T) (*httptest.Server, *atomic.Value) {
	t.Helper()
	said := &atomic.Value{}
	said.Store("49.00|Sold out")
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/lamp" {
			fmt.Fprint(w, `<title>App</title><div id="root"></div>`)
			return
		}
		price, stock, _ := strings.Cut(said.Load().(string), "|")
		fmt.Fprintf(w, `<title>Lamp</title><meta property="og:price:amount" content="%s"><meta property="og:price:currency" content="EUR">
			<main><h1>A lamp of brass</h1><p>€%s</p><p class="stock">%s</p></main>`, price, price, stock)
	}))
	t.Cleanup(site.Close)
	return site, said
}

func TestWatchingAPage(t *testing.T) {
	site, said := aShop(t)
	service := newPushService(t)
	s := newServer(t, "http://localhost:8080", false)
	s.Fetcher.LookWait = time.Nanosecond
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	there := allow(t, s, b, service)
	at := site.URL + "/lamp"

	p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": at, "watch": "page"})["preview"].(map[string]any)
	if parts := p["parts"].([]any); p["watch"] != "price" || len(parts) != 2 || parts[0].(map[string]any)["text"] != "€49" || p["following"] != false {
		t.Fatalf("preview %v", p)
	}
	p = b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": at, "words": "sold out"})["preview"].(map[string]any)
	stock := p["watch"].(string)
	if first := p["parts"].([]any)[0].(map[string]any); first["text"] != "Sold out" || !strings.Contains(stock, "p.stock") {
		t.Fatalf("a piece %v", p)
	}
	for code, body := range map[string]map[string]string{
		"no_words": {"url": at, "words": "free of charge"},
		"no_text":  {"url": site.URL + "/app", "watch": "page"},
	} {
		if out := b.must(422, "POST", "/api/v1/sources/preview", body); !strings.Contains(fmt.Sprint(out), code) {
			t.Errorf("%s: %v", code, out)
		}
	}
	for _, body := range []map[string]string{{"url": at, "watch": "p:has(b)"}, {"url": at, "watch": "h6"}, {"url": at, "watch": "page", "list": "a"}, {"url": site.URL + "/app", "watch": "page"}} {
		b.must(422, "POST", "/api/v1/sources", body)
	}

	src := b.must(201, "POST", "/api/v1/sources", map[string]any{"url": at, "watch": "price", "folder": "Home", "notify": true})["source"].(map[string]any)
	if src["watch"] != "price" || src["says"] != "€49" || src["notify"] != true || src["folder"] != "Home" || src["lastFetch"] == nil {
		t.Fatalf("source %v", src)
	}
	refresh := func() { b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil) }
	items := func() []any { return b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) }
	refresh()
	if got := items(); len(got) != 0 {
		t.Fatalf("nothing changed: %v", got)
	}
	said.Store("39.00|Sold out")
	refresh()
	got := items()
	if len(got) != 1 || got[0].(map[string]any)["title"] != "€49 → €39" {
		t.Fatalf("a change: %v", got)
	}
	if one := only(t, b.must(200, "GET", "/api/v1/sources", nil)); one["says"] != "€39" || one["care"] != nil {
		t.Fatalf("after it %v", one)
	}
	// It is a whole article: its page, which is the shop's, is not read in its place.
	id := fmt.Sprintf("%.0f", got[0].(map[string]any)["id"].(float64))
	if page, content := item(b.must(200, "GET", "/api/v1/items/"+id, nil)); page != "" || !strings.Contains(content, "<del>€49</del> <ins>€39</ins>") {
		t.Fatalf("page %q content %q", page, content)
	}
	if err := s.tellPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	if pushes, _ := service.taken(t, there); len(pushes) != 1 || !strings.Contains(fmt.Sprintf("%+v", pushes[0]), "€49 → €39") {
		t.Fatalf("told %+v", pushes)
	}

	// Another part, chosen by an agent: the same source, and what it says now is no change.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "preview_source", map[string]any{"url": at, "words": "sold out"}); failed || !strings.Contains(fmt.Sprint(out), "followed:price") {
		t.Fatalf("preview_source: %v", out)
	}
	if out, failed := tool(t, agent, "follow_source", map[string]any{"url": at, "watch": stock}); failed {
		t.Fatalf("follow_source: %v", out)
	}
	refresh()
	said.Store("35.00|In stock")
	refresh()
	if got := items(); len(got) != 2 || got[0].(map[string]any)["title"] != "Sold out → In stock" {
		t.Fatalf("the other part: %v", got)
	}

	// It goes out with the OPML file, and comes back in.
	w, _ := b.call("GET", "/api/v1/opml", nil)
	other := newServer(t, "http://localhost:8080", false)
	c := &browser{t: t, s: other}
	c.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	c.must(200, "POST", "/api/v1/opml", w.Body.String())
	if got := only(t, c.must(200, "GET", "/api/v1/sources", nil)); got["watch"] != stock || got["url"] != at {
		t.Fatalf("imported %v\n%s", got, w.Body)
	}

	stranger := &browser{t: t, s: s}
	stranger.must(401, "POST", "/api/v1/sources", map[string]string{"url": at, "watch": "page"})
	stranger.must(401, "POST", "/api/v1/sources/preview", map[string]string{"url": at, "watch": "page"})
}

func TestTheDemoWatchesNoPage(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "POST", "/api/v1/sources/preview", map[string]string{"url": DemoSources[0].URL, "watch": "page"})
	b.must(403, "POST", "/api/v1/sources", map[string]string{"url": DemoSources[0].URL, "watch": "page"})
}

func TestAPrivatePageIsNotWatched(t *testing.T) {
	site, _ := aShop(t)
	s := newServer(t, "http://localhost:8080", false)
	s.Client = outbound.New("test", false)
	s.Fetcher.Client = s.Client
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(403, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/lamp", "watch": "page"})
}
