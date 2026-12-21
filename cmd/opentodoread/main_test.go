package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestSettingsDefaults(t *testing.T) {
	s, err := readSettings(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if s.dataDir != "/data" || s.addr != ":8080" || s.demo || s.publicURL.String() != "http://localhost:8080" || s.backups != 7 {
		t.Fatalf("defaults: %+v", s)
	}
}

func TestSettingsNamesEveryWrongOne(t *testing.T) {
	_, err := readSettings(env(map[string]string{"OTR_ADDR": "8080", "OTR_PUBLIC_URL": "read.example.com/x", "OTR_DEMO": "maybe", "OTR_BACKUPS": "-1"}))
	if err == nil {
		t.Fatal("no error")
	}
	for _, name := range []string{"OTR_ADDR", "OTR_DEMO", "OTR_BACKUPS"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is not named in %q", name, err)
		}
	}
}

func TestSettingsPublicAddress(t *testing.T) {
	s, err := readSettings(env(map[string]string{"OTR_PUBLIC_URL": "https://demo-read.open-todo.app/", "OTR_DEMO": "true"}))
	if err != nil {
		t.Fatal(err)
	}
	if s.publicURL.String() != "https://demo-read.open-todo.app" || !s.demo {
		t.Fatalf("got %+v", s)
	}
	for _, bad := range []string{"ftp://x", "https://", "https://a/b", "https://u@a", "https://a?x=1"} {
		if _, err := parseAddress(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestUsage(t *testing.T) {
	if err := run(t.Context(), []string{"nope"}, env(nil)); err == nil || !strings.Contains(err.Error(), "usage") {
		t.Fatalf("got %v", err)
	}
}

func TestBackupAndRestoreCommands(t *testing.T) {
	data := t.TempDir()
	e := env(map[string]string{"OTR_DATA_DIR": data})
	if err := run(t.Context(), []string{"backup"}, e); err != nil {
		t.Fatal(err)
	}
	archives, _ := filepath.Glob(filepath.Join(data, "backups", "read-*.tar.gz"))
	if len(archives) != 1 {
		t.Fatalf("archives %v", archives)
	}
	if err := run(t.Context(), []string{"restore", archives[0]}, e); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"restore", filepath.Join(data, "nothing.tar.gz")}, e); err == nil {
		t.Fatal("restored nothing")
	}
}
