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

const pageBody = `<html><body><nav><p>Home, about, and every other page of this blog.</p></nav><article>
<p>The harbour wakes before the town does. By four the boats are back, and the first crates are on the quay.</p>
<h2>The auction</h2><p>Nobody shouts any more: a screen counts down, and a thumb decides what the octopus is worth today.</p>
<p><img src="/quay.jpg"> What is left goes to the cannery, which has bought the rest since nineteen fifty-two.</p>
</article></body></html>`

// cutFeed serves a feed that cuts its articles, and their pages. down makes the page /slow fail; asked counts requests.
type cutFeed struct {
	*httptest.Server
	mu    sync.Mutex
	down  bool
	asked map[string]int
}

func newCutFeed(t *testing.T) *cutFeed {
	f := &cutFeed{asked: map[string]int{}}
	long := strings.TrimSpace(strings.Repeat("The feed gives every word of this one. ", 20))
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.asked[r.URL.Path]++
		down := f.down
		f.mu.Unlock()
		switch r.URL.Path {
		case "/feed":
			now := time.Now().UTC().Format(time.RFC1123Z)
			fmt.Fprint(w, `<rss version="2.0"><channel><title>Harbour</title>`)
			for _, it := range [][2]string{{"cut", "The harbour wakes before the town does. By four […]"}, {"kept", "The harbour wakes before the town does. […]"},
				{"comment", "What I think of this piece is that every word is true."}, {"whole", long}, {"gone", "The first line."},
				{"slow", "The harbour wakes…"}, {"less", "A short post, complete, that the page only repeats."}} {
				fmt.Fprintf(w, `<item><title>%[1]s</title><guid>%[1]s</guid><link>http://%[2]s/%[1]s</link><pubDate>%[3]s</pubDate><description>%[4]s</description></item>`, it[0], r.Host, now, it[1])
			}
			fmt.Fprint(w, `</channel></rss>`)
		case "/gone":
			http.NotFound(w, r)
		case "/less":
			fmt.Fprint(w, `<html><body><p>A short post, complete.</p></body></html>`)
		case "/slow":
			if down {
				http.Error(w, "later", http.StatusServiceUnavailable)
				return
			}
			fmt.Fprint(w, pageBody)
		default:
			fmt.Fprint(w, pageBody)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *cutFeed) times(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.asked[path]
}

func cutReader(t *testing.T) (*Server, *browser, *cutFeed, map[string]string, string) {
	s, f := newServer(t, "http://localhost:8080", false), newCutFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": f.URL + "/feed"})["source"].(map[string]any)["id"].(string)
	ids := map[string]string{}
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any) {
		it := it.(map[string]any)
		ids[it["title"].(string)] = fmt.Sprint(it["id"])
	}
	return s, b, f, ids, src
}

func item(answer map[string]any) (page, content string) {
	it := answer["item"].(map[string]any)
	page, _ = it["page"].(string)
	content, _ = it["content"].(string)
	return page, content
}

func (b *browser) found(words string) int {
	b.t.Helper()
	return len(b.must(200, "GET", "/api/v1/items?show=all&q="+words, nil)["items"].([]any))
}

func TestACutArticleIsReadFromItsPage(t *testing.T) {
	_, b, f, ids, _ := cutReader(t)
	at := func(name string) string { return "/api/v1/items/" + ids[name] }

	if page, _ := item(b.must(200, "GET", at("cut"), nil)); page != "wanted" {
		t.Fatalf("a cut article: page %q", page)
	}
	if page, _ := item(b.must(200, "GET", at("whole"), nil)); page != "" || f.times("/whole") != 0 {
		t.Fatalf("a whole article: page %q", page)
	}
	if n := b.found("cannery"); n != 0 {
		t.Fatalf("found %d before", n)
	}
	page, content := item(b.must(200, "POST", at("cut")+"/page", nil))
	if page != "read" || !strings.Contains(content, "<h2>The auction</h2>") || !strings.Contains(content, "/api/v1/image?u=") ||
		strings.Contains(content, "every other page") || strings.Contains(content, "[…]") {
		t.Fatalf("page %q: %s", page, content)
	}
	if n := b.found("cannery"); n != 1 {
		t.Fatalf("found %d after", n)
	}
	// Kept: asked again, it is not fetched again; and a new round of the feed does not undo it.
	b.must(200, "POST", at("cut")+"/page", nil)
	if n := f.times("/cut"); n != 1 {
		t.Fatalf("the page was fetched %d times", n)
	}

	// Two texts: the comment stays above what it comments.
	if _, c := item(b.must(200, "POST", at("comment")+"/page", nil)); !strings.HasPrefix(c, "What I think of this piece") || !strings.Contains(c, "The auction") {
		t.Fatalf("comment: %s", c)
	}

	// Back to the feed's text: shown, searched, and left alone.
	if page, c := item(b.must(200, "DELETE", at("cut")+"/page", nil)); page != "" || !strings.Contains(c, "[…]") || b.found("cannery") != 1 {
		t.Fatalf("back to the feed: %q %s", page, c)
	}
	if page, _ := item(b.must(200, "GET", at("cut"), nil)); page != "" {
		t.Fatalf("refused, yet %q", page)
	}

	// A page that is gone, or says no more, leaves the feed's text and is not wanted again.
	b.must(502, "POST", at("gone")+"/page", nil)
	b.must(422, "POST", at("less")+"/page", nil)
	for _, name := range []string{"gone", "less"} {
		if page, c := item(b.must(200, "GET", at(name), nil)); page != "" || c == "" {
			t.Fatalf("%s: %q %q", name, page, c)
		}
	}
	b.must(404, "POST", "/api/v1/items/999999/page", nil)
	b.must(404, "DELETE", "/api/v1/items/999999/page", nil)
	b.must(404, "POST", "/api/v1/items/x/page", nil)
	stranger := &browser{t: t, s: b.s}
	stranger.must(401, "POST", at("cut")+"/page", nil)
	stranger.must(401, "DELETE", at("cut")+"/page", nil)
}

func TestAPageThatFailsIsTriedLater(t *testing.T) {
	s, b, f, ids, _ := cutReader(t)
	now := s.Now()
	s.Now = func() time.Time { return now }
	at := "/api/v1/items/" + ids["slow"]
	f.down = true
	b.must(502, "POST", at+"/page", nil)
	if page, _ := item(b.must(200, "GET", at, nil)); page != "" {
		t.Fatalf("wanted again at once: %q", page)
	}
	now = now.Add(time.Hour)
	if page, _ := item(b.must(200, "GET", at, nil)); page != "wanted" {
		t.Fatalf("an hour later: %q", page)
	}
	f.mu.Lock()
	f.down = false
	f.mu.Unlock()
	if page, _ := item(b.must(200, "POST", at+"/page", nil)); page != "read" {
		t.Fatalf("then: %q", page)
	}
}

func TestPagesAreReadAhead(t *testing.T) {
	s, b, f, ids, src := cutReader(t)
	pass := func() int {
		t.Helper()
		n, err := s.pagesPass(t.Context(), 0)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := pass(); n != 0 {
		t.Fatalf("%d pages read, of articles no one chose", n)
	}
	// Kept without opening it: whole soon after, and a highlight finds its place in the longer text.
	keep := func(name string) string {
		return "/api/v1/memory/" + fmt.Sprint(b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": atoi(t, ids[name])})["kept"].(map[string]any)["id"])
	}
	kept, gone, marked := keep("kept"), keep("gone"), keep("cut")
	b.must(201, "POST", kept+"/marks", map[string]any{"quote": "before the town", "at": 0})
	b.must(201, "POST", marked+"/marks", map[string]any{"quote": "By four […]", "at": 0}) // not in the page
	if n := pass(); n != 2 {
		t.Fatalf("%d kept articles made whole", n)
	}
	k := b.must(200, "GET", kept, nil)["kept"].(map[string]any)
	if !strings.Contains(k["content"].(string), "cannery") || len(k["marks"].([]any)) != 1 {
		t.Fatalf("kept %v", k)
	}
	if n := len(b.must(200, "GET", "/api/v1/memory?q=cannery", nil)["kept"].([]any)); n == 0 {
		t.Fatal("the memory does not find a word of the page")
	}
	if k := b.must(200, "GET", marked, nil)["kept"].(map[string]any); strings.Contains(k["content"].(string), "cannery") || len(k["marks"].([]any)) != 1 {
		t.Fatalf("a highlight would be lost: %v", k)
	}
	if k := b.must(200, "GET", gone, nil)["kept"].(map[string]any); k["content"] != "The first line." {
		t.Fatalf("gone %v", k["content"])
	}
	if n := pass(); n != 0 || f.times("/gone") != 1 {
		t.Fatalf("%d read again, /gone asked %d times", n, f.times("/gone"))
	}

	// A source wanted whole at once; then never; an unknown choice changes nothing.
	bulk := func(status int, when string) map[string]any {
		return b.must(status, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{src}, "pages": when})
	}
	if got := bulk(200, "always")["sources"].([]any)[0].(map[string]any)["pages"]; got != "always" {
		t.Fatalf("pages %v", got)
	}
	f.down = true
	if n := pass(); n != 1 || f.times("/comment") != 1 { // comment; whole and less say no more, slow is down
		t.Fatalf("%d read of a source wanted whole", n)
	}
	bulk(400, "sometimes")
	if got := bulk(200, "never")["sources"].([]any)[0].(map[string]any)["pages"]; got != "never" {
		t.Fatalf("pages %v", got)
	}
	if page, _ := item(b.must(200, "GET", "/api/v1/items/"+ids["slow"], nil)); page != "" {
		t.Fatalf("never, yet %q", page)
	}
	if got := bulk(200, "opened")["sources"].([]any)[0].(map[string]any)["pages"]; got != "opened" {
		t.Fatalf("pages %v", got)
	}
}

func atoi(t *testing.T, s string) (n int64) {
	t.Helper()
	if _, err := fmt.Sscan(s, &n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestFullTextOverMCP(t *testing.T) {
	s, b, f, ids, src := cutReader(t)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	read := func(name, article string, more map[string]any) (map[string]any, bool) {
		args := map[string]any{"id": atoi(t, ids[article])}
		for k, v := range more {
			args[k] = v
		}
		return tool(t, agent, name, args)
	}
	if out, failed := read("read_article", "cut", nil); failed || out["textFrom"] != "page" || !strings.Contains(out["text"].(string), "cannery") {
		t.Fatalf("read_article %v", out)
	}
	if out, failed := read("read_article", "gone", nil); failed || out["textFrom"] != "feed" || out["text"] != "The first line." {
		t.Fatalf("read_article of a page that is gone %v", out)
	}
	if out, failed := read("full_text", "cut", map[string]any{"from": "feed"}); failed || out["textFrom"] != "feed" {
		t.Fatalf("full_text from feed %v", out)
	}
	if out, failed := read("read_article", "cut", nil); failed || out["textFrom"] != "feed" {
		t.Fatalf("refused, yet %v", out)
	}
	if out, failed := read("full_text", "cut", nil); failed || out["textFrom"] != "page" || f.times("/cut") != 2 {
		t.Fatalf("full_text %v", out)
	}
	if _, failed := read("full_text", "cut", map[string]any{"from": "elsewhere"}); !failed {
		t.Fatal("from elsewhere")
	}
	if _, failed := tool(t, agent, "full_text", map[string]any{"id": 999999}); !failed {
		t.Fatal("an article that is not there")
	}
	if out, failed := tool(t, agent, "change_sources", map[string]any{"ids": []string{src}, "pages": "always"}); failed || out["sources"].([]any)[0].(map[string]any)["pages"] != "always" {
		t.Fatalf("change_sources %v", out)
	}
}

func TestTheDemoReadsNoPage(t *testing.T) {
	s := newServer(t, "https://demo-read.open-todo.app", true)
	b := &browser{t: t, s: s}
	b.must(403, "POST", "/api/v1/items/1/page", nil)
	b.must(403, "DELETE", "/api/v1/items/1/page", nil)
}

// A cut article on the demo says that the demo is why.
func TestTheDemoSaysWhyAnArticleIsCut(t *testing.T) {
	s, _ := demoServer(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	id := fmt.Sprint(b.must(200, "GET", "/api/v1/items", nil)["items"].([]any)[0].(map[string]any)["id"])
	if page, _ := item(b.must(200, "GET", "/api/v1/items/"+id, nil)); page != "demo" {
		t.Fatalf("page %q", page)
	}
}
