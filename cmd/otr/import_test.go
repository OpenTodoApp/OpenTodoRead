package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A large file goes in parts, through a proxy that takes little at once and drops a request.
func TestImportLarge(t *testing.T) {
	partPause = time.Millisecond
	var got bytes.Buffer
	var asked []string
	old, dropped, most := false, false, int64(1<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		switch {
		case r.URL.Path != "/api/v1/memory/import/parts":
			asked = append(asked, fmt.Sprint(r.URL.RequestURI(), " ", len(raw)))
			_, _ = io.WriteString(w, `{"from":"Pocket","found":3,"added":2}`)
		case old:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"code":"not_found","message":"Not here."}}`)
		case r.ContentLength < 0 || r.ContentLength > most:
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			_, _ = io.WriteString(w, "<h1>413</h1>")
		case got.Len() > 5<<20 && !dropped:
			dropped = true
			w.WriteHeader(http.StatusBadGateway)
		default:
			if at := r.URL.Query().Get("at"); at != "" && at != fmt.Sprint(got.Len()) {
				t.Errorf("a part at %s, with %d there", at, got.Len())
			}
			got.Write(raw)
			_, _ = fmt.Fprintf(w, `{"upload":"a","size":%d}`, got.Len())
		}
	}))
	defer srv.Close()
	file := bytes.Repeat([]byte("0123456789abcdef"), (wholeMost>>4)+1)
	name := filepath.Join(t.TempDir(), "pocket.zip")
	if err := os.WriteFile(name, file, 0o600); err != nil {
		t.Fatal(err)
	}
	c := &client{config{URL: srv.URL}, &http.Client{}}
	var out struct{ Found int }
	if err := c.bring(t.Context(), "/api/v1/memory/import/preview", []string{name}, &out); err != nil || out.Found != 3 {
		t.Fatal(out, err)
	}
	if !dropped || !bytes.Equal(got.Bytes(), file) || asked[0] != "/api/v1/memory/import/preview?uploads=a 0" {
		t.Fatalf("dropped %t, %d of %d arrived, %v", dropped, got.Len(), len(file), asked)
	}
	// A server of before takes it whole.
	old = true
	if err := c.bring(t.Context(), "/api/v1/memory/import", []string{name}, &out); err != nil || asked[1] != fmt.Sprint("/api/v1/memory/import ", len(file)) {
		t.Fatal(asked, err)
	}
	// Nothing passes.
	old, most = false, 0
	if err := c.bring(t.Context(), "/api/v1/memory/import", []string{name}, &out); err == nil || !strings.Contains(err.Error(), "refused this for its size") {
		t.Fatal(err)
	}
}
