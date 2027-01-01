package backup

import (
	"archive/tar"
	"compress/gzip"
	"context"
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
// against the manifest. What it replaces is kept beside, named *.before-restore-<time>. The server must be stopped. The
// originals come from beside the archive; those it does not find, or finds damaged, are returned and stop nothing.
func Restore(ctx context.Context, archive, dataDir string, now time.Time) (Manifest, []Missing, error) {
	db := filepath.Join(dataDir, store.File)
	if _, err := os.Stat(db + "-wal"); err == nil {
		return Manifest{}, nil, ErrRunning
	}
	work, err := os.MkdirTemp(dataDir, ".restoring-")
	if err != nil {
		return Manifest{}, nil, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	m, err := extract(archive, work)
	if err != nil {
		return Manifest{}, nil, err
	}
	missing, err := bringOriginals(ctx, m, filepath.Join(work, store.File), filepath.Dir(archive), dataDir)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("bringing the originals back: %w", err)
	}
	suffix := ".before-restore-" + now.UTC().Format(nameTime)
	for _, old := range []string{db, filepath.Join(dataDir, secrets.Dir)} {
		if err := os.Rename(old, old+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return Manifest{}, nil, err
		}
	}
	if err := os.Rename(filepath.Join(work, store.File), db); err != nil {
		return Manifest{}, nil, err
	}
	if _, err := os.Stat(filepath.Join(work, secrets.Dir)); err == nil {
		if err := os.Rename(filepath.Join(work, secrets.Dir), filepath.Join(dataDir, secrets.Dir)); err != nil {
			return Manifest{}, nil, err
		}
	}
	return m, missing, nil
}

// Missing is an original that a backup needs and that was not found whole.
type Missing struct{ Title, Hash string }

// bringOriginals puts the originals that the backup needs in the data folder, where some may be already, but those in the
// owner's storage. It only adds.
func bringOriginals(ctx context.Context, m Manifest, db, beside, dataDir string) (missing []Missing, err error) {
	if len(m.Originals) == 0 {
		return nil, nil
	}
	all, err := store.OriginalsIn(ctx, db)
	if err != nil {
		return nil, err
	}
	away := map[string]bool{}
	for _, o := range m.Originals {
		away[o.Name] = o.Away
	}
	to := filepath.Join(dataDir, store.OriginalsFolder)
	for _, o := range all {
		if away[o.Hash] || store.CheckOriginal(to, o.Hash) == nil {
			continue
		}
		found := false
		for _, from := range []string{beside, filepath.Join(dataDir, Folder)} {
			err := store.LinkOriginal(filepath.Join(from, store.OriginalsFolder), to, o.Hash)
			if err == nil {
				found = true
				break
			}
			if !errors.Is(err, store.ErrOriginalMissing) && !errors.Is(err, store.ErrOriginalDamaged) {
				return nil, err
			}
		}
		if !found {
			missing = append(missing, Missing{o.Name, o.Hash})
		}
	}
	return missing, nil
}

// manifestOf reads what an archive says it holds.
func manifestOf(archive string) (Manifest, error) {
	f, err := os.Open(archive)
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = f.Close() }()
	m, _, err := readManifest(f)
	return m, err
}

// readManifest reads the manifest, the first file of an archive, and leaves the archive at the next.
func readManifest(f io.Reader) (Manifest, *tar.Reader, error) {
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Manifest{}, nil, fmt.Errorf("not a backup of OpenTodo Read: %w", err)
	}
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil || h.Name != manifestName || h.Size > maxManifest {
		return Manifest{}, nil, errors.New("not a backup of OpenTodo Read: no manifest first")
	}
	var m Manifest
	if err := json.NewDecoder(io.LimitReader(tr, maxManifest)).Decode(&m); err != nil || m.Format != Format {
		return Manifest{}, nil, errors.New("not a backup of OpenTodo Read: unreadable manifest")
	}
	return m, tr, nil
}

// extract checks the archive and writes its files under dir.
func extract(archive, dir string) (Manifest, error) {
	f, err := os.Open(archive)
	if err != nil {
		return Manifest{}, err
	}
	defer func() { _ = f.Close() }()
	m, tr, err := readManifest(f)
	if err != nil {
		return Manifest{}, err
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
