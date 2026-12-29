package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// newsroom serves a feed of one article and its page, both of which its editors change.
type newsroom struct {
	*httptest.Server
	mu                sync.Mutex
	title, feed, page string
	asked             int
}

func (n *newsroom) set(title, feed, page string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.title, n.feed, n.page = title, feed, page
}

func openNewsroom(t *testing.T, s *Server, title, feed, page string) (n *newsroom, b *browser, item string, refresh func()) {
	n = &newsroom{title: title, feed: feed, page: page}
	out := time.Now().UTC().Add(-time.Hour).Format(time.RFC1123Z)
	n.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.mu.Lock()
		defer n.mu.Unlock()
		if r.URL.Path == "/feed" {
			fmt.Fprintf(w, `<rss version="2.0"><channel><title>Gazette</title><item><title>%s</title><guid>one</guid><link>http://%s/one</link><pubDate>%s</pubDate><description><![CDATA[%s]]></description></item></channel></rss>`,
				n.title, r.Host, out, n.feed)
			return
		}
		n.asked++
		if n.page == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "<html><body><article>"+n.page+"</article></body></html>")
	}))
	t.Cleanup(n.Close)
	b = &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": n.URL + "/feed"})["source"].(map[string]any)["id"].(string)
	refresh = func() { t.Helper(); b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil) }
	it := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)[0].(map[string]any)
	return n, b, "/api/v1/items/" + fmt.Sprint(it["id"]), refresh
}

const fire = "<p>Ten people were hurt in the fire at the old mill, the mayor said on Monday morning, and the road to the station stays closed.</p>" +
	"<p>The mill has been empty since the winter of 2019, and nobody has said what will become of it, although the town has asked for years.</p>" +
	"<p>The fire brigade of three towns worked through the night, and the last of its engines left the place at about seven.</p>"

// marked is a list of changes as one text, as the command line writes them.
func marked(v map[string]any) string {
	var out []string
	line := func(parts []any) {
		var b strings.Builder
		for _, p := range parts {
			p := p.(map[string]any)
			switch p["change"] {
			case "removed":
				fmt.Fprintf(&b, "[-%s-]", p["text"])
			case "added":
				fmt.Fprintf(&b, "{+%s+}", p["text"])
			default:
				fmt.Fprint(&b, p["text"])
			}
		}
		out = append(out, b.String())
	}
	if title, ok := v["title"].([]any); ok {
		line(title)
	}
	for _, p := range v["paragraphs"].([]any) {
		line(p.(map[string]any)["parts"].([]any))
	}
	return strings.Join(out, "\n")
}

func TestWhatChangedInAnArticle(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	n, b, at, refresh := openNewsroom(t, s, "Fire at the mill, 10 hurt", fire+"<p>Comments: 3</p>", "")
	get := func(query string) map[string]any { t.Helper(); return b.must(200, "GET", at+"/changes"+query, nil) }
	edited := func() bool { return b.must(200, "GET", at, nil)["item"].(map[string]any)["edited"] != nil }

	if v := get(""); edited() || len(v["versions"].([]any)) != 0 || marked(v) != "" {
		t.Fatalf("never edited: %v", v)
	}
	// What only counts something is no edit.
	n.set("Fire at the mill, 10 hurt", fire+"<p>Comments: 41</p>", "")
	refresh()
	if edited() {
		t.Fatal("a count of comments is an edit")
	}

	twelve := strings.Replace(fire, "Ten people", "Twelve people", 1)
	n.set("Fire at the mill, 12 hurt", twelve, "")
	refresh()
	first := get("")
	if want := "Fire at the mill, [-10-]{+12+} hurt\n[-Ten-]{+Twelve+} people were hurt in the fire at the old mill"; !edited() || !strings.HasPrefix(marked(first), want) {
		t.Fatalf("edited: %s", marked(first))
	}
	// A second edit is told from the first text, and from the one between.
	n.set("Fire at the mill, 12 hurt", twelve+"<p>An earlier version of this article gave another number of people hurt.</p>", "")
	refresh()
	all := get("")
	versions := all["versions"].([]any)
	if len(versions) != 2 || !strings.Contains(marked(all), "[-Ten-]") || !strings.Contains(marked(all), "{+An earlier version") {
		t.Fatalf("two edits: %v %s", versions, marked(all))
	}
	last := fmt.Sprint(versions[1].(map[string]any)["id"])
	if v := get("?from=" + last); strings.Contains(marked(v), "Ten") || !strings.Contains(marked(v), "{+An earlier version") {
		t.Fatalf("since the last: %s", marked(v))
	}
	// Agents see the same.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	id := atoi(t, at[strings.LastIndexByte(at, '/')+1:])
	if got, isErr := tool(t, agent, "article_changes", map[string]any{"id": id}); isErr || got["title"] != "Fire at the mill, [-10-]{+12+} hurt" ||
		!strings.HasPrefix(got["changed"].([]any)[0].(string), "[-Ten-]{+Twelve+} people") {
		t.Fatalf("article_changes %v", got)
	}
	if got, _ := tool(t, agent, "read_article", map[string]any{"id": id}); got["edited"] == nil {
		t.Fatalf("read_article does not say it was edited: %v", got)
	}
	if _, isErr := tool(t, agent, "article_changes", map[string]any{"id": 999999}); !isErr {
		t.Fatal("the changes of no article")
	}

	// Back to what it was: nothing changed after all.
	n.set("Fire at the mill, 10 hurt", fire+"<p>Comments: 50</p>", "")
	refresh()
	if v := get(""); edited() || len(v["versions"].([]any)) != 0 {
		t.Fatalf("taken back: %v", v)
	}

	b.must(404, "GET", at+"/changes?from=999", nil)
	b.must(400, "GET", at+"/changes?from=x", nil)
	b.must(404, "GET", "/api/v1/items/999999/changes", nil)
	(&browser{t: t, s: s}).must(401, "GET", at+"/changes", nil)
}

// An article read from its page is looked at again the day after, when the person opened it.
func TestAPageIsLookedAtAgain(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Now()
	s.Now = func() time.Time { return now }
	const cut = "Ten people were hurt in the fire at the old mill […]"
	n, b, at, refresh := openNewsroom(t, s, "Fire at the mill", cut, fire)
	look := func(asked int) {
		t.Helper()
		if err := s.lookAgain(t.Context(), 0); err != nil {
			t.Fatal(err)
		}
		if n.asked != asked {
			t.Fatalf("the page was asked for %d times, not %d", n.asked, asked)
		}
	}
	changed := func() string { t.Helper(); return marked(b.must(200, "GET", at+"/changes", nil)) }

	b.must(200, "GET", at, nil)
	b.must(200, "POST", at+"/page", nil)
	b.must(204, "PATCH", at, map[string]any{"place": 40})
	n.set("Fire at the mill", cut, strings.Replace(fire, "Ten people", "Twelve people", 1))
	now = now.Add(23 * time.Hour)
	look(1)
	now = now.Add(2 * time.Hour)
	look(2)
	if got := changed(); !strings.HasPrefix(got, "[-Ten-]{+Twelve+} people") || strings.Contains(got, "\n") {
		t.Fatalf("the page changed: %q", got)
	}
	it := b.must(200, "GET", at, nil)["item"].(map[string]any)
	if !strings.Contains(it["content"].(string), "Twelve people") || it["edited"] == nil || it["place"] == nil {
		t.Fatalf("after: %v", it)
	}
	now = now.Add(48 * time.Hour)
	look(2) // once

	// Its feed says that it changed: at once, and a page that says much less (a wall) changes nothing.
	n.set("Fire at the mill, updated", cut, "<p>Ten people were hurt in the fire at the old mill. Subscribe to read the rest of this article and all the others.</p>")
	refresh()
	look(3)
	if got := changed(); got != "Fire at the mill{+, updated+}\n[-Ten-]{+Twelve+}"+strings.SplitN(strings.TrimPrefix(fire, "<p>Ten"), "</p>", 2)[0] {
		t.Fatalf("after the wall: %q", got)
	}

	// The feed's text is not told from the page's.
	b.must(200, "DELETE", at+"/page", nil)
	if got := changed(); got != "" {
		t.Fatalf("the feed's text against the page's: %q", got)
	}
	now = now.Add(48 * time.Hour)
	look(3)
}

// The page of an article that nobody chose is left alone.
func TestAPageNobodyOpenedIsNotLookedAtAgain(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Now()
	s.Now = func() time.Time { return now }
	n, b, _, _ := openNewsroom(t, s, "Fire at the mill", "Ten people were hurt […]", fire)
	src := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["id"]
	b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []any{src}, "pages": "always"})
	if done, err := s.pagesPass(t.Context(), 0); err != nil || done != 1 {
		t.Fatalf("%d pages read, %v", done, err)
	}
	now = now.Add(48 * time.Hour)
	if err := s.lookAgain(t.Context(), 0); err != nil || n.asked != 1 {
		t.Fatalf("asked %d times, %v", n.asked, err)
	}
}
