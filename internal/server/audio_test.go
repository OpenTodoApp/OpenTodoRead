package server

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// aPodcast is a feed with two episodes, one that turns out to be a page, and an article; its episodes' address changes
// with sign.
func aPodcast(t *testing.T) (srv *httptest.Server, sound []byte, sign *atomic.Int32) {
	t.Helper()
	sound, sign = bytes.Repeat([]byte("0123456789"), 100), &atomic.Int32{}
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed":
			item := func(n, more string) string {
				return fmt.Sprintf(`<item><title>%s</title><guid>%s</guid><description>About %s.</description>%s</item>`, n, n, n, more)
			}
			episode := func(path, length string) string {
				return fmt.Sprintf(`<enclosure url="%s?sign=%d" type="audio/mpeg" length="1000"/>%s`, path, sign.Load(), length)
			}
			fmt.Fprintf(w, `<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>Pod</title>%s%s%s%s</channel></rss>`,
				item("long", episode("/long.mp3", "<itunes:duration>1:00:00</itunes:duration>")), item("unmeasured", episode("/moved.mp3", "")),
				item("page", episode("/page", "")), item("article", ""))
		case "/moved.mp3": // through a counter, as podcasts often are
			http.Redirect(w, r, "/long.mp3?sign="+r.URL.Query().Get("sign"), http.StatusFound)
		case "/long.mp3":
			if r.URL.Query().Get("sign") != fmt.Sprint(sign.Load()) {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			if r.Header.Get("Cookie") != "" || strings.Contains(fmt.Sprint(r.Header), "localhost:8080") {
				t.Errorf("the host learns about the listener: %v", r.Header)
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", `"1"`)
			w.Header().Set("Set-Cookie", "track=1")
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(sound))
		default:
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<script>alert(1)</script>"))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, sound, sign
}

// listener follows the podcast and gives its articles' addresses by title.
func listener(t *testing.T, s *Server, feed string) (b *browser, at map[string]string, refresh func()) {
	t.Helper()
	b = &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feed})["source"].(map[string]any)
	refresh = func() { b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil) }
	refresh()
	at = map[string]string{}
	all := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	for _, it := range append(all, b.must(200, "GET", "/api/v1/items?show=episodes", nil)["items"].([]any)...) {
		it := it.(map[string]any)
		at[it["title"].(string)] = fmt.Sprintf("/api/v1/items/%v", it["id"])
	}
	return b, at, refresh
}

// An episode's sound comes through the server, whole or in part, and only sound does.
func TestAudio(t *testing.T) {
	pod, sound, sign := aPodcast(t)
	s := newServer(t, "http://localhost:8080", false)
	b, at, refresh := listener(t, s, pod.URL+"/feed")
	get := func(path, ranged string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		if ranged != "" {
			r.Header.Set("Range", ranged)
		}
		r.Header.Set("Cookie", b.cookie)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	w := get(at["long"]+"/audio", "")
	if h := w.Header(); w.Code != 200 || !bytes.Equal(w.Body.Bytes(), sound) || h.Get("Content-Type") != "audio/mpeg" || h.Get("Accept-Ranges") != "bytes" ||
		h.Get("Content-Length") != "1000" || h.Get("Set-Cookie") != "" || !strings.Contains(h.Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("whole: %d %v", w.Code, h)
	}
	b.must(200, "GET", at["long"]+"/audio", nil)
	if w := get(at["unmeasured"]+"/audio", "bytes=500-509"); w.Code != 206 || w.Body.String() != "0123456789" || w.Header().Get("Content-Range") != "bytes 500-509/1000" {
		t.Fatalf("a part: %d %q %v", w.Code, w.Body, w.Header())
	}
	if w := get(at["long"]+"/audio", "bytes=5000-"); w.Code != 416 {
		t.Fatalf("beyond the end: %d", w.Code)
	}
	b.must(404, "GET", at["page"]+"/audio", nil)
	b.must(404, "GET", at["article"]+"/audio", nil)
	b.must(404, "GET", "/api/v1/items/999999/audio", nil)
	b.must(404, "GET", "/api/v1/items/x/audio", nil)
	(&browser{t: t, s: s}).must(401, "GET", at["long"]+"/audio", nil)
	if w := do(s, "GET", "/", ""); !strings.Contains(w.Header().Get("Content-Security-Policy"), "media-src 'self'") {
		t.Fatal("the app may not play sound")
	}

	// The host signs its addresses anew: the text is the same, the address follows at the next fetch.
	sign.Add(1)
	b.must(404, "GET", at["long"]+"/audio", nil)
	refresh()
	if w := get(at["long"]+"/audio", ""); w.Code != 200 {
		t.Fatalf("after the address changed: %d", w.Code)
	}
}

func TestNoAudioFromPrivateAddressesNorOnTheDemo(t *testing.T) {
	pod, _, _ := aPodcast(t)
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL+"/feed")
	s.Client = outbound.New("test", false) // the local network is not allowed, as by default
	b.must(404, "GET", at["long"]+"/audio", nil)

	demo := &browser{t: t, s: newServer(t, "http://localhost:8080", true)}
	demo.must(200, "POST", "/api/v1/demo", nil)
	demo.must(403, "GET", "/api/v1/items/1/audio", nil)
}

// Where the person stopped is kept, for every way of asking, until they hear the end.
func TestEpisodePosition(t *testing.T) {
	pod, _, _ := aPodcast(t)
	s := newServer(t, "http://localhost:8080", false)
	b, at, refresh := listener(t, s, pod.URL+"/feed")
	item := func(name string) map[string]any {
		return b.must(200, "GET", "/api/v1/items?show=all&q="+name, nil)["items"].([]any)[0].(map[string]any)
	}
	half := func() int { return len(b.must(200, "GET", "/api/v1/items?show=listening", nil)["items"].([]any)) }
	if it := item("long"); it["duration"] != 3600.0 || it["position"] != nil || half() != 0 {
		t.Fatalf("before listening: %v", it)
	}
	fresh := func() string {
		names := ""
		for _, it := range b.must(200, "GET", "/api/v1/items?show=episodes", nil)["items"].([]any) {
			names += it.(map[string]any)["title"].(string) + " "
		}
		return names
	}
	before := fresh()
	if !strings.Contains(before, "long") {
		t.Fatalf("not among the new episodes: %q", before)
	}
	b.must(204, "PATCH", at["long"], map[string]any{"position": 1880.7, "duration": 3601.2})
	if it := item("long"); it["position"] != 1880.0 || it["duration"] != 3601.0 || it["listenedAt"] == nil || it["read"] != false || half() != 1 {
		t.Fatalf("half heard: %v", it)
	}
	if now := fresh(); strings.Contains(now, "long") || len(now) >= len(before) {
		t.Fatalf("one started is still among the new episodes: %q", now)
	}
	refresh() // the feed says an hour: what was measured stays
	if it := item("long"); it["duration"] != 3601.0 || it["position"] != 1880.0 {
		t.Fatalf("after a fetch: %v", it)
	}
	// Ten seconds before the end is the end: read, and from the start the next time.
	b.must(204, "PATCH", at["long"], map[string]any{"position": 3591})
	if it := item("long"); it["position"] != nil || it["read"] != true || half() != 0 {
		t.Fatalf("heard: %v", it)
	}
	// One said to be heard is not half heard, wherever it was left.
	b.must(204, "PATCH", at["long"], map[string]any{"state": "started", "position": 900})
	if half() != 1 {
		t.Fatal("begun again, it is half heard")
	}
	b.must(204, "PATCH", at["long"], map[string]any{"state": "read"})
	if half() != 0 {
		t.Fatal("read, it is still among those half heard")
	}
	// Without a length only the player knows the end.
	b.must(204, "PATCH", at["unmeasured"], map[string]any{"position": 50})
	if it := item("unmeasured"); it["position"] != 50.0 || it["read"] != false {
		t.Fatalf("unmeasured: %v", it)
	}
	b.must(204, "PATCH", at["unmeasured"], map[string]any{"position": 0})
	if it := item("unmeasured"); it["position"] != nil || it["read"] != false {
		t.Fatalf("from the start: %v", it)
	}
	b.must(204, "PATCH", at["unmeasured"], map[string]any{"finished": true})
	if it := item("unmeasured"); it["read"] != true {
		t.Fatalf("finished: %v", it)
	}

	b.must(400, "PATCH", at["article"], map[string]any{"position": 5})
	b.must(400, "PATCH", at["long"], map[string]any{"position": -1})
	b.must(400, "PATCH", at["long"], map[string]any{"position": 1e9})
	b.must(404, "PATCH", "/api/v1/items/999999", map[string]any{"position": 5})
}

func TestEpisodesForAgents(t *testing.T) {
	pod, _, _ := aPodcast(t)
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL+"/feed")
	b = &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	id := atoi(t, strings.TrimPrefix(at["long"], "/api/v1/items/"))
	got, _ := tool(t, b, "set_episode_position", map[string]any{"id": id, "position": 600})
	if got["position"] != 600.0 || got["duration"] != 3600.0 || got["finished"] != false {
		t.Fatalf("set: %v", got)
	}
	found, _ := tool(t, b, "list_articles", map[string]any{"show": "listening"})
	list := found["articles"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["position"] != 600.0 || !strings.HasPrefix(list[0].(map[string]any)["audio"].(string), pod.URL) {
		t.Fatalf("half heard: %v", list)
	}
	if got, _ := tool(t, b, "set_episode_position", map[string]any{"id": id, "finished": true}); got["finished"] != true || got["read"] != true || got["position"] != 0.0 {
		t.Fatalf("finished: %v", got)
	}
	if _, failed := tool(t, b, "set_episode_position", map[string]any{"id": id}); !failed {
		t.Fatal("neither a position nor finished")
	}
	if got, _ := tool(t, b, "read_article", map[string]any{"id": id}); got["duration"] != 3600.0 {
		t.Fatalf("read: %v", got)
	}
}
