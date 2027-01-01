package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// caringFeeds serves /a, a source that writes daily about whales and cites example.org; /b, quiet for 40 days; and
// /c, a new source about whales.
func caringFeeds(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var items strings.Builder
		item := func(guid, title string, ago time.Duration, body string) {
			fmt.Fprintf(&items, `<item><title>%s</title><guid>%s</guid><link>https://%s.test/%s</link><pubDate>%s</pubDate><description><![CDATA[%s]]></description></item>`,
				title, guid, r.URL.Path[1:], guid, time.Now().Add(-ago).UTC().Format(time.RFC1123Z), body)
		}
		name := map[string]string{"/a": "Whale Notes", "/b": "Old Desk", "/c": "Ocean Daily"}[r.URL.Path]
		for i := range 6 {
			switch r.URL.Path {
			case "/a":
				item(fmt.Sprintf("a%d", i), fmt.Sprintf("Blue whales sing in the ocean %d", i), time.Duration(i)*24*time.Hour,
					`Whales migrate and sing; see <a href="https://www.example.org/x">the study</a> and <a href="https://other.net/">more</a>.`)
			case "/b":
				item(fmt.Sprintf("b%d", i), fmt.Sprintf("Tax forms explained %d", i), time.Duration(40+i)*24*time.Hour, "Forms, offices and stamps.")
			case "/c":
				item(fmt.Sprintf("c%d", i), fmt.Sprintf("Whales sing in the blue ocean %d", i), time.Duration(i)*12*time.Hour,
					strings.Repeat("Whales migrate and sing across the ocean. ", 80)+`<a href="https://example.org/y">source</a>`)
			}
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title><link>https://%s.test/</link><description>All about %s</description>%s</channel></rss>`,
			name, r.URL.Path[1:], name, items.String())
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSourceCare(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := caringFeeds(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	a := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/a", "folder": "Natura"})["source"].(map[string]any)["id"].(string)
	old := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/b"})["source"].(map[string]any)["id"].(string)

	// Each source says how it writes and how it is read; the summary counts the care groups.
	items := b.must(200, "GET", "/api/v1/items?show=all&source="+a, nil)["items"].([]any)
	for _, it := range items[:3] {
		b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", it.(map[string]any)["id"]), nil)
	}
	got := b.must(200, "GET", "/api/v1/sources", nil)
	byID := map[string]map[string]any{}
	for _, x := range got["sources"].([]any) {
		byID[x.(map[string]any)["id"].(string)] = x.(map[string]any)
	}
	if x := byID[a]; x["care"] != "loved" || x["articles30"] != 6.0 || x["opened30"] != 3.0 || len(x["weeks"].([]any)) != 8 || x["weeks"].([]any)[7].(float64) < 5 {
		t.Fatalf("a %v", x)
	}
	if x := byID[old]; x["care"] != "quiet" || x["articles30"] != 0.0 {
		t.Fatalf("old %v", x)
	}
	care := got["care"].(map[string]any)
	if care["all"] != 2.0 || care["folders"] != 1.0 || fmt.Sprint(care["groups"]) != "map[broken:0 loved:1 never:0 noisy:0 quiet:1]" || care["week"].(map[string]any)["opened"] != 3.0 || care["week"].(map[string]any)["few"] != 1.0 {
		t.Fatalf("care %v", care)
	}

	// A source just followed is not said to be never read; after a week it is.
	c := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/c"})["source"].(map[string]any)["id"].(string)
	never := func() any {
		return b.must(200, "GET", "/api/v1/sources", nil)["care"].(map[string]any)["groups"].(map[string]any)[careNever]
	}
	if n := never(); n != 0.0 {
		t.Fatalf("never read on the first day: %v", n)
	}
	s.Now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	if n := never(); n != 1.0 {
		t.Fatalf("never read after a week: %v", n)
	}
	b.must(200, "POST", "/api/v1/sources/"+c+"/refresh", nil)
	b.must(200, "PUT", "/api/v1/sources/"+c+"/every", map[string]int{"every": 60})
	s.Now = time.Now
	b.must(204, "DELETE", "/api/v1/sources/"+c, nil)

	// One change to many: folder, weight, how often, unfollow; never two at once, never more than allowed.
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{a}, "folder": "X", "weight": 1})
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{a}, "weight": 3})
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{}, "unfollow": true})
	b.must(404, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{"nope"}, "folder": "X"})
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{a, old}, "folder": "Tutto"})
	moved := b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{old}, "weight": -2})
	if fmt.Sprint(moved["care"].(map[string]any)["folders"]) != "1" {
		t.Fatalf("folders %v", moved["care"])
	}
	for _, x := range moved["sources"].([]any) {
		x := x.(map[string]any)
		if x["folder"] != "Tutto" || x["id"] == old && x["weight"] != -2.0 {
			t.Fatalf("bulk %v", x)
		}
	}
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{old}, "every": 360})
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{old}, "every": 7})
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{a}, "folder": "Natura"})

	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	// A preview before following: what it is, how much it writes, its last articles, the folder it fits, what it cites.
	p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": feeds.URL + "/c"})["preview"].(map[string]any)
	if p["title"] != "Ocean Daily" || p["following"] != false || p["perDay"].(float64) < 1.5 || p["minutes"].(float64) < 2 || len(p["articles"].([]any)) != 5 {
		t.Fatalf("preview %v", p)
	}
	if p["folder"] != "Natura" || fmt.Sprint(p["alike"]) != "[Whale Notes]" || fmt.Sprint(p["cites"]) != "[map[site:example.org times:6]]" {
		t.Fatalf("preview fit %v", p)
	}
	if p := b.must(200, "POST", "/api/v1/sources/preview", map[string]string{"url": feeds.URL + "/a"})["preview"].(map[string]any); p["following"] != true {
		t.Fatalf("following %v", p)
	}
	if n := len(b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)); n != 2 {
		t.Fatalf("a preview followed something: %d", n)
	}
	b.must(400, "POST", "/api/v1/sources/preview", map[string]string{"url": ""})
	b.must(400, "POST", "/api/v1/sources/preview", map[string]string{"url": "not a site"})
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{old}, "unfollow": true})

	// The same through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "source_care", nil); failed || out["care"].(map[string]any)["all"] != 1.0 {
		t.Fatalf("source_care %v", out)
	}
	if out, failed := tool(t, agent, "preview_source", map[string]any{"url": feeds.URL + "/c"}); failed || out["preview"].(map[string]any)["folder"] != "Natura" {
		t.Fatalf("preview_source %v", out)
	}
	if out, failed := tool(t, agent, "change_sources", map[string]any{"ids": []string{a}, "weight": 1}); failed || out["sources"].([]any)[0].(map[string]any)["weight"] != 1.0 {
		t.Fatalf("change_sources %v", out)
	}
	if _, failed := tool(t, agent, "change_sources", map[string]any{"ids": []string{a}, "weight": 1, "folder": "x"}); !failed {
		t.Fatal("two changes at once")
	}
}
