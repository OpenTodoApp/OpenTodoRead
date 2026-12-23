package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestCLIListOrder(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		sent = append(sent, r.Method+" "+r.URL.String()+" "+string(bytes.TrimSpace(raw)))
		if r.Method == "PUT" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_, _ = io.WriteString(w, `{"items":[],"order":"oldest"}`)
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	for _, c := range []struct{ args, want []string }{
		{[]string{"-source", "s1", "-order", "oldest"}, []string{"GET /api/v1/items?order=oldest&show=unread&source=s1 "}},
		{[]string{"-folder", "Tech", "-order", "oldest", "-remember"}, []string{
			`PUT /api/v1/items/order {"folder":"Tech","order":"oldest","source":""}`,
			"GET /api/v1/items?folder=Tech&order=oldest&show=unread "}},
		{[]string{"-remember"}, nil},
		{[]string{"-order", "oldest", "-remember"}, nil},
	} {
		sent = nil
		err := run(t.Context(), append([]string{"list"}, c.args...), io.Discard)
		if (err != nil) != (c.want == nil) || !slices.Equal(sent, c.want) {
			t.Errorf("%v sent %q: %v", c.args, sent, err)
		}
	}
}
