package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoose(t *testing.T) {
	var asked string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v1/tidy" {
			_, _ = io.WriteString(w, `{"groups":[{"label":"Tech","things":[{"id":7,"title":"Go"},{"kept":3,"title":"A book"}]},`+
				`{"label":"","new":true,"things":[{"id":8,"title":"Bread"}]}],"rest":[{"id":9,"title":"Alone"}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"labels":["Tech"]}`)
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	var out bytes.Buffer
	if err := run(t.Context(), []string{"tidy"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`otr change label "Tech" 7 kept:3`, `otr change label "NAME" 8`, "9  Alone"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in\n%s", want, out.String())
		}
	}
	out.Reset()
	if err := run(t.Context(), []string{"tidy", "7", "kept:3"}, &out); err != nil || out.String() != "Tech\n" {
		t.Errorf("%v, %q", err, out.String())
	}
	if asked != "/api/v1/labels/suggested?ids=7&kept=3" {
		t.Error(asked)
	}
	if err := run(t.Context(), []string{"tidy", "seven"}, &out); err == nil {
		t.Error("a word is no id")
	}
}
