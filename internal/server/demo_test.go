package server

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// demoClock is moved by the test while a sandbox's workers read it.
type demoClock struct{ at atomic.Pointer[time.Time] }

func (c *demoClock) now() time.Time { return *c.at.Load() }

func (c *demoClock) advance(d time.Duration) {
	at := c.now().Add(d)
	c.at.Store(&at)
}

func demoServer(t *testing.T) (*Server, *demoClock) {
	t.Helper()
	s := newServer(t, "http://localhost:8080", true)
	now := time.Now()
	clock := &demoClock{}
	clock.at.Store(&now)
	s.Now = clock.now
	src, err := s.Store.SourceByURL(t.Context(), DemoSources[0].URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Store.AddItems(t.Context(), src.ID, []store.NewItem{{GUID: "1", URL: "https://go.dev/1", Title: "Go news", Published: now}}, now); err != nil {
		t.Fatal(err)
	}
	return s, clock
}

func sandboxFolders(t *testing.T, s *Server) int {
	t.Helper()
	list, err := os.ReadDir(filepath.Join(s.Store.Dir(), demoFolder))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return len(list)
}

// A visitor sees nothing of another's, nor leaves anything in the demo (OpenSpec: accounts, "The demo gives each
// visitor a sandbox").
func TestDemoVisitorsAreApart(t *testing.T) {
	s, clock := demoServer(t)
	a, b := &browser{t: t, s: s}, &browser{t: t, s: s}
	a.must(200, "POST", "/api/v1/demo", nil)
	b.must(200, "POST", "/api/v1/demo", nil)
	items := a.must(200, "GET", "/api/v1/items", nil)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("the demo's articles: %v", items)
	}
	id := fmt.Sprint(items[0].(map[string]any)["id"])
	a.must(204, "PUT", "/api/v1/items/"+id+"/labels/Mine", nil)
	a.must(204, "PATCH", "/api/v1/items/"+id, map[string]bool{"read": true})
	if l := b.must(200, "GET", "/api/v1/labels", nil)["labels"].([]any); len(l) != 0 {
		t.Fatalf("another visitor's collection: %v", l)
	}
	if l := b.must(200, "GET", "/api/v1/items", nil)["items"].([]any); len(l) != 1 {
		t.Fatalf("read by another visitor: %v", l)
	}
	if l, err := s.Store.Labels(t.Context()); err != nil || len(l) != 0 {
		t.Fatalf("left in the demo: %v %v", l, err)
	}
	if n := sandboxFolders(t, s); n != 2 {
		t.Fatalf("%d sandboxes", n)
	}

	// The statistics have an example to show, which is not in the demo's own database.
	if st := a.must(200, "GET", "/api/v1/stats", nil); st["totals"].(map[string]any)["opened"].(float64) < 20 || st["before"] == nil || len(st["insights"].([]any)) == 0 {
		t.Fatalf("the demo's statistics: %v", st["totals"])
	}
	if own, err := s.Store.ActivityByKey(t.Context(), clock.now().AddDate(-1, 0, 0), clock.now().AddDate(0, 0, 1)); err != nil || len(own) > 2 {
		t.Fatalf("left in the demo: %v %v", own, err)
	}

	// After a day it is gone, also from the disk.
	clock.advance(demoLasts)
	a.must(401, "GET", "/api/v1/items", nil)
	s.expireSandboxes()
	if n := sandboxFolders(t, s); n != 0 {
		t.Fatalf("%d sandboxes after a day", n)
	}
}

func TestDemoIsBounded(t *testing.T) {
	s, clock := demoServer(t)
	first := &browser{t: t, s: s}
	first.must(200, "POST", "/api/v1/demo", nil)
	for len(s.boxes.all) < demoMost { // the rest stand in: only how long they went unused counts
		s.boxes.all[fmt.Sprint(len(s.boxes.all))] = &sandbox{used: clock.now(), until: clock.now().Add(demoLasts)}
	}
	(&browser{t: t, s: s}).must(503, "POST", "/api/v1/demo", nil)
	clock.advance(demoIdle)
	for k, b := range s.boxes.all {
		if b.Server == nil {
			b.used = clock.now()
			s.boxes.all[k] = b
		}
	}
	(&browser{t: t, s: s}).must(200, "POST", "/api/v1/demo", nil)
	first.must(401, "GET", "/api/v1/items", nil)
	if n := sandboxFolders(t, s); n != 1 || len(s.boxes.all) != demoMost {
		t.Fatalf("%d folders, %d sandboxes", n, len(s.boxes.all))
	}
	for k, b := range s.boxes.all {
		if b.Server == nil {
			delete(s.boxes.all, k)
		}
	}
}

// What a stopped server left of its visitors goes when it starts again; the demo's own articles stay.
func TestDemoStartsClean(t *testing.T) {
	s, _ := demoServer(t)
	left := filepath.Join(s.Store.Dir(), demoFolder, "left")
	if err := os.MkdirAll(left, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Store.Subscribe(t.Context(), "https://gone.example/feed", "Gone", "", "", s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareDemo(t.Context()); err != nil {
		t.Fatal(err)
	}
	if subs, err := s.Store.Subscriptions(t.Context(), s.Now()); err != nil || len(subs) != len(DemoSources) {
		t.Fatalf("%d sources, %d in the list: %v", len(subs), len(DemoSources), err)
	}
	if n := sandboxFolders(t, s); n != 0 {
		t.Fatalf("%d left", n)
	}
	if l, err := s.Store.Items(t.Context(), store.Query{}); err != nil || len(l) != 1 {
		t.Fatalf("the demo's articles: %v %v", l, err)
	}
}

// Search engines leave the demo out, a visitor's sandbox too, and never a server of one's own (OpenSpec: server, "The
// server says what it is").
func TestDemoIsNotIndexed(t *testing.T) {
	demo, _ := demoServer(t)
	made := do(demo, "POST", "/api/v1/demo", "http://localhost:8080")
	if made.Code >= 300 || len(made.Result().Cookies()) == 0 {
		t.Fatalf("sandbox: %d %s", made.Code, made.Body)
	}
	for _, path := range []string{"/", "/sources", "/api/v1/status", "/nothing"} {
		if got := do(demo, "GET", path, "").Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
			t.Errorf("%s: %q", path, got)
		}
		r := httptest.NewRequest("GET", path, nil)
		r.AddCookie(made.Result().Cookies()[0])
		w := httptest.NewRecorder()
		demo.ServeHTTP(w, r)
		if got := w.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
			t.Errorf("%s in a sandbox: %q", path, got)
		}
	}
	if got := do(newServer(t, "http://localhost:8080", false), "GET", "/", "").Header().Get("X-Robots-Tag"); got != "" {
		t.Errorf("without the demo: %q", got)
	}
}
