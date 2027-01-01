package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// tidyFeed is a feed about one thing, with articles n a day.
func tidyFeed(name, link, about string, n int) string {
	var items strings.Builder
	for i := range n {
		fmt.Fprintf(&items, `<item><title>%s %d</title><guid>%s%d</guid><link>%s/%d</link><pubDate>%s</pubDate><description>%s</description></item>`,
			about, i, name, i, link, i, time.Now().Add(-time.Duration(i)*time.Hour).UTC().Format(time.RFC1123Z), strings.Repeat(about+". ", 4))
	}
	return fmt.Sprintf(`<rss version="2.0"><channel><title>%s</title><link>%s</link><description>%s</description>%s</channel></rss>`, name, link, about, items.String())
}

func TestMendASource(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	moved, down, away := false, false, false
	var site, other *httptest.Server
	other = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, tidyFeed("Parked", other.URL, "Cheap watches", 2))
	}))
	t.Cleanup(other.Close)
	site = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case down:
			http.Error(w, "down", http.StatusInternalServerError)
		case r.URL.Path == "/old.xml" && !moved || r.URL.Path == "/new.xml" && moved:
			_, _ = fmt.Fprint(w, tidyFeed("Tide", site.URL, "Low tide at the quay", 3))
		case r.URL.Path == "/" && away:
			_, _ = fmt.Fprintf(w, `<html><head><link rel="alternate" type="application/rss+xml" href="http://localhost:%s/feed"></head></html>`, other.URL[strings.LastIndex(other.URL, ":")+1:])
		case r.URL.Path == "/" && moved:
			_, _ = fmt.Fprint(w, `<html><head><link rel="alternate" type="application/rss+xml" href="/new.xml"></head></html>`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(site.Close)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	id := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/old.xml", "folder": "Sea"})["source"].(map[string]any)["id"].(string)
	mend := func() string {
		out := b.must(200, "POST", "/api/v1/sources/"+id+"/mend", nil)
		return fmt.Sprint(out["outcome"], " ", strings.TrimPrefix(out["url"].(string), site.URL))
	}
	if got := mend(); got != "works /old.xml" {
		t.Fatal(got)
	}
	down = true
	if got := mend(); got != "still /old.xml" {
		t.Fatal(got)
	}
	// The site leads to another one now: that is not the same source.
	down, moved, away = false, true, true
	if got := mend(); got != "still /old.xml" {
		t.Fatal(got)
	}
	away = false
	if got := mend(); got != "moved /new.xml" {
		t.Fatal(got)
	}
	src := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)
	if src["folder"] != "Sea" || src["error"] != nil || src["care"] == "broken" {
		t.Fatalf("after: %v", src)
	}
	if n := len(b.must(200, "GET", "/api/v1/items?show=all&source="+id, nil)["items"].([]any)); n != 3 {
		t.Fatalf("articles after the move: %d", n)
	}
	b.must(404, "POST", "/api/v1/sources/nope/mend", nil)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "mend_source", map[string]any{"id": id}); failed || out["outcome"] != "works" {
		t.Fatalf("mend_source %v", out)
	}
}

func TestNoisyAndLooseSources(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		what := map[string]string{"/stars": "Telescopes photograph distant galaxies and stars", "/space": "Astronomers photograph distant galaxies and stars with telescopes",
			"/bread": "Sourdough bread dough rises in a warm kitchen oven", "/tax": "Income tax forms, deductions and accounting deadlines", "/noise": "Football match score and league table"}[r.URL.Path]
		n := 8
		if r.URL.Path == "/noise" {
			n = 160
		}
		_, _ = fmt.Fprint(w, tidyFeed(r.URL.Path[1:], "https://"+r.URL.Path[1:]+".test", what, n))
	}))
	t.Cleanup(feeds.Close)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	ids := map[string]string{}
	for name, folder := range map[string]string{"stars": "Space", "bread": "Kitchen", "noise": "Sport", "space": "", "tax": ""} {
		ids[name] = b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL + "/" + name, "folder": folder})["source"].(map[string]any)["id"].(string)
	}
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	proposed := fmt.Sprintf("[map[folder:Space sources:[map[id:%s name:space]]]]", ids["space"])
	if got := fmt.Sprint(b.must(200, "GET", "/api/v1/sources/folders", nil)["folders"]); got != proposed {
		t.Fatalf("folders %s", got)
	}
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, failed := tool(t, agent, "propose_folders", nil); failed || fmt.Sprint(out["folders"]) != proposed {
		t.Fatalf("propose_folders %v", out)
	}
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{ids["space"]}, "folder": "Space"})
	if got := b.must(200, "GET", "/api/v1/sources/folders", nil)["folders"].([]any); len(got) != 0 {
		t.Fatalf("after moving: %v", got)
	}

	// 160 articles in 30 days: never read, then, once one is opened, noisy; with less room in the five it is neither.
	s.Now = func() time.Time { return time.Now().Add(8 * 24 * time.Hour) }
	care := func() any {
		for _, x := range b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any) {
			if x := x.(map[string]any); x["id"] == ids["noise"] {
				return x["care"]
			}
		}
		return "not there"
	}
	if got := care(); got != careNever {
		t.Fatalf("none opened: %v", got)
	}
	first := b.must(200, "GET", "/api/v1/items?show=all&source="+ids["noise"], nil)["items"].([]any)[0].(map[string]any)["id"]
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", first), nil)
	if got := care(); got != careNoisy {
		t.Fatalf("one opened: %v", got)
	}
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{ids["noise"]}, "weight": -1})
	if got := care(); got != nil {
		t.Fatalf("with less room: %v", got)
	}
}
