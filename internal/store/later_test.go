package store

import (
	"testing"
	"time"
)

// Before migration 45 an article put off after it was opened stayed read, and Later did not list it. The migration
// brings those back, and leaves read what was opened after it was put off.
func TestWhatWasPutOffAfterOpeningComesBack(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	src, err := s.Subscribe(ctx, "https://a.example/feed", "A", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	var items []NewItem
	for _, n := range []string{"opened, then put off", "put off, then read", "read", "put off"} {
		items = append(items, NewItem{GUID: n, URL: "https://a.example/" + n, Title: n, Published: now})
	}
	if _, err := s.AddItems(ctx, src.ID, items, now); err != nil {
		t.Fatal(err)
	}
	for title, at := range map[string][2]int{"opened, then put off": {10, 20}, "put off, then read": {20, 10}, "read": {10, 0}, "put off": {0, 10}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at, later_at)
			SELECT id, ?, ? FROM items WHERE title = ?`, at[0], at[1], title); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.CountLater(ctx); err != nil || n != 1 {
		t.Fatalf("before: %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, migrations[44]); err != nil {
		t.Fatal(err)
	}
	list, err := s.Items(ctx, Query{Later: true, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, it := range list {
		got[it.Title] = true
	}
	if len(got) != 2 || !got["opened, then put off"] || !got["put off"] {
		t.Fatalf("under Later: %v", got)
	}
	if n, err := s.CountLater(ctx); err != nil || n != 2 {
		t.Fatalf("counted: %d %v", n, err)
	}
}
