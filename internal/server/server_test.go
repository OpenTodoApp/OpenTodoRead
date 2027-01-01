package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// emptyDatabase is a new server's database, made once: each test takes a copy, because running every migration for each
// was most of the time the tests took.
var emptyDatabase = sync.OnceValues(func() ([]byte, error) {
	dir, err := os.MkdirTemp("", "otr-empty-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	st, err := store.Open(context.Background(), dir)
	if err != nil {
		return nil, err
	}
	if err := st.Close(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(dir, store.File))
})

func newServer(t *testing.T, public string, demo bool) *Server {
	t.Helper()
	dir := t.TempDir()
	db, err := emptyDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, store.File), db, 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	u, _ := url.Parse(public)
	app := fstest.MapFS{
		"index.html":      {Data: []byte("<!doctype html><title>OpenTodo Read</title>")},
		"assets/app-1.js": {Data: []byte("1")},
		".hidden":         {Data: []byte("no")},
	}
	log := slog.New(slog.DiscardHandler)
	client := outbound.New("test", true) // the test feeds are on this machine
	signer := content.Signer{Key: []byte("test")}
	f := &fetch.Fetcher{Store: st, Client: client, Signer: signer, Log: log, Now: time.Now}
	s := New(Config{PublicURL: u, Demo: demo, Version: "test", SetupCode: "ABCD-EFGH-JKMN", Store: st, Fetcher: f, Client: client,
		ModelHTTP: outbound.ForModel("test"), SoundHTTP: outbound.ForSound("test"),
		Signer: signer, App: app, Log: log, Now: time.Now})
	if demo {
		if err := s.PrepareDemo(t.Context()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.closeSandboxes)
	}
	return s
}

func do(s *Server, method, target, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader("{}"))
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestEveryRouteHasAPolicy(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	for _, r := range s.routes {
		if r.policy.kind == "public" && r.policy.reason == "" {
			t.Errorf("%s is public without a reason", r.pattern)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("a route without a policy was accepted")
		}
	}()
	s.handle("GET /x", policy{}, nil)
}

func TestHealthAndStatus(t *testing.T) {
	s := newServer(t, "https://demo-read.open-todo.app", true)
	if w := do(s, "GET", "/healthz", ""); w.Code != 200 {
		t.Fatalf("healthz %d", w.Code)
	}
	w := do(s, "GET", "/api/v1/status", "")
	var got struct {
		Version string
		Demo    bool
		Setup   bool
	}
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil || got.Version != "test" || !got.Demo || got.Setup {
		t.Fatalf("status %d %+v %v", w.Code, got, err)
	}
	if w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Strict-Transport-Security") == "" {
		t.Errorf("headers %v", w.Header())
	}
}

func TestSignedOutAndUnknownRoutes(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	w := do(s, "GET", "/api/v1/sources", "")
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "signed_out") {
		t.Fatalf("signed out: %d %s", w.Code, w.Body)
	}
	if w := do(s, "GET", "/nothing.js", ""); w.Code != 404 {
		t.Fatalf("missing file: %d", w.Code)
	}
	if w := do(s, "GET", "/.hidden", ""); w.Code != 404 {
		t.Fatalf("hidden file: %d", w.Code)
	}
}

func TestChangesFromAnotherSiteAreRefused(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	if w := do(s, "POST", "/api/v1/sources", "https://evil.example"); w.Code != http.StatusForbidden {
		t.Fatalf("other origin: %d", w.Code)
	}
	if w := do(s, "POST", "/api/v1/sources", ""); w.Code != http.StatusForbidden {
		t.Fatalf("no origin: %d", w.Code)
	}
	if w := do(s, "POST", "/api/v1/sources", "http://localhost:8080"); w.Code != http.StatusUnauthorized {
		t.Fatalf("own origin: %d", w.Code)
	}
}

// A client asks /mcp once without a token, from its own servers, and must hear 401; the app's cookie changes nothing,
// not even from the app's own page.
func TestMCPNeedsAToken(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	b.must(401, "POST", "/mcp", nil)
	for _, origin := range []string{"", "https://claude.ai", "http://localhost:8080"} {
		if w := do(s, "POST", "/mcp", origin); w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "no_token") {
			t.Fatalf("from %q: %d %s", origin, w.Code, w.Body)
		}
	}
}

func TestAppFiles(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	w := do(s, "GET", "/", "")
	body, _ := io.ReadAll(w.Body)
	if w.Code != 200 || !strings.Contains(string(body), "OpenTodo Read") || w.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("index: %d %s", w.Code, body)
	}
	if w := do(s, "GET", "/assets/app-1.js", ""); !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset cache: %v", w.Header())
	}
	// The settings' addresses are the app's page; anything else unknown is not found.
	for _, p := range []string{"/settings", "/settings/rules", "/sources", "/statistics", "/galaxy", "/collections", "/tidy", "/time", "/explore", "/listen", "/podcasts", "/podcasts/a1", "/atlas", "/atlas/12", "/memory", "/library", "/share"} {
		if w := do(s, "GET", p, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "OpenTodo Read") {
			t.Fatalf("%s: %d", p, w.Code)
		}
	}
	if w := do(s, "GET", "/nothing", ""); w.Code != 404 {
		t.Fatalf("unknown: %d", w.Code)
	}
}
