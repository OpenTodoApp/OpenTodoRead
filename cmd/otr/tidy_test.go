package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMendAndTidy(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(raw))
		switch {
		case r.URL.Path == "/api/v1/sources":
			_, _ = io.WriteString(w, `{"sources":[{"id":"s1","name":"News","care":"broken"},{"id":"s2","name":"Blog"}]}`)
		case r.URL.Path == "/api/v1/sources/folders":
			_, _ = io.WriteString(w, `{"folders":[{"folder":"Sea","sources":[{"id":"s2","name":"Blog"}]}]}`)
		case strings.HasSuffix(r.URL.Path, "/mend"):
			_, _ = io.WriteString(w, `{"outcome":"moved","url":"https://new.test/feed"}`)
		default:
			_, _ = io.WriteString(w, `{}`)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	do := func(args ...string) string {
		t.Helper()
		calls = nil
		var out bytes.Buffer
		if err := run(t.Context(), args, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if out := do("sources", "-mend"); !strings.Contains(out, "moved  News  https://new.test/feed") || strings.Contains(out, "Blog") {
		t.Fatalf("mend: %q", out)
	}
	if do("sources", "-mend", "s2"); calls[len(calls)-1] != "POST /api/v1/sources/s2/mend " {
		t.Fatalf("mend one: %q", calls)
	}
	if out := do("sources", "-tidy"); !strings.Contains(out, "Blog") || len(calls) != 1 {
		t.Fatalf("tidy only shows: %q %q", out, calls)
	}
	if out := do("sources", "-tidy", "-all"); !strings.Contains(out, "Moved: 1.") || !strings.Contains(strings.Join(calls, "\n"), `/bulk {"folder":"Sea","ids":["s2"]}`) {
		t.Fatalf("tidy moves: %q %q", out, calls)
	}
}
