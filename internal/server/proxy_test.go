package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// far.test answers only through the proxy: no name server knows it, and the proxy's lookup says it is public.
func farSites(_ context.Context, _, host string) ([]netip.Addr, error) {
	if host == "far.test" {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	ip, err := netip.ParseAddr(host)
	return []netip.Addr{ip}, err
}

// aProxy stands for the owner's proxy and for the site behind it: a feed that cuts its article, its page and an image.
func aProxy(t *testing.T) (*url.URL, *atomic.Int32) {
	t.Helper()
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if r.URL.Host != "far.test" {
			t.Errorf("the proxy was asked for %s", r.URL)
		}
		switch r.URL.Path {
		case "/feed":
			fmt.Fprintf(w, `<rss version="2.0"><channel><title>Far</title><item><title>One</title><guid>1</guid><link>http://far.test/one</link>
				<pubDate>%s</pubDate><description>The harbour wakes before […]</description></item></channel></rss>`, time.Now().UTC().Format(time.RFC1123Z))
		case "/quay.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			fmt.Fprint(w, "a picture")
		default:
			fmt.Fprint(w, pageBody)
		}
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	return u, &asked
}

func only(t *testing.T, answer map[string]any) map[string]any {
	t.Helper()
	list := answer["sources"].([]any)
	if len(list) != 1 {
		t.Fatalf("sources %v", list)
	}
	return list[0].(map[string]any)
}

func TestASourceThroughTheProxy(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	add := map[string]string{"url": "http://far.test/feed"}

	// Without a proxy the site is out of reach, and there is nothing to choose.
	b.must(502, "POST", "/api/v1/sources", add)
	if b.must(200, "GET", "/api/v1/fetching", nil)["proxy"] != false {
		t.Fatal("a proxy no one named")
	}

	address, proxy := aProxy(t)
	client := outbound.New("test", true)
	client.Lookup = farSites
	client.Through(address)
	s.Client, s.Fetcher.Client = client, client
	if b.must(200, "GET", "/api/v1/fetching", nil)["proxy"] != true {
		t.Fatal("the proxy is not offered")
	}

	// A site that does not answer the server is tried through the proxy, and the source remembers it.
	src := b.must(201, "POST", "/api/v1/sources", add)["source"].(map[string]any)
	if src["proxy"] != true {
		t.Fatalf("source %v", src)
	}
	id := src["id"].(string)
	if got := only(t, b.must(200, "POST", "/api/v1/sources/"+id+"/refresh", nil)); got["error"] != nil {
		t.Fatalf("refresh: %v", got["error"])
	}

	// Its articles' pages and their images come the same way.
	item := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)[0].(map[string]any)
	full := b.must(200, "POST", fmt.Sprintf("/api/v1/items/%.0f/page", item["id"]), nil)["item"].(map[string]any)
	html := full["content"].(string)
	_, img, ok := strings.Cut(html, `src="/api/v1/image`)
	if !ok {
		t.Fatalf("no image in %s", html)
	}
	img, _, _ = strings.Cut(img, `"`)
	if w, _ := b.call("GET", "/api/v1/image"+strings.ReplaceAll(img, "&amp;", "&"), nil); w.Code != 200 || w.Body.String() != "a picture" {
		t.Fatalf("image: %d %s", w.Code, w.Body)
	}

	// Directly again, it fails and says so; through the proxy again, it is due at once.
	bulk := func(on bool) map[string]any {
		return only(t, b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{id}, "proxy": on}))
	}
	before := proxy.Load()
	if bulk(false)["proxy"] != false {
		t.Fatal("still through the proxy")
	}
	b.must(502, "POST", "/api/v1/sources/"+id+"/refresh", nil)
	if proxy.Load() != before {
		t.Fatal("a direct source used the proxy")
	}
	if due, _ := s.Store.DueSources(t.Context(), s.Now(), 10); len(due) != 0 {
		t.Fatalf("due %v", due)
	}
	if bulk(true)["proxy"] != true {
		t.Fatal("not through the proxy")
	}
	if due, _ := s.Store.DueSources(t.Context(), s.Now(), 10); len(due) != 1 || !due[0].Proxy {
		t.Fatalf("due %v", due)
	}

	// A proxy that is gone is named.
	gone := outbound.New("test", true)
	gone.Lookup = farSites
	gone.Through(&url.URL{Scheme: "http", Host: "127.0.0.1:1"})
	s.Client, s.Fetcher.Client = gone, gone
	if out := b.must(502, "POST", "/api/v1/sources/"+id+"/refresh", nil); !strings.Contains(fmt.Sprint(out), "OTR_PROXY") {
		t.Errorf("a proxy that is gone: %v", out)
	}
}

func TestChoosingAProxyThatIsNotThere(t *testing.T) {
	s, b, _, _, src := cutReader(t)
	b.must(409, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "proxy": true})
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "proxy": false})
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "proxy": false, "weight": 1})
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "change_sources", map[string]any{"ids": []string{src}, "proxy": true}); !failed {
		t.Errorf("an agent chose a proxy that is not there: %v", out)
	}
}

func TestTheDemoChoosesNoProxy(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	no := false
	if err := s.changeSources(t.Context(), bulkChange{IDs: []string{"x"}, Proxy: &no}); err != errDemoChange {
		t.Errorf("got %v", err)
	}
}
