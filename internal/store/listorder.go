package store

import (
	"context"
	"database/sql"
)

// OldestFirst says whether the person wants the list of a source, or else of a folder, oldest first.
func (s *Store) OldestFirst(ctx context.Context, sourceID, folder string) (oldest bool, err error) {
	ask, of := "SELECT EXISTS (SELECT 1 FROM subscriptions WHERE source_id = ? AND oldest_first = 1)", sourceID
	if sourceID == "" {
		ask, of = "SELECT EXISTS (SELECT 1 FROM oldest_first_folders WHERE folder = ?)", folder
	}
	err = s.rd.QueryRowContext(ctx, ask, of).Scan(&oldest)
	return oldest, err
}

// SetOldestFirst remembers in which order the person wants the list of a source, or else of a folder.
func (s *Store) SetOldestFirst(ctx context.Context, sourceID, folder string, oldest bool) error {
	if sourceID != "" {
		res, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET oldest_first = ? WHERE source_id = ?", oldest, sourceID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var there bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM subscriptions WHERE folder = ? AND folder != '')", folder).Scan(&there); err != nil {
			return err
		}
		if !there {
			return ErrNotFound
		}
		change := "DELETE FROM oldest_first_folders WHERE folder = ?"
		if oldest {
			change = "INSERT OR IGNORE INTO oldest_first_folders (folder) VALUES (?)"
		}
		_, err := tx.ExecContext(ctx, change, folder)
		return err
	})
}

// NewestItem is the highest id of an item, 0 when there is none: what "mark all read" goes up to, so that it leaves
// what arrives after the list was read.
func (s *Store) NewestItem(ctx context.Context) (id int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM items").Scan(&id)
	return id, err
}
