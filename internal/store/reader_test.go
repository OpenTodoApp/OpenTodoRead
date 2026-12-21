package store

import (
	"context"
	"testing"
	"time"
)

// Reads do not wait for a write in progress, and the reader pool refuses to write.
func TestReadsDoNotQueueBehindAWrite(t *testing.T) {
	s, err := Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := s.SetSetting(t.Context(), "x", []byte("before")); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(t.Context(), nil) // holds the only writer connection and the write lock
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(t.Context(), "UPDATE settings SET value = X'00' WHERE name = 'x'"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	v, err := s.Setting(ctx, "x")
	if err != nil || string(v) != "before" {
		t.Fatalf("read during a write: %q %v", v, err)
	}
	if _, err := s.rd.ExecContext(t.Context(), "DELETE FROM settings"); err == nil {
		t.Fatal("the reader pool wrote")
	}
}
