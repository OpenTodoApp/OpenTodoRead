package server

import (
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestMoveNoRoom(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	const page = "High at six.\n"
	_, out := b.call("POST", "/api/v1/files?name=tides.md", page)
	id := out["item"].(map[string]any)["id"]
	// Back to the database, as 0.9.0 kept it.
	db, err := sql.Open("sqlite", filepath.Join(s.Store.Dir(), store.File)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(t.Context(), "INSERT INTO item_file_parts (item_id, n, data) VALUES (?, 0, ?)", id, []byte(page)); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(s.Store.Dir(), store.OriginalsFolder)
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
	opens := func(when string) {
		t.Helper()
		f, err := s.Store.ItemFile(t.Context(), int64(id.(float64)))
		if err != nil {
			t.Fatal(err)
		}
		r, err := f.Open(t.Context())
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		defer func() { _ = r.Close() }()
		if got, err := io.ReadAll(io.NewSectionReader(r, 0, f.Size)); err != nil || string(got) != page {
			t.Errorf("%s: %q %v", when, got, err)
		}
	}
	if err := s.moveOriginals(t.Context(), func() (uint64, bool) { return spareRoom, true }); !errors.Is(err, errOriginalsWait) {
		t.Fatalf("with no room: %v", err)
	}
	if _, err := os.Stat(folder); err == nil {
		t.Error("moved with no room")
	}
	opens("with no room")
	if err := s.moveOriginals(t.Context(), func() (uint64, bool) { return spareRoom + 1000, true }); err != nil {
		t.Fatal(err)
	}
	opens("moved")
	if left, _ := s.Store.OriginalsToMove(t.Context()); len(left) != 0 {
		t.Errorf("left: %v", left)
	}
}
