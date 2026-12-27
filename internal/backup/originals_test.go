package backup

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

var firstNight = time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)

func open(t *testing.T, data string) *store.Store {
	t.Helper()
	st, err := store.Open(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// withBook adds an article made from a file whose bytes are its title, and returns its hash.
func withBook(t *testing.T, st *store.Store, title string) (int64, string) {
	t.Helper()
	ctx := t.Context()
	src, err := st.SavedSource(ctx, "Saved", firstNight)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddItems(ctx, src.ID, []store.NewItem{{GUID: title, Title: title, Content: "<p>x</p>"}}, firstNight); err != nil {
		t.Fatal(err)
	}
	id, err := st.SavedItem(ctx, title)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(title))
	hash := hex.EncodeToString(sum[:])
	if err := st.SetFile(ctx, id, "a.pdf", "application/pdf", hash, []byte(title)); err != nil {
		t.Fatal(err)
	}
	return id, hash
}

func reads(t *testing.T, st *store.Store, hash string) (string, error) {
	t.Helper()
	f, err := st.FileOf(t.Context(), hash)
	if err != nil {
		t.Fatal(err)
	}
	r, err := f.Open(t.Context())
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Close() }()
	body, err := io.ReadAll(io.NewSectionReader(r, 0, f.Size))
	return string(body), err
}

// raw runs one statement on the database of a data folder, as another program would.
func raw(t *testing.T, data, query string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(data, store.File)+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func makeAt(t *testing.T, b *Backups, day int) (Info, string) {
	t.Helper()
	made, err := b.Make(t.Context(), firstNight.AddDate(0, 0, day))
	if err != nil {
		t.Fatal(err)
	}
	path, err := b.Path(made.Name)
	if err != nil {
		t.Fatal(err)
	}
	return made, path
}

func names(t *testing.T, dir string) (all []string) {
	t.Helper()
	in, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range in {
		all = append(all, f.Name())
	}
	return all
}

func TestBackupOriginals(t *testing.T) {
	data := t.TempDir()
	st := open(t, data)
	_, hash := withBook(t, st, "The Harbour")
	b := &Backups{Store: st, DataDir: data, Keep: 7, Version: "test"}
	for day := range 3 {
		made, path := makeAt(t, b, day)
		m, err := manifestOf(path)
		if err != nil || len(made.Missing) != 0 || len(m.Files) != 1 || len(m.Originals) != 1 || m.Originals[0].Name != hash || m.Originals[0].Size != 11 {
			t.Fatalf("day %d: %+v %+v %v", day, made, m, err)
		}
	}
	if in := names(t, b.originals()); len(in) != 1 || in[0] != hash {
		t.Fatalf("beside the archives: %v", in)
	}
	here, _ := os.Stat(filepath.Join(data, store.OriginalsFolder, hash))
	there, _ := os.Stat(filepath.Join(b.originals(), hash))
	if !os.SameFile(here, there) {
		t.Error("a copy, on a disk that makes links")
	}

	// One that is nowhere stops no backup.
	_, lost := withBook(t, st, "Lost")
	if err := os.Remove(filepath.Join(data, store.OriginalsFolder, lost)); err != nil {
		t.Fatal(err)
	}
	made, path := makeAt(t, b, 4)
	if m, _ := manifestOf(path); len(made.Missing) != 1 || made.Missing[0] != "Lost" || len(m.Originals) != 2 {
		t.Errorf("without one: %+v %+v", made, m)
	}
}

func TestPruneOriginals(t *testing.T) {
	data := t.TempDir()
	st := open(t, data)
	id, hash := withBook(t, st, "The Harbour")
	b := &Backups{Store: st, DataDir: data, Keep: 2, Version: "test"}
	_, _ = makeAt(t, b, 0)
	raw(t, data, "DELETE FROM items WHERE id = ?", id)
	_, second := makeAt(t, b, 1)
	if in := names(t, b.originals()); len(in) != 1 {
		t.Fatalf("while a backup needs it: %v", in)
	}

	// A manifest that cannot be read may need it: nothing goes.
	good, err := os.ReadFile(second)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(second, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	makeAt(t, b, 2)
	if in := names(t, b.originals()); len(in) != 1 {
		t.Fatalf("beside an unreadable archive: %v", in)
	}
	if err := os.WriteFile(second, good, 0o600); err != nil {
		t.Fatal(err)
	}

	// Nor while another backup is being made.
	other := filepath.Join(b.dir(), makingPrefix+"other")
	if err := os.Mkdir(other, 0o700); err != nil {
		t.Fatal(err)
	}
	makeAt(t, b, 3)
	if in := names(t, b.originals()); len(in) != 1 {
		t.Fatalf("beside a backup being made: %v", in)
	}
	_ = os.Remove(other)
	makeAt(t, b, 4)
	if in := names(t, b.originals()); len(in) != 0 {
		t.Fatalf("no backup needs %s: %v", hash, in)
	}
}

func TestRestoreOriginals(t *testing.T) {
	data := t.TempDir()
	st := open(t, data)
	_, whole := withBook(t, st, "Whole")
	_, damaged := withBook(t, st, "Damaged")
	_, lost := withBook(t, st, "Lost")
	b := &Backups{Store: st, DataDir: data, Keep: 7, Version: "test"}
	_, archive := makeAt(t, b, 0)

	// Elsewhere, with the folder of originals beside the archive.
	restore := func(archive, to string) []Missing {
		t.Helper()
		_, missing, err := Restore(t.Context(), archive, to, firstNight)
		if err != nil {
			t.Fatal(err)
		}
		return missing
	}
	all := t.TempDir()
	if missing := restore(archive, all); len(missing) != 0 {
		t.Fatalf("missing %v", missing)
	}
	there := open(t, all)
	for hash, want := range map[string]string{whole: "Whole", damaged: "Damaged", lost: "Lost"} {
		if got, err := reads(t, there, hash); got != want || err != nil {
			t.Errorf("%s: %q %v", want, got, err)
		}
	}

	// A copy of the backup where one is damaged and one is not there. The links are broken first: this is another disk.
	away := t.TempDir()
	body, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(away, filepath.Base(archive))
	beside := filepath.Join(away, store.OriginalsFolder)
	_ = os.Mkdir(beside, 0o700)
	for path, body := range map[string][]byte{moved: body, filepath.Join(beside, whole): []byte("Whole"), filepath.Join(beside, damaged): []byte("Dimaged")} {
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	some := t.TempDir()
	missing := restore(moved, some)
	if len(missing) != 2 || missing[0] != (Missing{"Damaged", damaged}) || missing[1] != (Missing{"Lost", lost}) {
		t.Fatalf("missing %v", missing)
	}
	there = open(t, some)
	if got, err := reads(t, there, whole); got != "Whole" || err != nil {
		t.Errorf("the whole one: %q %v", got, err)
	}
	if _, err := reads(t, there, lost); !errors.Is(err, store.ErrOriginalMissing) {
		t.Errorf("the lost one: %v", err)
	}
	// Put where the command says, it opens.
	if err := os.WriteFile(filepath.Join(some, store.OriginalsFolder, lost), []byte("Lost"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := reads(t, there, lost); got != "Lost" || err != nil {
		t.Errorf("put back: %q %v", got, err)
	}
}

func TestRestoreOlder(t *testing.T) {
	data := t.TempDir()
	st := open(t, data)
	id, hash := withBook(t, st, "The Harbour")
	raw(t, data, "INSERT INTO item_file_parts (item_id, n, data) VALUES (?, 0, ?)", id, []byte("The Harbour"))
	if err := os.RemoveAll(filepath.Join(data, store.OriginalsFolder)); err != nil {
		t.Fatal(err)
	}
	b := &Backups{Store: st, DataDir: data, Keep: 7, Version: "0.9.0"}
	_, archive := makeAt(t, b, 0)
	if m, err := manifestOf(archive); err != nil || len(m.Originals) != 0 {
		t.Fatalf("what is in the database is listed beside: %+v %v", m, err)
	}
	to := t.TempDir()
	if _, missing, err := Restore(t.Context(), archive, to, firstNight); err != nil || len(missing) != 0 {
		t.Fatalf("%v %v", missing, err)
	}
	there := open(t, to)
	if got, err := reads(t, there, hash); got != "The Harbour" || err != nil {
		t.Fatalf("before the move: %q %v", got, err)
	}
	left, err := there.OriginalsToMove(t.Context())
	if err != nil || len(left) != 1 {
		t.Fatalf("to move: %v %v", left, err)
	}
	if err := there.MoveOriginal(t.Context(), left[0]); err != nil {
		t.Fatal(err)
	}
	if got, err := reads(t, there, hash); got != "The Harbour" || err != nil {
		t.Fatalf("after the move: %q %v", got, err)
	}
}

func TestLinkOriginalOverADamagedOne(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	sum := sha256.Sum256([]byte("x"))
	hash := hex.EncodeToString(sum[:])
	if err := store.KeepOriginal(from, hash, bytes.NewReader([]byte("x"))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(to, hash), []byte("y"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.LinkOriginal(from, to, hash); err != nil { // a damaged one there gives way
		t.Fatal(err)
	}
	if err := store.CheckOriginal(to, hash); err != nil {
		t.Fatal(err)
	}
}
