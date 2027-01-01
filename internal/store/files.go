package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// OriginalsFolder is where the originals are, under the data folder: each a file named by its SHA-256.
const OriginalsFolder = "originals"

// ErrOriginalMissing says that an article came from a file which is not in the data folder any more.
var ErrOriginalMissing = errors.New("the original is missing")

// ErrOriginalDamaged says that a file is not the one its hash names.
var ErrOriginalDamaged = errors.New("the original does not match its hash")

// Original is the file an article came from: a book, a PDF.
type Original struct {
	Item       int64
	Name, Type string
	Hash       string // SHA-256, in hexadecimal
	Size       int64
	store      *Store
}

var originalName = regexp.MustCompile(`^[0-9a-f]{64}$`)

// OriginalPath is the file of an original in dir. Only a hash names one, so that nothing a file or a request says is a path.
func OriginalPath(dir, hash string) (string, error) {
	if !originalName.MatchString(hash) {
		return "", fmt.Errorf("%w: %q is no hash", ErrOriginalMissing, hash)
	}
	return filepath.Join(dir, hash), nil
}

func (s *Store) originals() string { return filepath.Join(s.dir, OriginalsFolder) }

// KeepOriginal writes an original in dir. It has its name only once it is whole, on the disk, and read back as the same.
func KeepOriginal(dir, hash string, from io.Reader) error {
	to, err := OriginalPath(dir, hash)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".new-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }() // not there any more when all went well
	_, err = io.Copy(f, from)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := checkFile(f.Name(), hash); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), to); err != nil {
		return err
	}
	syncFolder(dir)
	return nil
}

// LinkOriginal puts an original of one folder in another too: a hard link, which takes no space, or a copy where the disk
// makes none. An original is never written to again, so one file can be in both.
func LinkOriginal(from, to, hash string) error {
	was, err := OriginalPath(from, hash)
	if err != nil {
		return err
	}
	if err := checkFile(was, hash); err != nil {
		return err
	}
	if err := os.MkdirAll(to, 0o700); err != nil {
		return err
	}
	is := filepath.Join(to, hash)
	if err := checkFile(is, hash); err == nil {
		return nil
	} else if errors.Is(err, ErrOriginalDamaged) {
		if err := os.Remove(is); err != nil {
			return err
		}
	}
	if os.Link(was, is) == nil {
		syncFolder(to)
		return nil
	}
	f, err := os.Open(was) // #nosec G304 -- a hash in a folder of the data folder
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return KeepOriginal(to, hash, f)
}

// CheckOriginal says whether dir has an original, whole: ErrOriginalMissing or ErrOriginalDamaged otherwise.
func CheckOriginal(dir, hash string) error {
	path, err := OriginalPath(dir, hash)
	if err != nil {
		return err
	}
	return checkFile(path, hash)
}

func checkFile(path, hash string) error {
	f, err := os.Open(path) // #nosec G304 -- a hash, or a temporary file made here, in a folder of the data folder
	if errors.Is(err, fs.ErrNotExist) {
		return ErrOriginalMissing
	} else if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != hash {
		return ErrOriginalDamaged
	}
	return nil
}

// syncFolder makes a new name last through a power cut, where the system can.
func syncFolder(dir string) {
	if d, err := os.Open(dir); err == nil { // #nosec G304 -- a folder of the data folder
		_ = d.Sync()
		_ = d.Close()
	}
}

// SetFile keeps the original of an article, once: the file first, then the row that says so.
func (s *Store) SetFile(ctx context.Context, item int64, name, kind, hash string, data []byte) error {
	s.files.Lock()
	defer s.files.Unlock()
	if CheckOriginal(s.originals(), hash) != nil {
		if err := KeepOriginal(s.originals(), hash, bytes.NewReader(data)); err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO item_files (item_id, name, type, hash, size) VALUES (?, ?, ?, ?, ?)", item, name, kind, hash, len(data))
	return err
}

// MendFile puts an original back when an article has it and its file is missing or damaged; otherwise it does nothing.
func (s *Store) MendFile(ctx context.Context, hash string, data []byte) error {
	f, err := s.FileOf(ctx, hash)
	if errors.Is(err, ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	s.files.Lock()
	defer s.files.Unlock()
	if in, err := s.inDatabase(ctx, f.Item); err != nil || in || CheckOriginal(s.originals(), hash) == nil {
		return err
	}
	return KeepOriginal(s.originals(), hash, bytes.NewReader(data))
}

// ItemFile is the original of an article; ErrNotFound when it did not come from a file.
func (s *Store) ItemFile(ctx context.Context, item int64) (*Original, error) {
	return s.original(ctx, "item_id = ?", item)
}

// FileOf is the original with this hash.
func (s *Store) FileOf(ctx context.Context, hash string) (*Original, error) {
	return s.original(ctx, "hash = ?", hash)
}

func (s *Store) original(ctx context.Context, where string, is any) (*Original, error) {
	f := Original{store: s}
	err := s.rd.QueryRowContext(ctx, "SELECT item_id, name, type, hash, size FROM item_files WHERE "+where, is).
		Scan(&f.Item, &f.Name, &f.Type, &f.Hash, &f.Size)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &f, err
}

func (s *Store) inDatabase(ctx context.Context, item int64) (in bool, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM item_file_parts WHERE item_id = ?)", item).Scan(&in)
	return in, err
}

// Open opens the file, for one request: from the folder, from the database while it was not moved yet (MoveOriginal), or from
// the owner's storage, by way of the folder.
func (f *Original) Open(ctx context.Context) (*FileReader, error) {
	r := &FileReader{ctx: ctx, file: f, at: -1}
	err := r.fromFolder()
	if !errors.Is(err, ErrOriginalMissing) {
		return r, err
	}
	in, dbErr := f.store.inDatabase(ctx, f.Item)
	if dbErr != nil {
		return nil, dbErr
	}
	if !in { // moved between the two looks, in the owner's storage, or missing
		err := r.fromFolder()
		if errors.Is(err, ErrOriginalMissing) && f.store.away != nil {
			if err = f.store.bring(ctx, f.Hash); err == nil {
				err = r.fromFolder()
			}
		}
		if err != nil {
			return nil, err
		}
	}
	return r, nil
}

// filePart is how much of a file is in a row of the database, where versions until 0.9 kept the originals.
const filePart = 256 << 10

// FileReader is the io.ReaderAt of an Original. It is for one goroutine at a time: it keeps the last part read.
type FileReader struct {
	ctx  context.Context
	file *Original
	disk *os.File // nil while the file is in the database
	at   int64
	part []byte
}

// fromFolder makes the reader read the file of the folder.
func (r *FileReader) fromFolder() error {
	path, err := OriginalPath(r.file.store.originals(), r.file.Hash)
	if err != nil {
		return err
	}
	f, err := os.Open(path) // #nosec G304 G703 -- a hash in the folder of originals
	if errors.Is(err, fs.ErrNotExist) {
		return ErrOriginalMissing
	} else if err != nil {
		return err
	}
	if st, err := f.Stat(); err != nil || st.Size() != r.file.Size {
		return errors.Join(ErrOriginalMissing, err, f.Close())
	}
	r.disk = f
	if r.file.store.away != nil {
		now := time.Now()
		_ = os.Chtimes(path, now, now) // what was opened last stays in the folder longest (makeRoom)
	}
	return nil
}

// Close closes the file.
func (r *FileReader) Close() error {
	if r.disk == nil {
		return nil
	}
	return r.disk.Close()
}

func (r *FileReader) ReadAt(p []byte, off int64) (n int, err error) {
	for n < len(p) {
		if r.disk != nil {
			c, err := r.disk.ReadAt(p[n:], off)
			return n + c, err
		}
		if off >= r.file.Size {
			return n, io.EOF
		}
		if at := off / filePart; at != r.at {
			r.at = -1
			err := r.file.store.rd.QueryRowContext(r.ctx, "SELECT data FROM item_file_parts WHERE item_id = ? AND n = ?", r.file.Item, at).Scan(&r.part)
			if errors.Is(err, sql.ErrNoRows) { // it moved while it was read
				if err := r.fromFolder(); err != nil {
					return n, err
				}
				continue
			} else if err != nil {
				return n, err
			}
			r.at = at
		}
		from := int(off % filePart)
		if from >= len(r.part) {
			return n, io.ErrUnexpectedEOF
		}
		c := copy(p[n:], r.part[from:])
		n, off = n+c, off+int64(c)
	}
	return n, nil
}

// OriginalsToMove lists the originals that are still in the database.
func (s *Store) OriginalsToMove(ctx context.Context) ([]*Original, error) {
	all, err := originalsOf(ctx, s.rd, "EXISTS (SELECT 1 FROM item_file_parts p WHERE p.item_id = f.item_id)")
	for _, f := range all {
		f.store = s
	}
	return all, err
}

func originalsOf(ctx context.Context, db *sql.DB, where string) (all []*Original, err error) {
	rows, err := db.QueryContext(ctx, "SELECT f.item_id, f.name, f.type, f.hash, f.size FROM item_files f WHERE "+where+" ORDER BY f.item_id") // #nosec G202 -- where is fixed SQL
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		f := &Original{}
		if err := rows.Scan(&f.Item, &f.Name, &f.Type, &f.Hash, &f.Size); err != nil {
			return nil, err
		}
		all = append(all, f)
	}
	return all, rows.Err()
}

// MoveOriginal takes an original out of the database: its parts go only once its file is whole in the folder. Stopped at any
// moment, the original is in one of the two places or in both, and moving it again ends the work.
func (s *Store) MoveOriginal(ctx context.Context, f *Original) error {
	s.files.Lock()
	defer s.files.Unlock()
	if CheckOriginal(s.originals(), f.Hash) != nil {
		parts := &FileReader{ctx: ctx, file: f, at: -1}
		err := KeepOriginal(s.originals(), f.Hash, io.NewSectionReader(parts, 0, f.Size))
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, ErrOriginalMissing) { // a part is short, or not there
			return ErrOriginalDamaged
		} else if err != nil {
			return err
		}
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM item_file_parts WHERE item_id = ?", f.Item)
	return err
}

// originalRests is how long the file of an original stays after no article has it.
const originalRests = 24 * time.Hour

// SweepOriginals removes the files that no article has had for a day. None goes while a database that a restore replaced is
// there: going back to it would need them.
func (s *Store) SweepOriginals(ctx context.Context, now time.Time) error {
	s.files.Lock()
	defer s.files.Unlock()
	files, err := os.ReadDir(s.originals())
	if errors.Is(err, fs.ErrNotExist) {
		return nil // no file was ever brought in
	} else if err != nil {
		return err
	}
	if before, err := filepath.Glob(filepath.Join(s.dir, File+".before-restore-*")); err != nil || len(before) > 0 {
		return err
	}
	all, err := originalsOf(ctx, s.rd, "1")
	if err != nil {
		return err
	}
	kept := map[string]bool{}
	for _, f := range all {
		kept[f.Hash] = true
	}
	alone := map[string]time.Time{}
	for _, f := range files {
		name := f.Name()
		if kept[name] || !originalName.MatchString(name) && !strings.HasPrefix(name, ".new-") {
			continue
		}
		since, seen := s.alone[name]
		if !seen {
			since = now
		}
		if now.Sub(since) < originalRests {
			alone[name] = since
		} else if err := os.Remove(filepath.Join(s.originals(), name)); err != nil {
			return err
		}
	}
	s.alone = alone
	return nil
}

// OriginalsIn lists the originals that a copy of the database needs from a folder: those that are not in the copy itself. The
// name of each is its article's title.
func OriginalsIn(ctx context.Context, path string) ([]*Original, error) {
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?mode=ro&immutable=1")
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	var there bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE name = 'item_files')").Scan(&there); err != nil || !there {
		return nil, err // from before files could be brought in
	}
	all, err := originalsOf(ctx, db, "NOT EXISTS (SELECT 1 FROM item_file_parts p WHERE p.item_id = f.item_id)")
	if err != nil {
		return nil, err
	}
	for _, f := range all {
		if err := db.QueryRowContext(ctx, "SELECT title FROM items WHERE id = ?", f.Item).Scan(&f.Name); err != nil {
			return nil, err
		}
	}
	return all, nil
}
