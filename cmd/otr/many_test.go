package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Many addresses, from the arguments or a file, are looked at first; otr add then follows those that can be.
func TestMany(t *testing.T) {
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked = append(asked, r.URL.Path+" "+strings.TrimSpace(string(body)))
		if r.URL.Path == "/api/v1/sources/many" {
			_, _ = w.Write([]byte(`{"added":1,"skipped":0,"full":false,"message":"1 sources added"}`))
			return
		}
		_, _ = w.Write([]byte(`{"left":2,"sources":[{"address":"quay.test","url":"https://quay.test/feed","title":"Quay","folder":"Sea"},
			{"address":"tern.test","url":"https://tern.test/feed","title":"Tern","following":true},{"address":"https://x.com/gull","problem":"closed_site","network":"X"}]}`))
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_x")
	list := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(list, []byte("quay.test\ntern.test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := run(t.Context(), []string{"preview", "-file", list}, &out); err != nil || len(asked) != 1 || asked[0] != `/api/v1/sources/look {"text":"quay.test\ntern.test\n"}` ||
		!strings.Contains(out.String(), "X gives no feed") || !strings.Contains(out.String(), "followed already") || !strings.Contains(out.String(), "2 more addresses") {
		t.Fatalf("%v %v %s", err, asked, out.String())
	}
	asked = nil
	out.Reset()
	if err := run(t.Context(), []string{"add", "quay.test", "tern.test", "-folder", "Birds"}, &out); err != nil || len(asked) != 2 ||
		asked[1] != `/api/v1/sources/many {"sources":[{"url":"https://quay.test/feed","title":"Quay","folder":"Birds"}]}` || !strings.Contains(out.String(), "1 sources added.") {
		t.Fatalf("%v %v %s", err, asked, out.String())
	}
}

func TestStarters(t *testing.T) {
	var sent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			body, _ := io.ReadAll(r.Body)
			sent = strings.TrimSpace(string(body))
			_, _ = w.Write([]byte(`{"added":1,"message":"1 sources added"}`))
			return
		}
		if r.URL.Query().Get("lang") != "it" {
			t.Errorf("asked %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"subjects":[{"id":"space","name":"Spazio","sources":[{"title":"Quay","url":"https://quay.test/feed","siteUrl":"https://quay.test/","lang":"it"},{"title":"Tern","url":"https://tern.test/feed","siteUrl":"https://tern.test/","lang":"en","following":true}]}]}`))
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_x")
	for _, c := range []struct{ args, want string }{{"", "space  Spazio  2 sources"}, {"space", "=  Tern"}, {"space -all", "1 sources added."}} {
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"starters", "-in", "it"}, strings.Fields(c.args)...), &out); err != nil || !strings.Contains(out.String(), c.want) {
			t.Errorf("%q: %v %s", c.args, err, out.String())
		}
	}
	if sent != `{"sources":[{"folder":"Spazio","siteUrl":"https://quay.test/","title":"Quay","url":"https://quay.test/feed"}]}` {
		t.Errorf("sent %s", sent)
	}
	if err := run(t.Context(), []string{"starters", "-in", "it", "cooking"}, io.Discard); err == nil {
		t.Error("an unknown subject is no error")
	}
}
