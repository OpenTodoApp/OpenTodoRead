package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// book is a made-up file of some parts, and its hash.
func book(seed byte) ([]byte, string) {
	data := bytes.Repeat([]byte{seed, 1, 2, 3, 4, 5, 6}, filePart/3)
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:])
}

func withArticle(t *testing.T, s *Store, title string) int64 {
	t.Helper()
	src, err := s.SavedSource(t.Context(), "Saved", time.Unix(1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddItems(t.Context(), src.ID, []NewItem{{GUID: title, Title: title, Content: "<p>x</p>"}}, time.Unix(1, 0)); err != nil {
		t.Fatal(err)
	}
	id, err := s.SavedItem(t.Context(), title)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// inParts puts an original in the database, as 0.9.0 did.
func inParts(t *testing.T, s *Store, item int64, hash string, data []byte) {
	t.Helper()
	exec := func(q string, args ...any) {
		if _, err := s.db.ExecContext(t.Context(), q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO item_files (item_id, name, type, hash, size) VALUES (?, 'a.epub', 'application/epub+zip', ?, ?)", item, hash, len(data))
	for n := 0; n*filePart < len(data); n++ {
		exec("INSERT INTO item_file_parts (item_id, n, data) VALUES (?, ?, ?)", item, n, data[n*filePart:min((n+1)*filePart, len(data))])
	}
}

func opens(t *testing.T, s *Store, item int64, want []byte) {
	t.Helper()
	f, err := s.ItemFile(t.Context(), item)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if got, err := io.ReadAll(io.NewSectionReader(r, 0, f.Size)); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%d bytes of %d: %v", len(got), len(want), err)
	}
}

func partsLeft(t *testing.T, s *Store) (n int) {
	t.Helper()
	if err := s.db.QueryRowContext(t.Context(), "SELECT count(*) FROM item_file_parts").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func opened(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestOriginals(t *testing.T) {
	s, ctx := opened(t), t.Context()
	id := withArticle(t, s, "a")
	data, hash := book(1)
	if err := s.SetFile(ctx, id, "../../a.epub", "application/epub+zip", hash, data); err != nil {
		t.Fatal(err)
	}
	opens(t, s, id, data)
	if n := partsLeft(t, s); n != 0 {
		t.Errorf("%d parts in the database", n)
	}
	in, _ := os.ReadDir(s.originals())
	if len(in) != 1 || in[0].Name() != hash {
		t.Fatalf("in the folder: %v", in)
	}
	st, _ := in[0].Info()
	dir, _ := os.Stat(s.originals())
	if st.Mode().Perm() != 0o600 || dir.Mode().Perm() != 0o700 {
		t.Errorf("modes %v in %v", st.Mode(), dir.Mode())
	}
	for _, bad := range []string{"", "..", "../read.db", hash + "/x", hash[:63] + "G"} {
		if _, err := OriginalPath(s.originals(), bad); err == nil {
			t.Errorf("%q is a path", bad)
		}
	}
	// What is written is what the hash says, or nothing is.
	_, other := book(2)
	if err := KeepOriginal(s.originals(), other, bytes.NewReader(data)); !errors.Is(err, ErrOriginalDamaged) {
		t.Errorf("another file under this hash: %v", err)
	}
	if in, _ := os.ReadDir(s.originals()); len(in) != 1 {
		t.Errorf("left behind: %v", in)
	}
}

func TestMoveOriginals(t *testing.T) {
	s, ctx := opened(t), t.Context()
	id := withArticle(t, s, "a")
	data, hash := book(1)
	inParts(t, s, id, hash, data)
	opens(t, s, id, data)

	// Someone reads while it moves.
	f, _ := s.ItemFile(ctx, id)
	r, err := f.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	got := make([]byte, len(data))
	if _, err := r.ReadAt(got[:100], 0); err != nil {
		t.Fatal(err)
	}
	left, err := s.OriginalsToMove(ctx)
	if err != nil || len(left) != 1 {
		t.Fatalf("to move: %v %v", left, err)
	}
	if err := s.MoveOriginal(ctx, left[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadAt(got[100:], 100); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("read during the move: %v", err)
	}
	opens(t, s, id, data)
	if n := partsLeft(t, s); n != 0 {
		t.Errorf("%d parts left", n)
	}
	if left, _ := s.OriginalsToMove(ctx); len(left) != 0 {
		t.Errorf("still to move: %v", left)
	}
}

func TestMoveStopped(t *testing.T) {
	data, hash := book(1)
	for name, stop := range map[string]func(t *testing.T, s *Store, f *Original){
		"while writing": func(t *testing.T, s *Store, _ *Original) {
			if err := os.MkdirAll(s.originals(), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(s.originals(), ".new-1"), data[:1000], 0o600); err != nil {
				t.Fatal(err)
			}
		},
		"written, not deleted": func(t *testing.T, s *Store, _ *Original) {
			if err := KeepOriginal(s.originals(), hash, bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
		},
		"cancelled": func(t *testing.T, s *Store, f *Original) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if err := s.MoveOriginal(ctx, f); err == nil {
				t.Fatal("moved")
			}
		},
		"a damaged file has its name": func(t *testing.T, s *Store, _ *Original) {
			_ = os.MkdirAll(s.originals(), 0o700)
			if err := os.WriteFile(filepath.Join(s.originals(), hash), data[:1000], 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := opened(t)
			id := withArticle(t, s, "a")
			inParts(t, s, id, hash, data)
			left, _ := s.OriginalsToMove(t.Context())
			stop(t, s, left[0])
			opens(t, s, id, data)
			if left, _ = s.OriginalsToMove(t.Context()); len(left) != 1 {
				t.Fatalf("to move after the stop: %v", left)
			}
			if err := s.MoveOriginal(t.Context(), left[0]); err != nil {
				t.Fatal(err)
			}
			opens(t, s, id, data)
			if n := partsLeft(t, s); n != 0 {
				t.Errorf("%d parts left", n)
			}
		})
	}
}

func TestMoveDamaged(t *testing.T) {
	s := opened(t)
	id := withArticle(t, s, "a")
	data, _ := book(1)
	_, other := book(2)
	inParts(t, s, id, other, data)
	left, _ := s.OriginalsToMove(t.Context())
	if err := s.MoveOriginal(t.Context(), left[0]); !errors.Is(err, ErrOriginalDamaged) {
		t.Fatalf("moved: %v", err)
	}
	opens(t, s, id, data)
	if in, _ := os.ReadDir(s.originals()); len(in) != 0 {
		t.Errorf("in the folder: %v", in)
	}
}

func TestSweepOriginals(t *testing.T) {
	s, ctx := opened(t), t.Context()
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	sweep := func(at time.Time) int {
		t.Helper()
		if err := s.SweepOriginals(ctx, at); err != nil {
			t.Fatal(err)
		}
		in, _ := os.ReadDir(s.originals())
		return len(in)
	}
	if n := sweep(now); n != 0 {
		t.Fatalf("%d files, and no folder", n)
	}
	kept, gone := withArticle(t, s, "a"), withArticle(t, s, "b")
	data, hash := book(1)
	other, otherHash := book(2)
	for _, f := range []struct {
		item int64
		hash string
		data []byte
	}{{kept, hash, data}, {gone, otherHash, other}} {
		if err := s.SetFile(ctx, f.item, "a.epub", "application/epub+zip", f.hash, f.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.originals(), "mine.txt"), nil, 0o600); err != nil { // not ours to remove
		t.Fatal(err)
	}
	if n := sweep(now.Add(48 * time.Hour)); n != 3 {
		t.Fatalf("%d files with both articles there", n)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM items WHERE id = ?", gone); err != nil {
		t.Fatal(err)
	}
	now = now.Add(72 * time.Hour)
	if n := sweep(now); n != 3 {
		t.Fatalf("%d files just after the article went", n)
	}
	if n := sweep(now.Add(23 * time.Hour)); n != 3 {
		t.Fatalf("%d files within a day", n)
	}
	before := filepath.Join(s.dir, File+".before-restore-1")
	if err := os.WriteFile(before, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if n := sweep(now.Add(25 * time.Hour)); n != 3 {
		t.Fatalf("%d files beside a database that was replaced", n)
	}
	_ = os.Remove(before)
	if n := sweep(now.Add(25 * time.Hour)); n != 2 {
		t.Fatalf("%d files after a day", n)
	}
	opens(t, s, kept, data)
}
