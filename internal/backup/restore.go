package backup

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// ErrRunning says that the server seems to be running on the data folder: restoring under it would lose data.
var ErrRunning = errors.New("the database is in use (its -wal file exists): stop the server first")

// maxFile is the largest file an archive may hold, so that a damaged or hostile archive cannot fill the disk.
const maxFile = 64 << 30

var secretName = regexp.MustCompile(`^` + secrets.Dir + `/[a-z0-9_-]+\.json$`)

// Restore replaces the database and the secrets of dataDir with those of the archive, after checking every file
// against the manifest. What it replaces is kept beside, named *.before-restore-<time>. The server must be stopped.
func Restore(archive, dataDir string, now time.Time) (Manifest, error) {
	db := filepath.Join(dataDir, store.File)
	if _, err := os.Stat(db + "-wal"); err == nil {
		return Manifest{}, ErrRunning
	}
	work, err := os.MkdirTemp(dataDir, ".restoring-")
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	m, err := extract(archive, work)
	if err != nil {
		return Manifest{}, err
	}
	suffix := ".before-restore-" + now.UTC().Format(nameTime)
	for _, old := range []string{db, filepath.Join(dataDir, secrets.Dir)} {
		if err := os.Rename(old, old+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Manifest{}, err
		}
	}
	if err := os.Rename(filepath.Join(work, store.File), db); err != nil {
		return Manifest{}, err
	}
	if _, err := os.Stat(filepath.Join(work, secrets.Dir)); err == nil {
		if err := os.Rename(filepath.Join(work, secrets.Dir), filepath.Join(dataDir, secrets.Dir)); err != nil {
			return Manifest{}, err
		}
	}
	return m, nil
}

// extract checks the archive and writes its files under dir.
func extract(archive, dir string) (Manifest, error) {
	f, err := os.Open(archive)
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifest{}, fmt.Errorf("not a backup of OpenTodo Read: %w", err)
	}
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil || h.Name != manifestName || h.Size > 1<<20 {
		return Manifest{}, errors.New("not a backup of OpenTodo Read: no manifest first")
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(tr, 1<<20)).Decode(&m); err != nil || m.Format != Format {
		return Manifest{}, errors.New("not a backup of OpenTodo Read: unreadable manifest")
	}
	if m.SchemaVersion > store.SchemaVersion() {
		return Manifest{}, fmt.Errorf("this backup is from a newer version of the app (database %d, this one knows %d): update the app first",
			m.SchemaVersion, store.SchemaVersion())
	}
	want := map[string]File{}
	for _, f := range m.Files {
		if f.Name != store.File && !secretName.MatchString(f.Name) || f.Size < 0 || f.Size > maxFile {
			return Manifest{}, fmt.Errorf("the manifest names a file a backup does not hold: %q", f.Name)
		}
		want[f.Name] = f
	}
	if _, ok := want[store.File]; !ok {
		return Manifest{}, errors.New("the backup has no database")
	}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Manifest{}, err
		}
		if !filepath.IsLocal(h.Name) || strings.Contains(h.Name, "..") {
			return Manifest{}, fmt.Errorf("the backup holds a file outside its folder: %q", h.Name)
		}
		f, ok := want[h.Name]
		if !ok || h.Typeflag != tar.TypeReg || h.Size != f.Size {
			return Manifest{}, fmt.Errorf("the backup holds a file its manifest does not name or describes otherwise: %q", h.Name)
		}
		delete(want, h.Name)
		// Only two kinds of file, each to a place made here: the database, or a secrets file by its base name.
		to := filepath.Join(dir, store.File)
		if h.Name != store.File {
			to = filepath.Join(dir, secrets.Dir, filepath.Base(h.Name))
		}
		if err := save(tr, to, f); err != nil {
			return Manifest{}, err
		}
	}
	if len(want) > 0 {
		return Manifest{}, errors.New("the backup lacks files its manifest names")
	}
	return m, nil
}

func save(r io.Reader, to string, f File) (err error) {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	h := sha256.New()
	if _, err := io.CopyN(io.MultiWriter(out, h), r, f.Size); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
		return fmt.Errorf("%s does not match its checksum: the backup is damaged", f.Name)
	}
	return out.Sync()
}
