package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/opentodo"
)

// appsOpenTodo is an OpenTodo with the list of apps, or from before it, or away.
type appsOpenTodo struct {
	mu          sync.Mutex
	others      []opentodo.App
	self        string // where Read said it is; "" when it is not on the list
	puts        int
	old, broken bool
	full        bool
}

func (f *appsOpenTodo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.broken {
		http.Error(w, "away", http.StatusBadGateway)
		return
	}
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	list := func() {
		out := append([]opentodo.App{}, f.others...)
		if f.self != "" {
			out = append(out, opentodo.App{App: "read", URL: f.self})
		}
		answer(map[string]any{"apps": out})
	}
	switch at := r.Method + " " + r.URL.Path; {
	case r.URL.Path == "/api/v1/me":
		name := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		answer(map[string]any{"user": map[string]string{"name": name}, "auth": map[string]string{"scope": "full"}})
	case r.URL.Path == "/api/v1/projects", r.URL.Path == "/api/v1/labels":
		answer(map[string]any{})
	case f.old:
		http.NotFound(w, r)
	case at == "GET /api/v1/apps":
		list()
	case at == "PUT /api/v1/apps/self" && f.full:
		w.WriteHeader(http.StatusBadRequest)
	case at == "PUT /api/v1/apps/self":
		var a opentodo.App
		_ = json.NewDecoder(r.Body).Decode(&a)
		if a.App != "read" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.self, f.puts = a.URL, f.puts+1
		list()
	case at == "DELETE /api/v1/apps/self":
		f.self = ""
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func (f *appsOpenTodo) set(do func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	do()
}

func (f *appsOpenTodo) said() (string, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.self, f.puts
}

func TestYourApps(t *testing.T) {
	s := newServer(t, "http://read.example", false)
	at := time.Now()
	s.Now = func() time.Time { return at }
	otd := &appsOpenTodo{others: []opentodo.App{{App: "people", URL: "https://people.example"}, {App: "family", URL: "https://home.example/"},
		{App: "read", URL: "https://other-read.example"}, {App: "family", URL: "javascript:alert(1)"}, {App: "No!", URL: "https://no.example"},
		{App: "opentodo", URL: "https://todo.example"}}}
	srv := httptest.NewServer(otd)
	t.Cleanup(srv.Close)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	shown := func() string {
		t.Helper()
		var out []string
		for _, a := range b.must(200, "GET", "/api/v1/opentodo/apps", nil)["apps"].([]any) {
			a := a.(map[string]any)
			out = append(out, fmt.Sprintf("%v %v", a["app"], a["url"]))
		}
		return strings.Join(out, ", ")
	}
	want := func(when, list string) {
		t.Helper()
		if got := shown(); got != list {
			t.Fatalf("%s: %q, want %q", when, got, list)
		}
	}
	said := func(when, self string, puts int) {
		t.Helper()
		if gotSelf, got := otd.said(); gotSelf != self || got != puts {
			t.Fatalf("%s: OpenTodo has %q after %d, want %q after %d", when, gotSelf, got, self, puts)
		}
	}
	later := func(d time.Duration) {
		at = at.Add(d)
		s.syncApps(t.Context(), false)
	}
	const all = "opentodo https://todo.example, family https://home.example, read https://other-read.example, people https://people.example"

	want("not linked", "")
	b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": srv.URL, "token": "anna"})
	said("linked", "http://read.example", 1)
	want("linked", all)

	// The clock: the list is read again at each pass, Read says where it is once a day, or at once when it moved.
	otd.set(func() { otd.others = otd.others[1:] })
	later(time.Second)
	want("woken by a change here", all)
	later(otdEvery)
	said("minutes later", "http://read.example", 1)
	want("minutes later", strings.TrimSuffix(all, ", people https://people.example"))
	later(appsPut)
	said("a day later", "http://read.example", 2)
	s.PublicURL, _ = url.Parse("http://new-read.example")
	later(otdEvery)
	said("moved", "http://new-read.example", 3)

	// Away: the last list. A list with no room: the others are still read.
	otd.set(func() { otd.broken = true })
	later(otdEvery)
	want("away", strings.TrimSuffix(all, ", people https://people.example"))
	otd.set(func() { otd.broken, otd.full, otd.others = false, true, otd.others[:1] })
	later(appsPut)
	want("full, and OpenTodo does not know where it is", "opentodo "+srv.URL+", family https://home.example")

	// Another account: Read leaves the first one's list.
	otd.set(func() { otd.full = false })
	b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": srv.URL, "token": "bea"})
	said("another account", "http://new-read.example", 4)

	// From before the list: OpenTodo alone, until it is updated.
	otd.set(func() { otd.old = true })
	later(otdEvery)
	want("an old OpenTodo", "opentodo "+srv.URL)
	otd.set(func() { otd.old = false })
	later(otdEvery)
	want("updated", "opentodo "+srv.URL+", family https://home.example")

	// Unlinked, also from an OpenTodo that is away.
	b.must(204, "DELETE", "/api/v1/opentodo", nil)
	said("unlinked", "", 5)
	want("unlinked", "")
	b.must(200, "PUT", "/api/v1/opentodo", map[string]any{"url": srv.URL, "token": "bea"})
	otd.set(func() { otd.broken = true })
	b.must(204, "DELETE", "/api/v1/opentodo", nil)
	want("unlinked while away", "")
}

// At home the address is known from the first sign-in; before, there is nothing to say.
func TestNoAddressIsSaidBeforeItIsKnown(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.PublicURL = nil
	if got := s.ownAddress(t.Context()); got != "" {
		t.Fatalf("unknown: %q", got)
	}
	if err := s.Store.SetSetting(t.Context(), "address", []byte("http://192.168.1.4:8080")); err != nil {
		t.Fatal(err)
	}
	if got := s.ownAddress(t.Context()); got != "http://192.168.1.4:8080" {
		t.Fatalf("known: %q", got)
	}
}

// The same cases as OpenTodo's web/src/lib/apps.vectors.json.
func TestCleanAppURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://read.example.com":                "https://read.example.com",
		"HTTPS://Read.Example.com:8443/Books//":   "https://read.example.com:8443/Books",
		"http://192.168.1.4:8081/":                "http://192.168.1.4:8081",
		"http://[fd00::1]:8081":                   "http://[fd00::1]:8081",
		"https://todo.müller.example":             "https://todo.müller.example",
		"":                                        "",
		"read.example.com":                        "",
		"ftp://read.example.com":                  "",
		"javascript:alert(1)":                     "",
		"javascript://example.com/%0Aalert(1)":    "",
		"https://ada:secret@read.example.com":     "",
		"https://read.example.com?next=1":         "",
		"https://read.example.com/#today":         "",
		`https://read.example.com\@evil.example`:  "",
		"https://read.example.com/a b":            "",
		"https://read.example.com/\n":             "",
		"https://read.example.com/\u202egro.live": "",
		"https://read.example.com:port":           "",
	} {
		if got := cleanAppURL(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
