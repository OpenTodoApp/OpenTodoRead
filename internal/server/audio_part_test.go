package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
)

// A host that gives only the whole episode, with its size or without, still plays from any point.
func TestAudioFromAHostWithoutParts(t *testing.T) {
	sound := bytes.Repeat([]byte("0123456789"), 100)
	var asked atomic.Int32
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		item := func(n string) string {
			return `<item><title>` + n + `</title><guid>` + n + `</guid><enclosure url="/` + n + `.mp3" type="audio/mpeg" length="7"/></item>`
		}
		switch r.URL.Path {
		case "/feed":
			_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Pod</title>` + item("sized") + item("unsized") + `</channel></rss>`))
			return
		case "/sized.mp3":
			w.Header().Set("Content-Length", strconv.Itoa(len(sound)))
		case "/unsized.mp3":
			asked.Add(1)
		}
		w.Header().Set("Content-Type", "audio/mp3")
		w.Header().Set("ETag", `"1"`)
		_, _ = w.Write(sound[:500])
		w.(http.Flusher).Flush()
		_, _ = w.Write(sound[500:])
	}))
	t.Cleanup(pod.Close)
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL+"/feed")
	for _, name := range []string{"sized", "unsized"} {
		for _, c := range []struct {
			ranged, ifRange string
			status          int
			body, says      string
		}{
			{"bytes=0-", "", 206, string(sound), "bytes 0-999/1000"},
			{"bytes=0-1", "", 206, "01", "bytes 0-1/1000"},
			{"bytes=503-", "", 206, string(sound[503:]), "bytes 503-999/1000"},
			{"bytes=503-5000", `"1"`, 206, string(sound[503:]), "bytes 503-999/1000"},
			{"bytes=-4", "", 206, "6789", "bytes 996-999/1000"},
			{"bytes=1000-", "", 416, "", "bytes */1000"},
			{"bytes=503-", `"0"`, 200, string(sound), ""}, // another sound than the one the player knows
			{"bytes=0-1,5-6", "", 200, string(sound), ""},
			{"bytes=9-3", "", 200, string(sound), ""},
			{"", "", 200, string(sound), ""},
		} {
			r := httptest.NewRequest("GET", at[name]+"/audio", nil)
			r.Header.Set("Cookie", b.cookie)
			if c.ranged != "" {
				r.Header.Set("Range", c.ranged)
			}
			if c.ifRange != "" {
				r.Header.Set("If-Range", c.ifRange)
			}
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			h := w.Header()
			if w.Code != c.status || w.Body.String() != c.body || h.Get("Content-Range") != c.says {
				t.Errorf("%s %q: %d, %d bytes, %v", name, c.ranged, w.Code, w.Body.Len(), h)
			}
			if w.Code == 206 && (h.Get("Content-Length") != strconv.Itoa(len(c.body)) || h.Get("Accept-Ranges") != "bytes" || h.Get("Content-Type") != "audio/mpeg") {
				t.Errorf("%s %q: %v", name, c.ranged, h)
			}
		}
	}
	if n := asked.Load(); n != 11 { // once for each request, and once to count
		t.Errorf("the host without a size was asked %d times", n)
	}
}

// A host that fails while its episode is counted is asked again the next time: the episode is not a broadcast for good.
func TestAudioSizeAfterAFailure(t *testing.T) {
	var asked atomic.Int32
	pod := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/feed" {
			_, _ = w.Write([]byte(`<rss version="2.0"><channel><title>Pod</title><item><title>one</title><guid>one</guid><enclosure url="/one.mp3" type="audio/mpeg" length="7"/></item></channel></rss>`))
			return
		}
		if asked.Add(1) == 2 { // the first answer is to the player, the second is counted
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("01234"))
		w.(http.Flusher).Flush()
		_, _ = w.Write([]byte("56789"))
	}))
	t.Cleanup(pod.Close)
	s := newServer(t, "http://localhost:8080", false)
	b, at, _ := listener(t, s, pod.URL+"/feed")
	for i, want := range []struct {
		status int
		body   string
	}{{200, "0123456789"}, {206, "3456789"}} {
		r := httptest.NewRequest("GET", at["one"]+"/audio", nil)
		r.Header.Set("Cookie", b.cookie)
		r.Header.Set("Range", "bytes=3-")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != want.status || w.Body.String() != want.body {
			t.Errorf("request %d: %d %q", i+1, w.Code, w.Body.String())
		}
	}
}
