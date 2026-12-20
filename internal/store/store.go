// Package store keeps everything OpenTodo Read knows in one SQLite file.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // the "sqlite" driver
)

// Store is safe for use by several goroutines.
type Store struct {
	db *sql.DB
}

// ErrNotFound says that there is no such row.
var ErrNotFound = errors.New("not found")

// migrations run in order, once each. Add to the end; never change one that was released.
var migrations = []string{
	`CREATE TABLE settings (name TEXT PRIMARY KEY, value BLOB NOT NULL) STRICT;`,
}

const databaseFile = "read.db"

// Open opens or creates the database in dir.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := writable(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, databaseFile)
	query := url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)", "secure_delete(1)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+query.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer is what SQLite allows; reads get their own pool when they need one
	s := &Store{db: db}
	if err := s.prepare(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return s, os.Chmod(path, 0o600)
}

// writable says what to do when the folder belongs to someone else, as a folder of the host does that Docker made.
func writable(dir string) error {
	f, err := os.CreateTemp(dir, ".try-")
	if errors.Is(err, fs.ErrPermission) {
		me := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
		return fmt.Errorf("cannot write to %s, because this app runs as user %s and the folder is not theirs. "+
			"If it is a folder of your server, run there: sudo chown -R %s <the folder>. Or use a Docker volume instead", dir, me, me)
	}
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}

func (s *Store) prepare(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("the database is from a newer version of the app (%d, this one knows %d)", version, len(migrations))
	}
	for i, migration := range migrations[version:] {
		err := s.inTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version+i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %d: %w", version+i+1, err)
		}
	}
	return nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Ping says whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) inTx(ctx context.Context, do func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := do(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// Setting reads one setting.
func (s *Store) Setting(ctx context.Context, name string) (value []byte, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE name = ?", name).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return value, err
}

// SetSetting writes one setting.
func (s *Store) SetSetting(ctx context.Context, name string, value []byte) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO settings VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value", name, value)
	return err
}
