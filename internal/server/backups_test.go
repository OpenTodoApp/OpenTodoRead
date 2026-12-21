package server

import (
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/backup"
)

func TestBackups(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/backups", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	// Without backups set up, the routes say so.
	b.must(404, "GET", "/api/v1/backups", nil)
	s.Backups = &backup.Backups{Store: s.Store, DataDir: s.Store.Dir(), Keep: 7, Version: "test"}

	if list := b.must(200, "GET", "/api/v1/backups", nil)["backups"].([]any); len(list) != 0 {
		t.Fatalf("backups before any: %v", list)
	}
	made := b.must(201, "POST", "/api/v1/backups", nil)["backup"].(map[string]any)
	name := made["name"].(string)
	if !strings.HasPrefix(name, "read-") || made["size"].(float64) <= 0 {
		t.Fatalf("made %v", made)
	}
	view := b.must(200, "GET", "/api/v1/backups", nil)
	if list := view["backups"].([]any); len(list) != 1 || view["keep"].(float64) != 7 {
		t.Fatalf("list %v", view)
	}
	w, _ := b.call("GET", "/api/v1/backups/"+name, nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/gzip" || w.Body.Len() == 0 {
		t.Fatalf("download: %d %s", w.Code, w.Header())
	}
	b.must(404, "GET", "/api/v1/backups/read-19990101-000000.tar.gz", nil)
	b.must(404, "GET", "/api/v1/backups/..%2Fread.db", nil)

	// A token of the owner lists and makes them, but never downloads one: it holds the secrets.
	secret := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "cli"})["secret"].(string)
	cli := &browser{t: t, s: s, token: secret}
	cli.must(200, "GET", "/api/v1/backups", nil)
	cli.must(403, "GET", "/api/v1/backups/"+name, nil)
	if out, isErr := tool(t, cli, "list_backups", nil); isErr || len(out["backups"].([]any)) != 1 {
		t.Fatalf("list_backups: %v", out)
	}
	if out, isErr := tool(t, cli, "make_backup", nil); isErr && !strings.Contains(out["message"].(string), "second") {
		t.Fatalf("make_backup: %v", out)
	}

	// A member sees none of it.
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	m := &browser{t: t, s: s}
	m.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "m@example.com", "name": "M", "password": "a long password"})
	m.must(403, "GET", "/api/v1/backups", nil)
	m.must(403, "POST", "/api/v1/backups", nil)
}

func TestNoBackupsOnTheDemo(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	s.Backups = &backup.Backups{Store: s.Store, DataDir: s.Store.Dir(), Keep: 7}
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "GET", "/api/v1/backups", nil)
	b.must(403, "POST", "/api/v1/backups", nil)
}
