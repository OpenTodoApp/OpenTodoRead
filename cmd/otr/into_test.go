package main

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportInto(t *testing.T) {
	files, last := map[string]string{}, ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = r.URL.RawQuery
		z := zip.NewWriter(w)
		for name, body := range files {
			f, _ := z.Create(name)
			_, _ = io.WriteString(f, body)
		}
		_ = z.Close()
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	dir := filepath.Join(t.TempDir(), "vault")
	export := func(want string, in map[string]string) string {
		t.Helper()
		files = in
		var out bytes.Buffer
		if err := run(t.Context(), []string{"export", "-into", dir}, &out); err != nil {
			t.Fatal(err)
		}
		if last != "format=markdown&since="+want {
			t.Fatalf("asked %q", last)
		}
		return out.String()
	}
	has := func(name, want string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(dir, name))
		if string(got) != want || (want == "") != (err != nil) {
			t.Errorf("%s has %q (%v), want %q", name, got, err, want)
		}
	}
	a, b, c := "memory/Tech/2026-01-01 A (1).md", "memory/Not placed/2026-01-02 B (2).md", "memory/Not placed/2026-01-03 C (3).md"
	if out := export("0", map[string]string{a: "a1", b: "b1", c: "c1", "routes/R (1).md": "r1", "changes.json": `{"cursor":7,"gone":[]}`}); !strings.HasPrefix(out, "4 written, 0 removed") {
		t.Fatal(out)
	}
	// By hand: B is changed. Then on the server A moves, B changes, C is forgotten and the route is gone.
	if err := os.WriteFile(filepath.Join(dir, b), []byte("b1 and mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	moved := "memory/Art/2026-01-01 A (1).md"
	if out := export("7", map[string]string{moved: "a2", b: "b2", "changes.json": `{"cursor":9,"gone":[3]}`}); out != "1 written, 2 removed in "+dir+"\nleft as you changed it: "+b+"\n" {
		t.Fatal(out)
	}
	has(moved, "a2")
	has(a, "")
	has(b, "b1 and mine")
	has(c, "")
	has("routes/R (1).md", "")
	// Nothing changed, and a name that would leave the folder is refused.
	if out := export("9", map[string]string{"changes.json": `{"cursor":9,"gone":[]}`}); !strings.HasPrefix(out, "0 written, 0 removed") {
		t.Fatal(out)
	}
	files = map[string]string{"memory/../../out (4).md": "x", "changes.json": `{"cursor":10}`}
	if err := run(t.Context(), []string{"export", "-into", dir}, io.Discard); err == nil {
		t.Error("a file left the folder")
	}
	if _, err := os.Stat(filepath.Join(dir, "..", "out (4).md")); err == nil {
		t.Error("written outside")
	}
	// The memory of another server does not go in the same folder.
	t.Setenv("OTR_URL", srv.URL+"/other")
	if err := run(t.Context(), []string{"export", "-into", dir}, io.Discard); err == nil || !strings.Contains(err.Error(), "another folder") {
		t.Errorf("another server: %v", err)
	}
}

func TestSharePageOfAKept(t *testing.T) {
	last := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last = r.Method + " " + r.URL.Path + " " + strings.TrimSpace(string(raw))
		if r.Method == "DELETE" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.WriteString(w, `{"page":{"url":"https://read.example.com/shared/abc","since":"2026-12-24T08:00:00Z"}}`)
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	for _, c := range []struct {
		args       []string
		sent, says string
	}{
		{nil, `PUT /api/v1/memory/7/page {"renew":false}`, "https://read.example.com/shared/abc\n"},
		{[]string{"-renew"}, `PUT /api/v1/memory/7/page {"renew":true}`, "https://read.example.com/shared/abc\n"},
		{[]string{"-stop"}, "DELETE /api/v1/memory/7/page ", "Its page has ended.\n"},
	} {
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"share", "-kept", "7"}, c.args...), &out); err != nil || last != c.sent || out.String() != c.says {
			t.Errorf("%v sent %q and said %q (%v)", c.args, last, out.String(), err)
		}
	}
}
