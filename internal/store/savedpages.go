package store

import (
	"context"
	"time"
)

// SavedSourceURL is the address of the source of the pages the person saves one by one to read later. It is made with
// the first one, is never fetched, and is otherwise a source like any other.
const SavedSourceURL = "saved:"

// SavedSource is that source, followed; name is what a new one is called.
func (s *Store) SavedSource(ctx context.Context, name string, now time.Time) (*Source, error) {
	return s.Subscribe(ctx, SavedSourceURL, name, "", "", now)
}
