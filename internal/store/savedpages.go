package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// SavedSourceURL is the address of the source of the pages the person saves one by one to read later. It is made with
// the first one, is never fetched, and is otherwise a source like any other.
const SavedSourceURL = "saved:"

// SavedSource is that source, followed; name is what a new one is called.
func (s *Store) SavedSource(ctx context.Context, name string, now time.Time) (*Source, error) {
	return s.Subscribe(ctx, SavedSourceURL, name, "", "", now)
}

// SavedItem is what that source calls guid; ErrNotFound when it has no such thing, or is not there yet.
func (s *Store) SavedItem(ctx context.Context, guid string) (id int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT i.id FROM items i JOIN sources s ON s.id = i.source_id WHERE s.url = ? AND i.guid = ?",
		SavedSourceURL, guid).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return id, err
}
