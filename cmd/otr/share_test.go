package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLIShare(t *testing.T) {
	var last string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last = strings.TrimSpace(r.Method + " " + r.URL.EscapedPath() + " " + string(raw))
		switch {
		case r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/api/v1/labels":
			_, _ = io.WriteString(w, `{"labels":[{"label":"Private","unread":2},{"label":"For Anna","unread":1,"shared":true}]}`)
		default:
			_, _ = io.WriteString(w, `{"feed":{"url":"https://read.example.com/feed/abc","whole":true,"since":"2026-12-23T08:00:00Z"}}`)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	const address = "For Anna (whole articles)\n  https://read.example.com/feed/abc\n"
	for _, c := range []struct {
		args       []string
		sent, says string
	}{
		{nil, "GET /api/v1/labels/For%20Anna/feed", address},
		{[]string{"For Anna"}, "PUT /api/v1/labels/For%20Anna/feed {}", address},
		{[]string{"For Anna", "-whole"}, `PUT /api/v1/labels/For%20Anna/feed {"whole":true}`, address},
		{[]string{"For Anna", "-whole=false"}, `PUT /api/v1/labels/For%20Anna/feed {"whole":false}`, address},
		{[]string{"For Anna", "-renew"}, "POST /api/v1/labels/For%20Anna/feed/renew", address},
		{[]string{"For Anna", "-stop"}, "DELETE /api/v1/labels/For%20Anna/feed", "For Anna is no longer shared.\n"},
	} {
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"share"}, c.args...), &out); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if last != c.sent || out.String() != c.says {
			t.Errorf("%v sent %q and said %q", c.args, last, out.String())
		}
	}
	// Two names are most likely one without its quotes: nothing is shared by guessing.
	for _, args := range [][]string{{"For", "Anna"}, {"-stop"}, {"Anna", "-renew", "-stop"}} {
		if err := run(t.Context(), append([]string{"share"}, args...), io.Discard); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
}
