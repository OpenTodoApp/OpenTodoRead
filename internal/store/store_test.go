package store

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenMigratesAndReopens(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Setting(t.Context(), "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing setting: %v", err)
	}
	if err := s.SetSetting(t.Context(), "x", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(t.Context(), "x", []byte("2")); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if v, err := s.Setting(t.Context(), "x"); err != nil || string(v) != "2" {
		t.Fatalf("got %q, %v", v, err)
	}
	info, err := os.Stat(filepath.Join(dir, databaseFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
}

func TestOpenRefusesANewerDatabase(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if _, err := Open(t.Context(), dir); err == nil {
		t.Fatal("a newer database was opened")
	}
}

func TestMentions(t *testing.T) {
	text := "Ursula von der Leyen met Google in Zürich; going nowhere."
	for name, want := range map[string]bool{"Ursula von der Leyen": true, "google": true, "Zurich": true, "Go": false, "": false, "Leyen met": true, "Ursula von": true, "rsula": false} {
		if got := Mentions(text, name); got != want {
			t.Errorf("Mentions(%q) = %v", name, got)
		}
	}
}
