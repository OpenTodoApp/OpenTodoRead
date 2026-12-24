package store

import (
	"context"
	"database/sql"
	"errors"
	"io"
)

// Original is the file an article came from: a book, a PDF.
type Original struct {
	Item       int64
	Name, Type string
	Hash       string // SHA-256, in hexadecimal
	Size       int64
	store      *Store
}

// filePart is how much of a file is in a row, so that a picture in a large book is read without the whole of it.
const filePart = 256 << 10

// SetFile keeps the original of an article, once. It is in the database, so that a backup has it: unlike a page, it
// cannot be asked for again.
func (s *Store) SetFile(ctx context.Context, item int64, name, kind, hash string, data []byte) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO item_files (item_id, name, type, hash, size) VALUES (?, ?, ?, ?, ?)", item, name, kind, hash, len(data))
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err
		}
		for n := 0; n*filePart < len(data); n++ {
			if _, err := tx.ExecContext(ctx, "INSERT INTO item_file_parts VALUES (?, ?, ?)", item, n, data[n*filePart:min(len(data), (n+1)*filePart)]); err != nil {
				return err
			}
		}
		return nil
	})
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

// Reader reads the file, for one request.
func (f *Original) Reader(ctx context.Context) *FileReader {
	return &FileReader{ctx: ctx, file: f, at: -1}
}

// FileReader is the io.ReaderAt of an Original. It is for one goroutine at a time: it keeps the last part read.
type FileReader struct {
	ctx  context.Context
	file *Original
	at   int64
	part []byte
}

func (r *FileReader) ReadAt(p []byte, off int64) (n int, err error) {
	for n < len(p) {
		if off >= r.file.Size {
			return n, io.EOF
		}
		if at := off / filePart; at != r.at {
			r.at = -1
			if err := r.file.store.rd.QueryRowContext(r.ctx, "SELECT data FROM item_file_parts WHERE item_id = ? AND n = ?", r.file.Item, at).Scan(&r.part); err != nil {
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
