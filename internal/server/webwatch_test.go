package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// pageOf is a site with one article at /a, published some days ago (none: it does not say), and how often it was read.
func pageOf(t *testing.T, title, about, published string) (address string, read *atomic.Int32) {
	read = &atomic.Int32{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		read.Add(1)
		date := ""
		if published != "" {
			date = `<meta property="article:published_time" content="` + published + `">`
		}
		_, _ = fmt.Fprintf(w, `<html><head><title>%s</title>%s</head><body><article><h1>%s</h1><p>%s</p></article></body></html>`, title, date, title, strings.Repeat(about+" ", 12))
	}))
	t.Cleanup(s.Close)
	return s.URL + "/a", read
}

// A watcher told to looks on the web with the owner's engine, a few times a day, and what it finds comes in as articles.
func TestWatchingTheWeb(t *testing.T) {
	now := time.Now()
	ago := func(days int) string { return now.AddDate(0, 0, -days).Format(time.RFC3339) }
	heron, readHeron := pageOf(t, "The heron is back", "A grey heron stands on the quay, and the harbour looks at it.", ago(1))
	undated, _ := pageOf(t, "Heron count", "They counted every heron of the harbour this winter.", "")
	old, _ := pageOf(t, "Heron of long ago", "The heron of the harbour, years ago.", ago(400))
	other, readOther := pageOf(t, "Tax forms", "The forms are due in spring, says the office of the harbour.", ago(1))
	recipe, _ := pageOf(t, "Harbour soup", "A heron would like this harbour soup recipe, with leeks.", ago(1))
	refused, readRefused := pageOf(t, "Refused heron", "A heron in the harbour, on a site the person refused.", ago(1))
	var asked []string
	var status atomic.Int32
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("q")+"|"+r.URL.Query().Get("time_range"))
		if code := status.Load(); code != 0 {
			w.WriteHeader(int(code))
			return
		}
		var results []map[string]string
		for _, u := range []string{heron, undated, old, other, recipe, refused, "https://en.wikipedia.org/wiki/Heron", strings.TrimSuffix(heron, "a")} {
			results = append(results, map[string]string{"url": u, "publishedDate": ago(2)})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": results})
	}))
	t.Cleanup(engine.Close)

	s := newServer(t, "http://localhost:8080", false)
	s.Now = func() time.Time { return now }
	b := &browser{t: t, s: s}
	b.must(401, "POST", "/api/v1/watchers", map[string]any{"words": "heron", "web": true})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	watch := map[string]any{"words": "heron harbour -recipe", "web": true, "lang": "it"}
	b.must(409, "POST", "/api/v1/watchers", watch) // no engine
	set := map[string]string{"engine": "searxng", "url": engine.URL}
	b.must(200, "PUT", "/api/v1/discover/engine", set)
	b.must(204, "POST", "/api/v1/discover/refused", map[string]any{"url": refused})
	for _, words := range []string{"kind:podcast", "heron source:Gulls", "heron minutes:<5", "heron site:example.com"} {
		b.must(400, "POST", "/api/v1/watchers", map[string]any{"words": words, "web": true})
	}
	id := b.must(201, "POST", "/api/v1/watchers", watch)["watcher"].(map[string]any)["id"].(string)
	pass := func() {
		t.Helper()
		if err := s.webPass(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	titles := func(path string) (out []string) {
		for _, x := range b.must(200, "GET", path, nil)["items"].([]any) {
			it := x.(map[string]any)
			out = append(out, it["title"].(string))
			if it["source"] != "127.0.0.1" {
				t.Errorf("an article from the web is from its site: %v", it["source"])
			}
		}
		slices.Sort(out)
		return out
	}
	mine := "/api/v1/items?show=all&watcher=" + id
	pass()
	if got := titles(mine); !slices.Equal(got, []string{"Heron count", "The heron is back"}) {
		t.Fatalf("found %q", got)
	}
	if len(asked) != 1 || asked[0] != "heron harbour|week" {
		t.Errorf("asked %q", asked)
	}
	if readRefused.Load() != 0 {
		t.Error("a refused site was opened")
	}
	one := func() map[string]any {
		return b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)[0].(map[string]any)
	}
	if w := one(); w["new"] != 2.0 || w["web"] != true || w["webAt"] == nil {
		t.Errorf("the watcher: %v", w)
	}
	sources := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)
	if len(sources) != 1 || sources[0].(map[string]any)["name"] != "Dal web" {
		t.Errorf("sources %v", sources)
	}
	if shelves := b.must(200, "GET", "/api/v1/explore", nil)["shelves"].([]any); len(shelves) != 0 {
		t.Errorf("not from the person's sources: %v", shelves)
	}
	if w, _ := b.call("GET", "/api/v1/opml", nil); strings.Contains(w.Body.String(), "web:") {
		t.Error("no other reader can follow the web")
	}

	// Not before its time; then once more, without reading the same pages again.
	pass()
	now = now.Add(webEvery)
	pass()
	if len(asked) != 2 || readHeron.Load() != 1 || readOther.Load() != 1 {
		t.Errorf("asked %d times, read %d and %d", len(asked), readHeron.Load(), readOther.Load())
	}

	// An engine that refuses says so, and is tried again as soon as it is changed.
	status.Store(429)
	now = now.Add(webEvery)
	pass()
	if w := one(); w["webProblem"] != "engine_limit" {
		t.Errorf("no searches left: %v", w)
	}
	status.Store(0)
	b.must(200, "PUT", "/api/v1/discover/engine", set)
	pass()
	if w := one(); w["webProblem"] != nil || len(asked) != 4 {
		t.Errorf("tried again: %v, %d", w, len(asked))
	}

	// Another watcher finds the same article: it is one. Other words leave what they do not ask for, but for what was opened.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, bad := tool(t, agent, "watch", map[string]any{"words": "heron back", "web": true})
	if bad {
		t.Fatal(out)
	}
	second := out["watcher"].(map[string]any)["id"].(string)
	pass()
	if got := titles("/api/v1/items?show=all"); len(got) != 2 {
		t.Errorf("two watchers, one article: %q", got)
	}
	b.must(204, "PATCH", "/api/v1/watchers/"+id, map[string]any{"words": "heron harbour quay"})
	if got := titles("/api/v1/items?show=all"); !slices.Equal(got, []string{"The heron is back"}) {
		t.Errorf("other words: %q", got)
	}
	b.must(204, "DELETE", "/api/v1/watchers/"+id, nil)
	if got := titles("/api/v1/items?show=all"); len(got) != 1 {
		t.Errorf("the other watcher found it too: %q", got)
	}
	if out, bad := tool(t, agent, "change_watcher", map[string]any{"id": second, "web": false}); bad {
		t.Fatal(out)
	}
	if got := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any); len(got) != 0 {
		t.Errorf("nothing looks on the web, and its source is there: %v", got)
	}
}

func TestWatchingTheWebIsBounded(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	b.must(200, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "brave", "key": "k"})
	for i := range 10 {
		b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": fmt.Sprint("bird", i), "web": true})
	}
	b.must(409, "POST", "/api/v1/watchers", map[string]any{"words": "one more", "web": true})
	b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "one more"})

	// A page the engine names on the local network is not opened.
	inside, read := pageOf(t, "Heron inside", "A heron.", "")
	engine := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{{"url": inside, "publishedDate": time.Now().Format(time.RFC3339)}}})
	}))
	t.Cleanup(engine.Close)
	b.must(200, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "searxng", "url": engine.URL})
	s.Client = outbound.New("test", false)
	if err := s.webPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	if read.Load() != 0 {
		t.Error("a page of the local network was read")
	}

	// Turning the web off and on again and again does not spend the owner's searches.
	searches := 0
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		searches++
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	t.Cleanup(counting.Close)
	s.webDay = limiter{every: 24 * time.Hour, most: webMostDay}
	now := time.Now()
	s.Now = func() time.Time { return now }
	b.must(200, "PUT", "/api/v1/discover/engine", map[string]string{"engine": "searxng", "url": counting.URL})
	searches = 0
	for range 20 {
		now = now.Add(2 * time.Minute)
		for _, x := range b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any) {
			if w := x.(map[string]any); w["web"] == true {
				path := "/api/v1/watchers/" + w["id"].(string)
				b.must(204, "PATCH", path, map[string]any{"web": false})
				b.must(204, "PATCH", path, map[string]any{"web": true})
			}
		}
		if err := s.webPass(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if searches > webMostDay || searches < 6 {
		t.Errorf("%d searches in a day", searches)
	}

	demo := newServer(t, "http://localhost:8080", true)
	v := &browser{t: t, s: demo}
	if w, _ := v.call("POST", "/api/v1/watchers", map[string]any{"words": "heron", "web": true}); w.Code < 400 {
		t.Errorf("the demo watches the web: %d", w.Code)
	}
}

// An article older than all the source of the web has room for is passed over, and does not stop the search.
func TestWatchingTheWebWithoutRoom(t *testing.T) {
	now := time.Now()
	s := newServer(t, "http://localhost:8080", false)
	s.Now = func() time.Time { return now }
	signedUp(t, s)
	src, err := s.Store.WebSource(t.Context(), "From the web", now)
	if err != nil {
		t.Fatal(err)
	}
	var full []store.NewItem
	for i := range store.KeepItems {
		full = append(full, store.NewItem{GUID: fmt.Sprintf("https://%d.example/a", i), URL: fmt.Sprintf("https://%d.example/a", i), Title: "New", Published: now.Add(-time.Hour)})
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, full, now); err != nil {
		t.Fatal(err)
	}
	old := store.Page{URL: "https://old.example/a", Title: "Old", Text: "Old", Published: now.AddDate(0, 0, -10)}
	if id, err := s.addFromWeb(t.Context(), old, "", now); id != 0 || err != nil {
		t.Fatalf("no room: %d %v", id, err)
	}
	fresh := store.Page{URL: "https://fresh.example/a", Title: "Fresh", Text: "Fresh", Published: now}
	if id, err := s.addFromWeb(t.Context(), fresh, "", now); id == 0 || err != nil {
		t.Fatalf("room for a new one: %d %v", id, err)
	}
}
