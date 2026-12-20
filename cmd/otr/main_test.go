package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	var patched []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer otr_test" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"error":{"code":"token","message":"This token is not valid any more."}}`)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/status":
			_, _ = io.WriteString(w, `{"me":{"name":"Ada","email":"a@example.com","role":"owner"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("q") == "sqlite db" && r.URL.Query().Get("show") == "all":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite","read":false}]}`)
		case r.URL.Path == "/api/v1/items/7" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"item":{"id":7,"source":"News","title":"Why SQLite","url":"https://x/7","published":"2026-12-20T10:00:00Z","content":"<p>One file.</p><p>Two.</p>"}}`)
		case r.URL.Path == "/api/v1/edition":
			_, _ = io.WriteString(w, `{"since":"2026-12-19T12:00:00Z","stories":[{"story":3,"lead":{"id":8,"source":"Wire","title":"Rates cut"},"also":[{"id":9,"source":"Daily","title":"Bank cuts rates"}],"sources":2}],"more":4}`)
		case r.URL.Path == "/api/v1/edition/done":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "GET":
			_, _ = io.WriteString(w, `{"watchers":[{"id":"w1","name":"SQLite","words":"sqlite","new":3}]}`)
		case r.URL.Path == "/api/v1/watchers" && r.Method == "POST":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			_, _ = io.WriteString(w, `{"watcher":{"id":"w2","name":"go release"}}`)
		case r.URL.Path == "/api/v1/items" && r.URL.Query().Get("watcher") == "w1" && r.URL.Query().Get("new") == "1":
			_, _ = io.WriteString(w, `{"items":[{"id":7,"source":"News","title":"Why SQLite"}]}`)
		case r.URL.Path == "/api/v1/watchers/w1/seen":
			patched = append(patched, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "PATCH":
			raw, _ := io.ReadAll(r.Body)
			patched = append(patched, r.URL.Path+" "+string(raw))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("OTR_URL", "")
	t.Setenv("OTR_TOKEN", "")

	do := func(args ...string) (string, error) {
		var out bytes.Buffer
		err := run(t.Context(), args, &out)
		return out.String(), err
	}
	if _, err := do("list"); err == nil || !strings.Contains(err.Error(), "otr login") {
		t.Fatalf("not signed in: %v", err)
	}
	if _, err := do("login", srv.URL, "otr_wrong"); err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Fatalf("wrong token: %v", err)
	}
	out, err := do("login", srv.URL+"/some/page", "otr_test")
	if err != nil || !strings.Contains(out, "Ada") {
		t.Fatalf("login: %q %v", out, err)
	}
	p, _ := configPath()
	if st, err := os.Stat(p); err != nil || st.Mode().Perm() != 0o600 || filepath.Base(filepath.Dir(p)) != "otr" {
		t.Fatalf("config %v %v", st, err)
	}

	if out, err := do("list", "sqlite", "db"); err != nil || !strings.Contains(out, "7") || !strings.Contains(out, "Why SQLite") {
		t.Fatalf("list: %q %v", out, err)
	}
	if out, err := do("read", "7"); err != nil || !strings.Contains(out, "One file.\nTwo.") || !strings.Contains(out, "20 December 2026") {
		t.Fatalf("read: %q %v", out, err)
	}
	if _, err := do("mark", "7", "8", "-unread"); err != nil {
		t.Fatal(err)
	}
	if strings.Join(patched, ";") != `/api/v1/items/7 {"read":false};/api/v1/items/8 {"read":false}` {
		t.Fatalf("patched %v", patched)
	}
	if out, err := do("edition"); err != nil || !strings.Contains(out, "Rates cut  (2 sources)") || !strings.Contains(out, "And 4 more") {
		t.Fatalf("edition: %q %v", out, err)
	}
	patched = nil
	if out, err := do("edition", "-done"); err != nil || !strings.Contains(out, "2 articles") || strings.Join(patched, ";") != `/api/v1/edition/done {"ids":[8,9]}` {
		t.Fatalf("edition -done: %q %v %v", out, err, patched)
	}
	if out, err := do("watch"); err != nil || !strings.Contains(out, "w1  3 new  SQLite") {
		t.Fatalf("watch: %q %v", out, err)
	}
	patched = nil
	if out, err := do("watch", "go", "release"); err != nil || !strings.Contains(out, `Watching "go release"`) || patched[0] != `/api/v1/watchers {"words":"go release"}` {
		t.Fatalf("watch words: %q %v %v", out, err, patched)
	}
	patched = nil
	if out, err := do("watch", "-news", "w1"); err != nil || !strings.Contains(out, "Why SQLite") || strings.Join(patched, ";") != "/api/v1/watchers/w1/seen" {
		t.Fatalf("watch -news: %q %v %v", out, err, patched)
	}
	if _, err := do("mark", "seven"); err == nil {
		t.Fatal("a word taken as an id")
	}
	out, err = do("mcp")
	var snippet map[string]any
	if err != nil || json.Unmarshal([]byte(out[:strings.Index(out, "\n\n")]), &snippet) != nil || !strings.Contains(out, srv.URL+"/mcp") {
		t.Fatalf("mcp: %q %v", out, err)
	}
	if _, err := do("nothing"); err == nil {
		t.Fatal("an unknown command")
	}
}
