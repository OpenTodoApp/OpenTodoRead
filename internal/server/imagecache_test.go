package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

func TestImageCacheKeepsAndMakesRoom(t *testing.T) {
	c := newImageCache(t.TempDir(), 2500)
	if _, _, ok := c.get("https://a.example/1.png"); ok {
		t.Fatal("found before kept")
	}
	for i := range 3 {
		if err := c.put(fmt.Sprintf("https://a.example/%d.png", i), "image/png", make([]byte, 1000)); err != nil {
			t.Fatal(err)
		}
		// mtimes a second apart, so "least recently used" is clear on any file system
		then := time.Now().Add(time.Duration(i-10) * time.Second)
		_ = os.Chtimes(c.path(fmt.Sprintf("https://a.example/%d.png", i)), then, then)
	}
	// Three images of about 1 KB in a cache of 2.5 KB: the oldest went.
	if _, _, ok := c.get("https://a.example/0.png"); ok {
		t.Error("the least recently used image is still there")
	}
	ct, body, ok := c.get("https://a.example/2.png")
	if !ok || ct != "image/png" || len(body) != 1000 {
		t.Errorf("newest: %q %d %v", ct, len(body), ok)
	}
}

func TestImagesAreAskedOnce(t *testing.T) {
	var asked atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
	}))
	defer origin.Close()
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	for range 3 {
		w, _ := b.call("GET", s.Signer.ImagePath(origin.URL+"/a.png"), nil)
		if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || w.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("image %d %v", w.Code, w.Header())
		}
	}
	if n := asked.Load(); n != 1 {
		t.Fatalf("the site was asked %d times", n)
	}
}
