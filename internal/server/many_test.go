package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// A text with addresses is looked at, each as it is known, and what the person ticks is followed together.
func TestManySourcesAtOnce(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		feed := func(title string) {
			_, _ = fmt.Fprintf(w, `<rss version="2.0"><channel><title>%s</title><item><title>First of %[1]s</title><guid>1</guid><pubDate>%s</pubDate></item></channel></rss>`, title, time.Now().Format(time.RFC1123Z))
		}
		switch r.URL.Path {
		case "/quay", "/quay/2026/an-article":
			_, _ = fmt.Fprint(w, `<title>Quay</title><link rel="alternate" type="application/rss+xml" href="/quay.xml">`)
		case "/quay.xml":
			feed("Quay")
		case "/tern.xml":
			feed("Tern")
		case "/busy":
			_, _ = fmt.Fprint(w, `<title>Busy</title><link rel="alternate" type="application/rss+xml" href="/busy.xml">`)
		case "/busy.xml":
			w.WriteHeader(503)
		default:
			w.WriteHeader(404)
		}
	}))
	defer site.Close()
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	text := strings.ReplaceAll("Read these: @/quay, @/quay/2026/an-article and @/tern.xml.\n@/busy\n@/nothing\nhttps://www.instagram.com/gull", "@", site.URL)
	b.must(401, "POST", "/api/v1/sources/look", map[string]string{"text": text})
	b.must(401, "POST", "/api/v1/sources/many", map[string]any{"sources": []map[string]string{{"url": site.URL + "/tern.xml"}}})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/tern.xml"})

	if rest := b.must(200, "POST", "/api/v1/sources/look", map[string]any{"text": text, "from": 5})["sources"].([]any); len(rest) != 1 {
		t.Errorf("after the first five: %v", rest)
	}
	out := b.must(200, "POST", "/api/v1/sources/look", map[string]string{"text": text})
	raw, _ := json.Marshal(out["sources"])
	var got []looked
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	by := map[string]looked{}
	quays, twice := 0, 0
	for _, l := range got {
		by[strings.TrimPrefix(l.Address, site.URL)] = l
		if l.Title == "Quay" {
			quays++
		}
		if l.Problem == "twice" {
			twice++
		}
	}
	if len(got) != 6 || quays != 1 || twice != 1 || !by["/tern.xml"].Following || by["/tern.xml"].Latest != "First of Tern" || !by["/busy"].Waiting || by["/busy"].Title != "Busy" ||
		by["/nothing"].Problem != "no_feed" || by["https://www.instagram.com/gull"].Network != "Instagram" {
		t.Fatalf("looked %+v", got)
	}

	done := b.must(200, "POST", "/api/v1/sources/many", map[string]any{"sources": []map[string]string{{"url": site.URL + "/quay.xml", "title": "Quay", "folder": "Sea"}, {"url": site.URL + "/busy.xml", "title": "Busy"}}})
	if done["added"] != 2.0 {
		t.Fatal(done)
	}
	if list := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any); len(list) != 3 {
		t.Fatalf("%d sources", len(list))
	}
	b.must(400, "POST", "/api/v1/sources/many", map[string]any{"sources": []any{}})
	if out := b.must(400, "POST", "/api/v1/sources/look", map[string]string{"text": "astronomy for beginners"}); out["error"].(map[string]any)["code"] != "no_addresses" {
		t.Fatal(out)
	}

	// The feeds of a file are listed with their folders, and no site is asked.
	file := b.must(200, "POST", "/api/v1/sources/look", map[string]string{"text": `<opml version="2.0"><body><outline text="Sea"><outline text="Gull" xmlUrl="https://gull.invalid/feed"/></outline></body></opml>`})
	if l := file["sources"].([]any)[0].(map[string]any); l["folder"] != "Sea" || l["title"] != "Gull" || l["problem"] != nil {
		t.Fatal(l)
	}

	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	if out, bad := tool(t, agent, "preview_sources", map[string]any{"text": site.URL + "/quay"}); bad || len(out["sources"].([]any)) != 1 {
		t.Fatal(out)
	}
	if out, bad := tool(t, agent, "follow_sources", map[string]any{"sources": []map[string]any{{"url": site.URL + "/quay.xml"}}}); bad || out["added"] != 1.0 {
		t.Fatal(out)
	}
	if out := b.must(422, "POST", "/api/v1/sources/preview", map[string]string{"url": "https://x.com/gull"}); out["error"].(map[string]any)["network"] != "X" {
		t.Fatal(out)
	}
	// One whose feed does not answer now is followed all the same.
	if out := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/busy", "folder": "Later"}); out["source"].(map[string]any)["folder"] != "Later" {
		t.Fatal(out)
	}
}

func TestManyIsClosedOnTheDemo(t *testing.T) {
	s := newServer(t, "https://demo-read.open-todo.app", true)
	b := &browser{t: t, s: s}
	b.must(403, "POST", "/api/v1/sources/look", map[string]string{"text": "a.test"})
	b.must(403, "POST", "/api/v1/sources/many", map[string]any{"sources": []map[string]string{{"url": "https://a.test/feed"}}})
}

// The selections to start from are in the person's language, and say what is followed already.
func TestStarters(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/sources/starters?lang=it", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	first := func() map[string]any {
		return b.must(200, "GET", "/api/v1/sources/starters?lang=it", nil)["subjects"].([]any)[0].(map[string]any)
	}
	tech := first()
	src := tech["sources"].([]any)[0].(map[string]any)
	if tech["name"] != "Tecnologia" || src["lang"] != "it" || src["following"] != nil {
		t.Fatalf("starters = %v", tech)
	}
	done := b.must(200, "POST", "/api/v1/sources/many", map[string]any{"sources": []map[string]any{{"url": src["url"], "title": src["title"], "folder": tech["name"]}}})
	if done["added"] != 1.0 {
		t.Fatalf("done = %v", done)
	}
	if src := first()["sources"].([]any)[0].(map[string]any); src["following"] != true {
		t.Errorf("followed, and the selection does not say so: %v", src)
	}
}

// No address of a list reaches the local network, unless the owner allowed it.
func TestManyReachesNoPrivateAddress(t *testing.T) {
	asked := false
	site := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked = true }))
	defer site.Close()
	s := newServer(t, "http://localhost:8080", false)
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	s.Fetcher.Client = s.Client
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	out := b.must(200, "POST", "/api/v1/sources/look", map[string]string{"text": site.URL + "/feed\n" + site.URL + "/page"})
	for _, l := range out["sources"].([]any) {
		if l.(map[string]any)["problem"] != "private_address" {
			t.Errorf("looked = %v", l)
		}
	}
	if done := b.must(200, "POST", "/api/v1/sources/many", map[string]any{"sources": []map[string]string{{"url": site.URL + "/feed"}}}); done["added"] != 0.0 || done["skipped"] != 1.0 {
		t.Errorf("followed = %v", done)
	}
	if asked {
		t.Error("the private address was asked")
	}
}
