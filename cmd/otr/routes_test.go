package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLIRoutes(t *testing.T) {
	var last string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last = r.Method + " " + r.URL.RequestURI() + " " + string(raw)
		switch {
		case r.Method == "PATCH" || r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "GET" && (r.URL.RequestURI() == "/api/v1/routes" || r.URL.Path == "/api/v1/memory/4/routes"):
			_, _ = io.WriteString(w, `{"routes":[{"id":2,"title":"Do simple things last?","answer":"Yes","articles":3,"in":true}]}`)
		default:
			_, _ = io.WriteString(w, `{"route":{"id":2,"title":"Do simple things last?","answer":"Yes"},"steps":[
				{"id":5,"kept":{"id":4,"title":"Why SQLite","source":"News","quote":"One file"},"bond":"supports","text":"No joints","addedBy":"ai","at":"2026-12-21T10:00:00Z"},
				{"id":6,"text":"Yes","at":"2026-12-21T11:00:00Z"}],"next":[{"kind":"side","kept":{"id":7,"title":"Bridges","source":"Stones"}}]}`)
		}
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	for _, c := range []struct {
		args []string
		sent string
		says []string
	}{
		{[]string{}, "GET /api/v1/routes ", []string{"Do simple things last?", "3 articles"}},
		{[]string{"-kept", "4"}, "GET /api/v1/memory/4/routes ", []string{"already in it"}},
		{[]string{"2", "-turn", "1"}, "GET /api/v1/routes/2?turn=1 ", nil},
		{[]string{"-step", "5", "-place", "1"}, `PATCH /api/v1/steps/5 {"place":0}`, []string{"Step changed."}},
		{[]string{"2"}, "GET /api/v1/routes/2 ", []string{"Now: Yes", "Why SQLite · News (otr kept 4) (added by an AI)", "supports: No joints", "“One file”", "thought: Yes", "side  7  Bridges · Stones"}},
		{[]string{"-new", "Why?", "-think", "Because"}, `POST /api/v1/routes {"answer":"Because","title":"Why?"}`, nil},
		{[]string{"2", "-add", "4", "-bond", "supports", "-why", "No joints"}, `POST /api/v1/routes/2/steps {"bond":"supports","keptId":4,"text":"No joints"}`, nil},
		{[]string{"2", "-think", "No"}, `POST /api/v1/routes/2/steps {"text":"No"}`, nil},
		{[]string{"2", "-rename", "What?"}, `PATCH /api/v1/routes/2 {"title":"What?"}`, nil},
		{[]string{"-step", "5", "-bond", "deepens"}, `PATCH /api/v1/steps/5 {"bond":"deepens"}`, nil},
		{[]string{"-step", "5", "-undo"}, "DELETE /api/v1/steps/5 ", nil},
		{[]string{"-rm", "2"}, "DELETE /api/v1/routes/2 ", nil},
	} {
		var out bytes.Buffer
		if err := run(context.Background(), append([]string{"routes"}, c.args...), &out); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if last != c.sent {
			t.Errorf("%v sent %q, want %q", c.args, last, c.sent)
		}
		for _, s := range c.says {
			if !strings.Contains(out.String(), s) {
				t.Errorf("%v does not say %q: %s", c.args, s, out.String())
			}
		}
	}
	for _, args := range [][]string{{"-think", "x"}, {"why", "not"}, {"-step", "5"}, {"-rm", "x"}} {
		if err := run(context.Background(), append([]string{"routes"}, args...), io.Discard); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}
