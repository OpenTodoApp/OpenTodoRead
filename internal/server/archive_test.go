package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

// blog serves a feed of the ten newest of its articles, one a day, and the older ones behind ?paged=N.
func blog(t *testing.T, articles int) *httptest.Server {
	now := time.Now()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, _ := strconv.Atoi(r.URL.Query().Get("paged"))
		from := max(page-1, 0) * 10
		if r.URL.Path != "/feed" || from >= articles {
			http.NotFound(w, r)
			return
		}
		var items strings.Builder
		for i := from; i < min(from+10, articles); i++ {
			fmt.Fprintf(&items, `<item><title>Day %d</title><guid>d%d</guid><link>https://blog.test/%d</link><pubDate>%s</pubDate><description>Words.</description></item>`,
				i, i, i, now.Add(-time.Duration(i+1)*24*time.Hour).UTC().Format(time.RFC1123Z))
		}
		fmt.Fprintf(w, `<rss version="2.0"><channel><title>Daily</title><link>https://blog.test/</link>%s</channel></rss>`, items.String())
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestWholeArchive(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.Fetcher.ArchivePause = time.Millisecond
	site := blog(t, 34)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	id := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": site.URL + "/feed"})["source"].(map[string]any)["id"].(string)
	archive := func(what any) map[string]any {
		t.Helper()
		a, _ := only(t, what.(map[string]any))["archive"].(map[string]any)
		return a
	}
	if a := archive(b.must(200, "GET", "/api/v1/sources", nil)); a != nil {
		t.Fatalf("an archive nobody asked for: %v", a)
	}

	// Asking begins it; the older articles come in behind, as read.
	if a := archive(b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{id}, "archive": true})); a["state"] != "reading" || a["articles"] != 10.0 {
		t.Fatalf("asked %v", a)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { s.archiver(ctx); close(done) }()
	defer func() { stop(); <-done }()
	var a map[string]any
	for end := time.Now().Add(20 * time.Second); a["state"] != "done"; time.Sleep(20 * time.Millisecond) {
		if a = archive(b.must(200, "GET", "/api/v1/sources", nil)); time.Now().After(end) {
			t.Fatalf("not done: %v", a)
		}
	}
	oldest, err := time.Parse(time.RFC3339, a["oldest"].(string))
	if err != nil || a["articles"] != 34.0 || a["left"] != nil || a["error"] != nil || time.Since(oldest) < 33*24*time.Hour {
		t.Fatalf("done %v %v", a, err)
	}
	src := only(t, b.must(200, "GET", "/api/v1/sources", nil))
	if src["unread"] != 10.0 {
		t.Fatalf("unread %v", src["unread"])
	}

	// Off, it says nothing of it any more; the articles stay until the next fetch has new ones.
	if a := archive(b.must(200, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{id}, "archive": false})); a != nil {
		t.Fatalf("off %v", a)
	}
	b.must(400, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []string{id}, "archive": true, "notify": true})
}
