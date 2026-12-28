package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A page saved for later is an article like the others, whether Read asks for it or a browser sends it.
func TestSaveForLater(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	asked := map[string]int{}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked[r.URL.Path]++
		switch r.URL.Path {
		case "/post":
			fmt.Fprint(w, webPage)
		case "/short":
			http.Redirect(w, r, "/post", http.StatusFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer site.Close()
	s.Client = outbound.New("test", true)
	b := &browser{t: t, s: s}
	b.must(401, "POST", "/api/v1/saved", map[string]any{"url": site.URL + "/post"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	save := func(in map[string]any) map[string]any {
		t.Helper()
		return b.must(200, "POST", "/api/v1/saved", in)["item"].(map[string]any)
	}
	later := func() []any { t.Helper(); return b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any) }

	it := save(map[string]any{"url": site.URL + "/post?utm_source=mail"})
	if it["title"] != "The harbour wakes" || it["author"] != "Ada Reyes" || it["source"] != "Saved" || it["later"] != "someday" ||
		!strings.Contains(it["content"].(string), "the cannery") || strings.Contains(it["content"].(string), "alert") {
		t.Fatalf("saved %v", it)
	}
	if l := b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any); len(l) != 0 {
		t.Fatalf("saving is not keeping: %v", l)
	}
	if n := len(b.must(200, "GET", "/api/v1/items", nil)["items"].([]any)); n != 0 {
		t.Fatalf("%d among the unread", n)
	}
	// Once, also by an address that leads there; saving one read before is wanting to read it again.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%v", it["id"]), map[string]any{"read": true})
	if again := save(map[string]any{"url": site.URL + "/short"}); again["id"] != it["id"] || len(later()) != 1 {
		t.Fatalf("again: %v", again["id"])
	}

	// Kept, it is from its site.
	if k := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": it["id"]})["kept"].(map[string]any); k["source"] != "127.0.0.1" {
		t.Fatalf("kept from %v", k["source"])
	} else {
		b.must(204, "DELETE", fmt.Sprintf("/api/v1/memory/%v", k["id"]), nil)
	}

	// As a browser sees it: its site is not asked, and what is behind a sign-in is there.
	long := strings.Replace(webPage, "</article>", "<p>"+strings.Repeat("Only for those who signed in. ", 20)+"</p></article>", 1)
	now = now.Add(time.Minute)
	sent := save(map[string]any{"url": site.URL + "/members", "html": long, "title": "Members"})
	if asked["/members"] != 0 || sent["title"] != "The harbour wakes" || !strings.Contains(sent["content"].(string), "signed in") || strings.Contains(sent["content"].(string), "alert") {
		t.Fatalf("sent %v, asked %d", sent, asked["/members"])
	}
	if l := later(); len(l) != 2 || l[0].(map[string]any)["id"] != sent["id"] {
		t.Fatalf("the last saved is first: %v", l)
	}
	if whole := save(map[string]any{"url": site.URL + "/post", "html": long}); whole["id"] != it["id"] || !strings.Contains(whole["content"].(string), "signed in") {
		t.Fatalf("the longer text wins: %v", whole)
	}
	if short := save(map[string]any{"url": site.URL + "/post", "html": webPage}); !strings.Contains(short["content"].(string), "signed in") {
		t.Fatal("a shorter one does not")
	}
	if piece := save(map[string]any{"url": "https://example.org/note", "html": `<p>Small <b>things</b> last.</p><script>alert(1)</script>`}); piece["content"] != "<p>Small <b>things</b> last.</p>" || piece["title"] != "example.org/note" || piece["author"] != "example.org" {
		t.Fatalf("a piece: %v", piece)
	}
	if gone := save(map[string]any{"url": site.URL + "/gone", "title": "Gone"}); gone["title"] != "Gone" || gone["content"] != nil {
		t.Fatalf("not readable: %v", gone)
	}
	for _, bad := range []string{"", "javascript:alert(1)", "file:///etc/passwd"} {
		b.must(400, "POST", "/api/v1/saved", map[string]any{"url": bad, "html": "<p>x</p>"})
	}

	// The source is never fetched, needs no care, and is no one else's: not in the OPML, nor in a shared feed.
	src := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)
	if due, err := s.Store.DueSources(t.Context(), now.AddDate(1, 0, 0), 10); err != nil || len(due) != 0 || src["url"] != store.SavedSourceURL || src["care"] != nil && src["care"] != "" {
		t.Fatalf("due %v %v, source %v", due, err, src)
	}
	b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%v/labels/Sea", sent["id"]), nil)
	if shared, err := s.Store.SharedItems(t.Context(), &store.Share{Label: "Sea", Whole: true}); err != nil || len(shared) != 0 {
		t.Fatalf("shared: %v %v", shared, err)
	}

	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "x"})["secret"].(string)}
	if out, failed := tool(t, agent, "save_for_later", map[string]any{"url": "https://example.org/other", "html": long}); failed || out["title"] != "The harbour wakes" {
		t.Fatalf("save_for_later: %v", out)
	}
}

// A page the person opens on a site they chose makes whole the article that is here, and does nothing else.
func TestFillAnArticle(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src, err := s.Store.Subscribe(t.Context(), "https://letters.example/feed", "Letters", "", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, []store.NewItem{{GUID: "1", URL: "https://letters.example/p/tides?utm_source=rss", Title: "Tides",
		Content: "<p>The first lines.</p><p>Read more</p>", Text: "The first lines. Read more", Published: time.Now()}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	id, err := s.Store.ItemOf(t.Context(), src.ID, "1")
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Replace(webPage, "</article>", "<p>"+strings.Repeat("Only for those who pay. ", 20)+"</p></article>", 1)
	fill := func(status int, url, html string) map[string]any {
		return b.must(status, "POST", "/api/v1/saved", map[string]any{"url": url, "html": html, "fill": true})
	}

	it := fill(200, "https://letters.example/p/tides", long)["item"].(map[string]any)
	if it["id"] != float64(id) || it["page"] != "read" || !strings.Contains(it["content"].(string), "who pay") || strings.Contains(it["content"].(string), "alert") || it["state"] != "new" {
		t.Fatalf("filled: %v", it)
	}
	if it := fill(200, "https://letters.example/p/tides", webPage)["item"].(map[string]any); !strings.Contains(it["content"].(string), "who pay") {
		t.Fatal("a shorter page, as one signed out sees it, changes nothing")
	}
	fill(204, "https://letters.example/account", long)
	fill(400, "https://letters.example/p/tides", "")
	fill(400, "javascript:alert(1)", long)
	if n, err := s.Store.CountItems(t.Context(), store.Query{}); err != nil || n != 1 {
		t.Fatalf("%d articles: %v", n, err)
	}

	// Who went back to the feed's text keeps it.
	b.must(200, "DELETE", fmt.Sprintf("/api/v1/items/%d/page", id), nil)
	fill(204, "https://letters.example/p/tides", long)
}

// Saved pages were chosen one by one: none goes because others came, not even once read.
func TestSavedPagesStay(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	src, err := s.Store.SavedSource(t.Context(), "Saved", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	items := make([]store.NewItem, store.KeepItems+5)
	for i := range items {
		items[i] = store.NewItem{GUID: fmt.Sprint(i), Title: "x", Published: time.Now()}
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, items, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Store.CountItems(t.Context(), store.Query{SourceID: src.ID}); err != nil || n != len(items) {
		t.Fatalf("%d stay: %v", n, err)
	}
}

// A video is the player YouTube gives and what is said in it, which the person's browser or an agent sends: YouTube is
// asked only for its title.
func TestSaveAVideo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	asked := []string{}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("url"))
		fmt.Fprint(w, `{"title":"How tides work","author_name":"Ada & the sea","html":"<iframe src=\"x\">"}`)
	}))
	defer site.Close()
	defer func(was string) { videoNames = was }(videoNames)
	videoNames = site.URL + "/oembed"
	s.Client = outbound.New("test", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	save := func(in map[string]any) map[string]any {
		t.Helper()
		id := b.must(200, "POST", "/api/v1/saved", in)["item"].(map[string]any)["id"]
		return b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", id), nil)["item"].(map[string]any)
	}

	it := save(map[string]any{"url": "https://youtu.be/abcdefghijk?si=1&t=40"})
	if it["title"] != "How tides work" || it["author"] != "Ada & the sea" || it["url"] != "https://www.youtube.com/watch?v=abcdefghijk" ||
		it["video"] != "https://www.youtube-nocookie.com/embed/abcdefghijk" || !strings.HasPrefix(it["picture"].(string), "/api/v1/image?") || it["content"] != nil || it["page"] != nil {
		t.Fatalf("a video by its address: %v", it)
	}
	if len(asked) != 1 || asked[0] != it["url"] {
		t.Fatalf("asked %v", asked)
	}

	// The browser has its words: the same article gets them, under what it said of itself.
	said := `{"segments":[{"startTime":0,"body":"The moon <b>pulls</b> the sea."},{"startTime":75,"body":"Twice a day."}]}`
	sent := map[string]any{"url": "https://www.youtube.com/watch?v=abcdefghijk&t=9s", "title": "x", "html": `<title>Tides</title><meta name="author" content="Ada"><p>About the sea.</p>`, "transcript": said}
	again := save(sent)
	text, _ := again["content"].(string)
	if again["id"] != it["id"] || again["page"] != "said" || !strings.Contains(text, `data-at="0"`) || !strings.Contains(text, "&lt;b&gt;pulls") || len(asked) != 1 {
		t.Fatalf("with its words: %v, asked %v", again, asked)
	}
	if hits := b.must(200, "GET", "/api/v1/items?show=all&q=twice", nil)["items"].([]any); len(hits) != 1 {
		t.Fatalf("its words are searched: %v", hits)
	}
	sent["url"] = "https://www.youtube.com/watch?v=zzzzzzzzzzz"
	if other := save(sent); other["title"] != "Tides" || other["author"] != "Ada" || !strings.HasPrefix(other["content"].(string), "<p>About the sea.</p>\n<hr>\n<p data-at=") {
		t.Fatalf("new, from the browser: %v", other)
	}
	b.must(400, "POST", "/api/v1/saved", map[string]any{"url": "https://youtu.be/abcdefghijk", "transcript": "{}"})
	// Its page has no article to read whole.
	b.must(422, "POST", fmt.Sprintf("/api/v1/items/%v/page", save(map[string]any{"url": "https://youtu.be/ccccccccccc"})["id"]), nil)
}

// The video of a channel one follows is that article too, and its page is never asked for.
func TestTheVideoOfAChannel(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src, err := s.Store.SavedSource(t.Context(), "Channel", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, []store.NewItem{{GUID: "yt:1", URL: "https://www.youtube.com/shorts/abcdefghijk", Title: "Tides", Content: "<p>About…</p>", Text: "About…", Published: time.Now()}}, time.Now()); err != nil {
		t.Fatal(err)
	}
	it := b.must(200, "POST", "/api/v1/saved", map[string]any{"url": "https://www.youtube.com/watch?v=abcdefghijk", "html": "<p>x</p>", "transcript": "WEBVTT\n\n00:01.000 --> 00:02.000\nThe moon pulls the sea."})["item"].(map[string]any)
	if it["title"] != "Tides" || it["page"] != "said" || it["place"] != nil {
		t.Fatalf("the channel's: %v", it)
	}
	fromFeed := &store.Item{URL: "https://www.youtube.com/watch?v=abcdefghijk", Content: "<p>About…</p>"}
	if s.lacksPage(fromFeed) {
		t.Fatal("the page of a video is no article")
	}
}
