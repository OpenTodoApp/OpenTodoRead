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

func TestCLITheme(t *testing.T) {
	var last string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		last = r.Method + " " + r.URL.Path + " " + string(raw)
		_, _ = io.WriteString(w, `{"mode":"system","light":"builtin:opentodo-light","dark":"builtin:nord","themes":[
			{"id":"builtin:opentodo-light","name":"OpenTodo Light","author":"OpenTodo","kind":"light"},
			{"id":"builtin:nord","name":"Nord","author":"Sven Greb","kind":"dark"},{"id":"user:abc","name":"Mine","author":"A","kind":"light"}]}`)
	}))
	defer srv.Close()
	t.Setenv("OTR_URL", srv.URL)
	t.Setenv("OTR_TOKEN", "otr_test")
	file := filepath.Join(t.TempDir(), "mine.opentodo-theme.json")
	if err := os.WriteFile(file, []byte(`{"opentodoTheme":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args []string
		sent string
	}{
		{nil, "GET /api/v1/appearance "},
		{[]string{"nord", "abc", "dark"}, `PATCH /api/v1/appearance {"dark":"builtin:nord","light":"user:abc","mode":"dark"}`},
		{[]string{"#3263c3"}, `PATCH /api/v1/appearance {"accent":"#3263c3"}`},
		{[]string{"accent"}, `PATCH /api/v1/appearance {"accent":""}`},
		{[]string{"-folders", "on"}, `PATCH /api/v1/appearance {"sidebarFolders":true}`},
		{[]string{"system", "-folders", "off"}, `PATCH /api/v1/appearance {"mode":"system","sidebarFolders":false}`},
		{[]string{"-five", "off", "-suggest", "off"}, `PATCH /api/v1/appearance {"fiveAtATime":false,"suggestions":false}`},
		{[]string{"-file", file}, `POST /api/v1/appearance/themes {"theme":{"opentodoTheme":1},"use":true}`},
		{[]string{"-rm", "user:abc"}, "DELETE /api/v1/appearance/themes/abc "},
	} {
		var out bytes.Buffer
		if err := run(t.Context(), append([]string{"theme"}, c.args...), &out); err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if strings.TrimSpace(last) != strings.TrimSpace(c.sent) {
			t.Errorf("%v sent %q", c.args, last)
		}
		if !strings.Contains(out.String(), "Mode: system") || !strings.Contains(out.String(), "Sven Greb  in use") {
			t.Errorf("%v said %q", c.args, out.String())
		}
	}
	if err := run(t.Context(), []string{"theme", "nope"}, io.Discard); err == nil {
		t.Error("an unknown theme was accepted")
	}
	if err := run(t.Context(), []string{"theme", "-folders", "maybe"}, io.Discard); err == nil {
		t.Error("neither on nor off was accepted")
	}
}
