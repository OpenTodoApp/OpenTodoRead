// Package backup keeps copies of everything a server knows: a consistent snapshot of the database and the secrets
// files, in one archive with a manifest that says what is in it and the checksum of each file. The server makes one a
// day and keeps the newest few; the owner can make one at any time, and restore one with the server stopped
// (docs/backups.md).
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
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Folder is where the archives are, under the data folder.
const Folder = "backups"

// Format names this kind of archive in its manifest.
const Format = "opentodoread-backup"

// Every is how often the server makes a backup by itself.
const Every = 24 * time.Hour

const manifestName = "manifest.json"

// Manifest is the first file of an archive.
type Manifest struct {
	Format        string `json:"format"`
	AppVersion    string `json:"appVersion"`
	SchemaVersion int    `json:"schemaVersion"`
	CreatedAt     string `json:"createdAt"` // RFC 3339, UTC
	Files         []File `json:"files"`
}

// File is one file of an archive after the manifest.
type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Info describes an archive in the folder.
type Info struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

var nameRE = regexp.MustCompile(`^read-(\d{8}-\d{6})\.tar\.gz$`)

const nameTime = "20060102-150405"

// Backups makes, lists and prunes the archives of one data folder.
type Backups struct {
	Store   *store.Store
	DataDir string
	// Keep is how many archives stay; the oldest go after a new one is made. 0 turns the daily backup off (one made
	// by hand is still kept, with the newest others).
	Keep    int
	Version string
}

// ErrExists says that a backup of the same second exists.
var ErrExists = errors.New("a backup of this second exists")

// ErrNoBackup says that there is no archive by that name.
var ErrNoBackup = errors.New("no such backup")

func (b *Backups) dir() string { return filepath.Join(b.DataDir, Folder) }

// Make writes a new archive and removes the oldest beyond Keep. Two in the same second are one: the second is refused.
func (b *Backups) Make(ctx context.Context, now time.Time) (Info, error) {
	dir := b.dir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Info{}, err
	}
	work, err := os.MkdirTemp(dir, ".making-")
	if err != nil {
		return Info{}, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	db := filepath.Join(work, store.File)
	if err := b.Store.Snapshot(ctx, db); err != nil {
		return Info{}, fmt.Errorf("copying the database: %w", err)
	}
	files := []string{store.File}
	paths := map[string]string{store.File: db}
	secretFiles, err := filepath.Glob(filepath.Join(b.DataDir, secrets.Dir, "*.json"))
	if err != nil {
		return Info{}, err
	}
	for _, p := range secretFiles {
		name := secrets.Dir + "/" + filepath.Base(p)
		files = append(files, name)
		paths[name] = p
	}
	m := Manifest{Format: Format, AppVersion: b.Version, SchemaVersion: store.SchemaVersion(), CreatedAt: now.UTC().Format(time.RFC3339)}
	for _, name := range files {
		f, err := describe(name, paths[name])
		if err != nil {
			return Info{}, err
		}
		m.Files = append(m.Files, f)
	}
	name := "read-" + now.UTC().Format(nameTime) + ".tar.gz"
	final := filepath.Join(dir, name)
	if _, err := os.Stat(final); err == nil {
		return Info{}, fmt.Errorf("%w: %s", ErrExists, name)
	}
	partial := filepath.Join(work, name)
	if err := write(partial, m, paths); err != nil {
		return Info{}, err
	}
	if err := os.Rename(partial, final); err != nil {
		return Info{}, err
	}
	if err := b.prune(); err != nil {
		return Info{}, err
	}
	st, err := os.Stat(final)
	if err != nil {
		return Info{}, err
	}
	return Info{Name: name, Size: st.Size(), CreatedAt: now.UTC().Truncate(time.Second)}, nil
}

func describe(name, path string) (File, error) {
	f, err := os.Open(path)
	if err != nil {
		return File{}, err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return File{}, err
	}
	return File{Name: name, Size: n, SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

func write(path string, m Manifest, paths map[string]string) (err error) {
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()
	gz := gzip.NewWriter(out)
	tw := tar.NewWriter(gz)
	manifest, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: manifestName, Mode: 0o600, Size: int64(len(manifest)), ModTime: time.Now()}); err != nil {
		return err
	}
	if _, err := tw.Write(manifest); err != nil {
		return err
	}
	for _, f := range m.Files {
		if err := addFile(tw, f, paths[f.Name]); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return out.Sync()
}

func addFile(tw *tar.Writer, f File, path string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	if err := tw.WriteHeader(&tar.Header{Name: f.Name, Mode: 0o600, Size: f.Size, ModTime: time.Now()}); err != nil {
		return err
	}
	_, err = io.CopyN(tw, in, f.Size)
	return err
}

// List lists the archives, newest first.
func (b *Backups) List() ([]Info, error) {
	entries, err := os.ReadDir(b.dir())
	if errors.Is(err, fs.ErrNotExist) {
		return []Info{}, nil
	}
	if err != nil {
		return nil, err
	}
	all := []Info{}
	for _, e := range entries {
		m := nameRE.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		at, err := time.Parse(nameTime, m[1])
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		all = append(all, Info{Name: e.Name(), Size: info.Size(), CreatedAt: at})
	}
	slices.SortFunc(all, func(a, b Info) int { return strings.Compare(b.Name, a.Name) })
	return all, nil
}

// Path is the file of the archive called name, if there is one; any other name is refused.
func (b *Backups) Path(name string) (string, error) {
	if !nameRE.MatchString(name) {
		return "", ErrNoBackup
	}
	p := filepath.Join(b.dir(), name)
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		return "", ErrNoBackup
	}
	return p, nil
}

// Due says whether the server should make its daily backup: it is on and the newest is a day old, or there is none.
func (b *Backups) Due(now time.Time) (bool, error) {
	if b.Keep <= 0 {
		return false, nil
	}
	all, err := b.List()
	if err != nil {
		return false, err
	}
	return len(all) == 0 || now.Sub(all[0].CreatedAt) >= Every, nil
}

func (b *Backups) prune() error {
	keep := max(b.Keep, 1)
	all, err := b.List()
	if err != nil {
		return err
	}
	for _, old := range all[min(keep, len(all)):] {
		if err := os.Remove(filepath.Join(b.dir(), old.Name)); err != nil {
			return err
		}
	}
	return nil
}
