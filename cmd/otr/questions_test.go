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

func TestCLIQuestions(t *testing.T) {
	var last string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last = r.Method + " " + r.URL.Path + " " + string(raw)
		switch {
		case r.Method == "PATCH" || r.Method == "DELETE":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == "GET" && (r.URL.Path == "/api/v1/questions" || r.URL.Path == "/api/v1/memory/4/questions"):
			_, _ = io.WriteString(w, `{"questions":[{"id":2,"question":"Do simple things last?","answer":"Yes","articles":3,"in":true}]}`)
		default:
			_, _ = io.WriteString(w, `{"question":{"id":2,"question":"Do simple things last?","answer":"Yes"},"steps":[
				{"id":5,"kept":{"id":4,"title":"Why SQLite","source":"News","quote":"One file"},"bond":"supports","text":"No joints","addedBy":"ai","at":"2026-12-21T10:00:00Z"},
				{"id":6,"text":"Yes","at":"2026-12-21T11:00:00Z"}],"next":[{"id":7,"title":"Bridges","source":"Stones"}]}`)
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
		{[]string{}, "GET /api/v1/questions ", []string{"Do simple things last?", "3 articles"}},
		{[]string{"-kept", "4"}, "GET /api/v1/memory/4/questions ", []string{"already in it"}},
		{[]string{"2"}, "GET /api/v1/questions/2 ", []string{"Now: Yes", "Why SQLite · News (otr kept 4) (added by an AI)", "supports: No joints", "“One file”", "thought: Yes", "7  Bridges · Stones"}},
		{[]string{"-new", "Why?", "-think", "Because"}, `POST /api/v1/questions {"answer":"Because","question":"Why?"}`, nil},
		{[]string{"2", "-add", "4", "-bond", "supports", "-why", "No joints"}, `POST /api/v1/questions/2/steps {"bond":"supports","keptId":4,"text":"No joints"}`, nil},
		{[]string{"2", "-think", "No"}, `POST /api/v1/questions/2/steps {"text":"No"}`, nil},
		{[]string{"2", "-rename", "What?"}, `PATCH /api/v1/questions/2 {"question":"What?"}`, nil},
		{[]string{"-step", "5", "-bond", "deepens"}, `PATCH /api/v1/steps/5 {"bond":"deepens"}`, nil},
		{[]string{"-step", "5", "-undo"}, "DELETE /api/v1/steps/5 ", nil},
		{[]string{"-rm", "2"}, "DELETE /api/v1/questions/2 ", nil},
	} {
		var out bytes.Buffer
		if err := run(context.Background(), append([]string{"questions"}, c.args...), &out); err != nil {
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
		if err := run(context.Background(), append([]string{"questions"}, args...), io.Discard); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}
