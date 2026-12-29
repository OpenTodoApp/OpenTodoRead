package backup

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestMakeListPruneAndRestore(t *testing.T) {
	ctx := t.Context()
	data := t.TempDir()
	st, err := store.Open(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(ctx, "kept", []byte("before")); err != nil {
		t.Fatal(err)
	}
	if err := secrets.Open(data, "ai").Set("key", "sk-secret"); err != nil {
		t.Fatal(err)
	}
	b := &Backups{Store: st, DataDir: data, Keep: 2, Version: "test"}
	now := time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)
	if due, _ := b.Due(now); !due {
		t.Fatal("no backup yet, and none due")
	}
	first, err := b.Make(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if due, _ := b.Due(now.Add(time.Hour)); due {
		t.Fatal("due an hour after the last one")
	}
	if due, _ := b.Due(now.Add(Every)); !due {
		t.Fatal("not due a day after")
	}
	if _, err := b.Make(ctx, now); err == nil {
		t.Fatal("two backups of the same second")
	}
	for i := 1; i <= 3; i++ {
		if _, err := b.Make(ctx, now.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	list, err := b.List()
	if err != nil || len(list) != 2 || list[0].Name != "read-20270101-060000.tar.gz" {
		t.Fatalf("after pruning to 2: %v %v", list, err)
	}
	st.Close()
	info, _ := os.Stat(filepath.Join(data, Folder, list[0].Name))
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("archive mode %v", info.Mode())
	}
	if _, err := b.Path(first.Name); !errors.Is(err, ErrNoBackup) {
		t.Fatalf("a pruned backup: %v", err)
	}
	for _, bad := range []string{"../read.db", "read-20270101-060000.tar.gz/../../x", ".making-1"} {
		if _, err := b.Path(bad); !errors.Is(err, ErrNoBackup) {
			t.Fatalf("%q: %v", bad, err)
		}
	}

	// A change after the backup, then the restore brings back what the backup holds, and keeps what it replaced.
	st, err = store.Open(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(ctx, "kept", []byte("after")); err != nil {
		t.Fatal(err)
	}
	archive, _ := b.Path(list[0].Name)
	if _, _, err := Restore(t.Context(), archive, data, now.Add(48*time.Hour)); !errors.Is(err, ErrRunning) {
		t.Fatalf("restore under a running server: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	m, _, err := Restore(ctx, archive, data, now.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if m.AppVersion != "test" || m.SchemaVersion != store.SchemaVersion() || len(m.Files) != 2 {
		t.Fatalf("manifest %+v", m)
	}
	st, err = store.Open(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if v, _ := st.Setting(ctx, "kept"); string(v) != "before" {
		t.Fatalf("restored setting %q", v)
	}
	if k, _ := secrets.Open(data, "ai").Get("key"); k != "sk-secret" {
		t.Fatalf("restored secret %q", k)
	}
	if _, err := os.Stat(filepath.Join(data, "read.db.before-restore-20270103-030000")); err != nil {
		t.Fatalf("the replaced database is not kept: %v", err)
	}
}

func TestADamagedOrForeignArchiveIsRefused(t *testing.T) {
	ctx := t.Context()
	data := t.TempDir()
	st, err := store.Open(ctx, data)
	if err != nil {
		t.Fatal(err)
	}
	b := &Backups{Store: st, DataDir: data, Keep: 1, Version: "test"}
	made, err := b.Make(ctx, time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	good, _ := b.Path(made.Name)

	// The same archive with one byte of the database changed.
	damaged := rewrite(t, good, func(name string, body []byte) []byte {
		if name == store.File {
			body[len(body)/2] ^= 0xff
		}
		return body
	})
	if _, _, err := Restore(t.Context(), damaged, data, time.Now()); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("damaged: %v", err)
	}
	// A file the manifest does not name, such as a path out of the folder.
	foreign := filepath.Join(t.TempDir(), "x.tar.gz")
	writeTar(t, foreign, map[string]string{"manifest.json": `{"format":"opentodoread-backup","schemaVersion":1,"files":[{"name":"../evil","size":1}]}`, "../evil": "x"})
	if _, _, err := Restore(t.Context(), foreign, data, time.Now()); err == nil {
		t.Fatal("a manifest naming ../evil was accepted")
	}
	writeTar(t, foreign, map[string]string{"manifest.json": `{"format":"something else"}`})
	if _, _, err := Restore(t.Context(), foreign, data, time.Now()); err == nil {
		t.Fatal("a foreign archive was accepted")
	}
	if _, err := os.Stat(filepath.Join(data, store.File)); err != nil {
		t.Fatalf("a refused restore touched the database: %v", err)
	}
}

func rewrite(t *testing.T, archive string, change func(string, []byte) []byte) string {
	t.Helper()
	f, err := os.Open(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := filepath.Join(t.TempDir(), "changed.tar.gz")
	w, _ := os.Create(out)
	defer w.Close()
	gw := gzip.NewWriter(w)
	tw := tar.NewWriter(gw)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		body, _ := io.ReadAll(tr)
		body = change(h.Name, body)
		_ = tw.WriteHeader(&tar.Header{Name: h.Name, Mode: 0o600, Size: int64(len(body))})
		_, _ = tw.Write(body)
	}
	_ = tw.Close()
	_ = gw.Close()
	return out
}

func writeTar(t *testing.T, to string, files map[string]string) {
	t.Helper()
	w, err := os.Create(to)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	gw := gzip.NewWriter(w)
	tw := tar.NewWriter(gw)
	names := []string{"manifest.json"}
	for n := range files {
		if n != "manifest.json" {
			names = append(names, n)
		}
	}
	for _, n := range names {
		_ = tw.WriteHeader(&tar.Header{Name: n, Mode: 0o600, Size: int64(len(files[n]))})
		_, _ = tw.Write([]byte(files[n]))
	}
	_ = tw.Close()
	_ = gw.Close()
}
