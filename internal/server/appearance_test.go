package server

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestAppearance(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/appearance", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	out := &browser{t: t, s: s}
	out.must(401, "PATCH", "/api/v1/appearance", map[string]string{"mode": "dark"})
	out.must(401, "POST", "/api/v1/appearance/themes", map[string]any{"theme": map[string]any{}})
	out.must(401, "DELETE", "/api/v1/appearance/themes/x", nil)

	is := func(a map[string]any, mode, light, dark string) {
		t.Helper()
		if a["mode"] != mode || a["light"] != light || a["dark"] != dark {
			t.Fatalf("mode %v, light %v, dark %v", a["mode"], a["light"], a["dark"])
		}
	}
	a := b.must(200, "GET", "/api/v1/appearance", nil)
	is(a, "system", "builtin:opentodo-light", "builtin:opentodo-dark")
	if n := len(a["themes"].([]any)); n != 16 {
		t.Fatalf("%d themes", n)
	}
	is(b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"dark": "builtin:nord"}), "system", "builtin:opentodo-light", "builtin:nord")
	is(b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"mode": "dark"}), "dark", "builtin:opentodo-light", "builtin:nord")
	for _, bad := range []map[string]string{{"mode": "sepia"}, {"light": "builtin:nord"}, {"dark": "builtin:nope"}, {"dark": "user:nope"}, {"dark": "nord"}} {
		b.must(400, "PATCH", "/api/v1/appearance", bad)
	}

	// An accent of one's own, in every theme, and back to the theme's.
	if a = b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"accent": "#3263C3"}); a["accent"] != "#3263c3" {
		t.Fatalf("accent %v", a["accent"])
	}
	is(a, "dark", "builtin:opentodo-light", "builtin:nord")
	for _, bad := range []string{"blue", "#fff", "#3263c3;", "url(x)", "#3263c3\n"} {
		b.must(400, "PATCH", "/api/v1/appearance", map[string]string{"accent": bad})
	}
	if a = b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"accent": ""}); a["accent"] != "" {
		t.Fatalf("accent %v", a["accent"])
	}

	// The folders in the sidebar: off until asked for, and left alone by the other changes.
	if a["sidebarFolders"] != false {
		t.Fatalf("folders %v", a["sidebarFolders"])
	}
	b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"sidebarFolders": true})
	b.must(400, "PATCH", "/api/v1/appearance", map[string]any{"sidebarFolders": "maybe"})
	if a = b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"mode": "dark"}); a["sidebarFolders"] != true {
		t.Fatalf("folders %v", a["sidebarFolders"])
	}

	// Five at a time and the suggestions: on until the person says otherwise, each on its own.
	if a["fiveAtATime"] != true || a["suggestions"] != true {
		t.Fatalf("five %v, suggestions %v", a["fiveAtATime"], a["suggestions"])
	}
	b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"fiveAtATime": false})
	if a = b.must(200, "PATCH", "/api/v1/appearance", map[string]string{"mode": "dark"}); a["fiveAtATime"] != false || a["suggestions"] != true {
		t.Fatalf("five %v, suggestions %v", a["fiveAtATime"], a["suggestions"])
	}
	if a = b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"fiveAtATime": true, "suggestions": false}); a["fiveAtATime"] != true || a["suggestions"] != false {
		t.Fatalf("five %v, suggestions %v", a["fiveAtATime"], a["suggestions"])
	}

	// A theme exported from OpenTodo, chosen as it is added; the same one twice is there once.
	theme := func(file string) (doc map[string]any) {
		raw, err := os.ReadFile("../themes/testdata/" + file)
		if err == nil {
			err = json.Unmarshal(raw, &doc)
		}
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	mine := theme("valid/seeds-only-dark.json")
	a = b.must(201, "POST", "/api/v1/appearance/themes", map[string]any{"theme": mine, "use": true})
	id := a["id"].(string)
	is(a, "dark", "builtin:opentodo-light", id)
	last := a["themes"].([]any)[16].(map[string]any)
	if last["id"] != id || last["name"] != mine["name"] || last["theme"].(map[string]any)["id"] != strings.TrimPrefix(id, "user:") {
		t.Fatalf("mine %v", last)
	}
	if a = b.must(201, "POST", "/api/v1/appearance/themes", map[string]any{"theme": mine}); a["id"] != id || len(a["themes"].([]any)) != 17 {
		t.Fatalf("added twice: %v", a["id"])
	}
	for _, bad := range []string{"invalid/css-url.json", "invalid/newer-format.json", "invalid/missing-seed.json"} {
		b.must(400, "POST", "/api/v1/appearance/themes", map[string]any{"theme": theme(bad)})
	}
	b.must(400, "POST", "/api/v1/appearance/themes", map[string]any{})
	for i := 1; i < 20; i++ {
		mine["name"] = fmt.Sprint("Mine ", i)
		b.must(201, "POST", "/api/v1/appearance/themes", map[string]any{"theme": mine})
	}
	mine["name"] = "One too many"
	b.must(409, "POST", "/api/v1/appearance/themes", map[string]any{"theme": mine})

	// Removed, the side that used it goes back to OpenTodo's look.
	path := "/api/v1/appearance/themes/" + strings.TrimPrefix(id, "user:")
	is(b.must(200, "DELETE", path, nil), "dark", "builtin:opentodo-light", "builtin:opentodo-dark")
	b.must(404, "DELETE", path, nil)

	// The same through MCP.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	got, failed := tool(t, agent, "set_appearance", map[string]any{"mode": "system", "accent": "#8a46a7", "sidebarFolders": false, "light": "builtin:solarized-light"})
	if failed {
		t.Fatal(got)
	}
	is(got, "system", "builtin:solarized-light", "builtin:opentodo-dark")
	if got["accent"] != "#8a46a7" || got["sidebarFolders"] != false {
		t.Fatalf("accent %v, folders %v", got["accent"], got["sidebarFolders"])
	}
	if got, failed = tool(t, agent, "add_theme", map[string]any{"theme": mine, "use": true}); failed {
		t.Fatal(got)
	}
	is(got, "system", "builtin:solarized-light", got["id"].(string))
	if got, failed = tool(t, agent, "remove_theme", map[string]any{"id": got["id"]}); failed {
		t.Fatal(got)
	}
	is(got, "system", "builtin:solarized-light", "builtin:opentodo-dark")
	if got, failed = tool(t, agent, "appearance", nil); failed || len(got["themes"].([]any)) != 35 {
		t.Fatalf("%v", got)
	}
	if got, failed = tool(t, agent, "add_theme", map[string]any{"theme": map[string]any{"opentodoTheme": 1}}); !failed {
		t.Fatalf("not a theme, yet added: %v", got)
	}
}

// The person's own keys are kept as they are, and an empty object goes back to the app's.
func TestOwnKeys(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	set := func(status int, keys any) map[string]any {
		t.Helper()
		out := b.must(status, "PATCH", "/api/v1/appearance", map[string]any{"keys": keys})
		k, _ := out["keys"].(map[string]any)
		return k
	}
	if k := set(200, map[string][]string{"next": {"j", "Shift+↓"}, "skip": {}}); len(k["next"].([]any)) != 2 || len(k["skip"].([]any)) != 0 {
		t.Errorf("keys %v", k)
	}
	set(400, map[string][]string{"next": {""}})
	set(400, map[string][]string{"<b>": {"j"}})
	set(400, map[string][]string{"next": {"a", "b", "c", "d", "e", "f", "g"}})
	out := b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"readAtEnd": false})
	if len(out["keys"].(map[string]any)) != 2 || out["readAtEnd"] != false {
		t.Errorf("after another change %v", out)
	}
	// What an article does once it is decided on, and when another is opened after it.
	if out["advance"] != true || out["readOnNext"] != false {
		t.Errorf("at first %v, %v", out["advance"], out["readOnNext"])
	}
	out = b.must(200, "PATCH", "/api/v1/appearance", map[string]any{"advance": false, "readOnNext": true})
	if out["advance"] != false || out["readOnNext"] != true || out["readAtEnd"] != false {
		t.Errorf("after both %v", out)
	}
	b.must(400, "PATCH", "/api/v1/appearance", map[string]any{"advance": "maybe"})
	if k := set(200, map[string][]string{}); len(k) != 0 {
		t.Errorf("not back to the app's own: %v", k)
	}
}
