// Package backup keeps copies of everything a server knows: a consistent snapshot of the database and the secrets
// files, in one archive with a manifest that says what is in it and the checksum of each file. The originals of books and
// documents are beside the archives, each once however many need it, as they never change. The server makes one a day and keeps the newest few; the owner can make one at any time, and restore one with the server stopped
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

// maxManifest is the largest manifest read: some hundred bytes for each original.
const maxManifest = 64 << 20

const makingPrefix = ".making-"

// Manifest is the first file of an archive.
type Manifest struct {
	Format        string `json:"format"`
	AppVersion    string `json:"appVersion"`
	SchemaVersion int    `json:"schemaVersion"`
	CreatedAt     string `json:"createdAt"` // RFC 3339, UTC
	Files         []File `json:"files"`
	// Originals are the files beside the archives that this one needs, each named by its SHA-256.
	Originals []File `json:"originals,omitempty"`
}

// File is one file of an archive after the manifest.
type File struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	// Away says that an original is in the owner's storage, and not beside the archive.
	Away bool `json:"away,omitempty"`
}

// Info describes an archive in the folder.
type Info struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
	// Missing are the titles of what came from a file that is nowhere to be found, so that this backup lacks it.
	Missing []string `json:"-"`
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
	work, err := os.MkdirTemp(dir, makingPrefix)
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
	missing, err := b.keepOriginals(ctx, db, &m)
	if err != nil {
		return Info{}, fmt.Errorf("keeping the originals: %w", err)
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
	if err := b.prune(filepath.Base(work)); err != nil {
		return Info{}, err
	}
	st, err := os.Stat(final)
	if err != nil {
		return Info{}, err
	}
	return Info{Name: name, Size: st.Size(), CreatedAt: now.UTC().Truncate(time.Second), Missing: missing}, nil
}

func (b *Backups) originals() string { return filepath.Join(b.dir(), store.OriginalsFolder) }

// keepOriginals puts the originals that this copy of the database needs beside the archives, and names them in the
// manifest; those in the owner's storage stay there, and the manifest says so. It returns the titles of those it does not find: a backup without one is better than none.
func (b *Backups) keepOriginals(ctx context.Context, db string, m *Manifest) (missing []string, err error) {
	all, err := store.OriginalsIn(ctx, db)
	if err != nil {
		return nil, err
	}
	// The storage that does not answer stops no backup: what is not in the folder was sent there.
	away, awayErr := b.Store.OriginalsAway(ctx)
	for _, o := range all {
		size, there := away[o.Hash]
		there = there && size == o.Size
		m.Originals = append(m.Originals, File{Name: o.Hash, Size: o.Size, SHA256: o.Hash, Away: there})
		if there {
			continue
		}
		path, err := store.OriginalPath(b.originals(), o.Hash)
		if err == nil {
			if st, statErr := os.Stat(path); statErr == nil && st.Size() == o.Size {
				continue // since another day
			}
			err = store.LinkOriginal(filepath.Join(b.DataDir, store.OriginalsFolder), b.originals(), o.Hash)
		}
		if awayErr != nil && errors.Is(err, store.ErrOriginalMissing) {
			m.Originals[len(m.Originals)-1].Away = true
		} else if errors.Is(err, store.ErrOriginalMissing) || errors.Is(err, store.ErrOriginalDamaged) {
			missing = append(missing, o.Name)
		} else if err != nil {
			return nil, err
		}
	}
	return missing, nil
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

// prune removes the oldest archives beyond Keep, then the originals that no archive left needs. own is the folder that the
// backup being made works in.
func (b *Backups) prune(own string) error {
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
	return b.pruneOriginals(all[:min(keep, len(all))], own)
}

func (b *Backups) pruneOriginals(left []Info, own string) error {
	files, err := os.ReadDir(b.originals())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	needed := map[string]bool{}
	for _, a := range left {
		m, err := manifestOf(filepath.Join(b.dir(), a.Name))
		if err != nil {
			return nil // what it needs is not known: nothing goes this time
		}
		for _, o := range m.Originals {
			needed[o.Name] = needed[o.Name] || !o.Away
		}
	}
	// Another backup being made (the command, while the server works) has put its originals here and has no archive yet.
	making, err := filepath.Glob(filepath.Join(b.dir(), makingPrefix+"*"))
	if err != nil {
		return err
	}
	for _, other := range making {
		if st, err := os.Stat(other); err == nil && filepath.Base(other) != own && time.Since(st.ModTime()) < Every {
			return nil
		}
	}
	for _, f := range files {
		if !needed[f.Name()] && f.Type().IsRegular() {
			if err := os.Remove(filepath.Join(b.originals(), f.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
