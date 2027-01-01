package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLIFront(t *testing.T) {
	var sent []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		call := r.Method + " " + r.URL.Path
		if r.Method != "GET" {
			sent = append(sent, strings.TrimSpace(call+" "+string(body)))
		}
		switch call {
		case "GET /api/v1/fronts":
			_, _ = io.WriteString(w, `{"fronts":[{"id":"f1","name":"The sea","about":"boats","words":["regatta"],"folders":["Sea"],"sources":["a","b"]}]}`)
		case "POST /api/v1/fronts", "PATCH /api/v1/fronts/f1":
			_, _ = io.WriteString(w, `{"id":"f1","name":"The sea"}`)
		case "GET /api/v1/fronts/f1":
			_, _ = io.WriteString(w, `{"id":"f1","name":"The sea","more":true,"note":"The AI is away.","picks":[{"id":7,"source":"Quay","title":"A regatta","why":"It is about boats","read":true}]}`)
		case "POST /api/v1/fronts/f1/more":
			_, _ = io.WriteString(w, `{"id":"f1","name":"The sea","picks":[]}`)
		case "POST /api/v1/fronts/preview":
			_, _ = io.WriteString(w, `{"picks":[{"id":8,"source":"Quay","title":"A boat"}],"fits":12,"ai":true}`)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	otr := func(args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"front"}, args...), &out); err != nil {
			t.Fatalf("otr front %v: %v", args, err)
		}
		return out.String()
	}
	for _, c := range []struct {
		args []string
		want []string
	}{
		{nil, []string{"f1", "The sea", "about boats · words regatta · folders Sea · 2 sources"}},
		{[]string{"the", "sea"}, []string{"✓ 7", "A regatta", "It is about boats", "The AI is away.", "otr front f1 -more"}},
		{[]string{"f1", "-more"}, []string{"Nothing unread fits it now."}},
		{[]string{"-preview", "-about", "boats"}, []string{"A boat", "12 unread articles", "Your AI chooses"}},
		{[]string{"-add", "My", "sea", "-about", "boats", "-word", "regatta", "-word", "sail", "-not", "war", "-either"}, []string{"Made The sea (f1)"}},
		{[]string{"-change", "The sea", "-word", "", "-name", "Sea"}, []string{"Changed The sea"}},
		{[]string{"-preview", "-change", "f1", "-about", ""}, []string{"A boat"}},
		{[]string{"-rm", "The sea"}, []string{"Removed The sea"}},
		{[]string{"-json"}, []string{`"id":"f1"`, `"draws"`}},
		{[]string{"f1", "-json"}, []string{`"picks":[{"id":7`}},
	} {
		got := otr(c.args...)
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("otr front %v lacks %q:\n%s", c.args, want, got)
			}
		}
	}
	want := []string{
		"POST /api/v1/fronts/f1/more",
		`POST /api/v1/fronts/preview {"about":"boats"}`,
		`POST /api/v1/fronts {"about":"boats","either":true,"except":["war"],"name":"My sea","words":["regatta","sail"]}`,
		`PATCH /api/v1/fronts/f1 {"name":"Sea","words":[]}`,
		`POST /api/v1/fronts/preview {"about":"","collections":null,"either":false,"except":null,"folders":["Sea"],"sources":["a","b"],"words":["regatta"]}`,
		"DELETE /api/v1/fronts/f1",
	}
	if strings.Join(sent, "\n") != strings.Join(want, "\n") {
		t.Errorf("sent\n%s\nwant\n%s", strings.Join(sent, "\n"), strings.Join(want, "\n"))
	}
	for _, bad := range [][]string{{"nowhere"}, {"-change", "f1"}, {"-more"}, {"-rm", "x"}, {"-what"}} {
		if err := run(t.Context(), append([]string{"front"}, bad...), io.Discard); err == nil {
			t.Errorf("otr front %v worked", bad)
		}
	}
}
