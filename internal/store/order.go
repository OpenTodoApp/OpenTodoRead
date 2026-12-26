package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// KeptText is something kept, with what its vector or its place is made from.
type KeptText struct {
	ID       int64
	Title    string
	Text     string
	Category string
	PlacedBy string
}

// keptTextMost is how much of a kept text is read to embed and place it: its passages are searched up to here.
const keptTextMost = 60000

// KeptToEmbed are kept things without a vector of model, oldest first.
func (s *Store) KeptToEmbed(ctx context.Context, model string, limit int) ([]KeptText, error) {
	return s.keptTexts(ctx, "(vec_model != ? OR passages IS NULL) ORDER BY id LIMIT ?", model, limit)
}

// Unordered are kept things not placed by anyone that the reader has not tried to place yet.
func (s *Store) Unordered(ctx context.Context, model string, limit int) ([]KeptText, error) {
	return s.keptTexts(ctx, "category = '' AND placed_by = '' AND ordered_at = 0 AND vec_model = ? ORDER BY id LIMIT ?", model, limit)
}

func (s *Store) keptTexts(ctx context.Context, where string, args ...any) ([]KeptText, error) {
	// #nosec G202 -- where is a constant from this file's callers; values go in args.
	rows, err := s.rd.QueryContext(ctx, "SELECT id, title, substr(text, 1, ?), category, placed_by FROM memory WHERE "+where,
		append([]any{keptTextMost}, args...)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []KeptText
	for rows.Next() {
		var k KeptText
		if err := rows.Scan(&k.ID, &k.Title, &k.Text, &k.Category, &k.PlacedBy); err != nil {
			return nil, err
		}
		all = append(all, k)
	}
	return all, rows.Err()
}

// TryAgain lets the reader try once more to place what nobody placed: when the person asks to order it now.
func (s *Store) TryAgain(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET ordered_at = 0 WHERE category = '' AND placed_by = ''")
	return err
}

// SetKeptVector keeps the vector of something kept.
func (s *Store) SetKeptVector(ctx context.Context, id int64, model string, vec, passages []byte) error {
	if passages == nil {
		passages = []byte{}
	}
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET vec = ?, vec_model = ?, passages = ? WHERE id = ?", vec, model, passages, id)
	return err
}

// KeptPassages calls each with the vectors of model of what is kept and of their passages.
func (s *Store) KeptPassages(ctx context.Context, model string, each func(id int64, vec, passages []byte)) error {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, vec, coalesce(passages, x'') FROM memory WHERE vec_model = ? AND vec IS NOT NULL", model)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var vec, passages []byte
		if err := rows.Scan(&id, &vec, &passages); err != nil {
			return err
		}
		each(id, vec, passages)
	}
	return rows.Err()
}

// MarkOrdered says the reader tried to place something kept, so that it does not try again on its own.
func (s *Store) MarkOrdered(ctx context.Context, id int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET ordered_at = ? WHERE id = ?", now.Unix(), id)
	return err
}

// KeptVector is the vector of something kept, with where it is.
type KeptVector struct {
	ID       int64
	ItemID   int64
	Title    string
	Category string
	Vec      []byte
}

// KeptVectors are the vectors of model of what the person kept.
func (s *Store) KeptVectors(ctx context.Context, model string) ([]KeptVector, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT id, item_id, title, category, vec FROM memory
		WHERE vec_model = ? ORDER BY id`, model)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []KeptVector
	for rows.Next() {
		var k KeptVector
		if err := rows.Scan(&k.ID, &k.ItemID, &k.Title, &k.Category, &k.Vec); err != nil {
			return nil, err
		}
		all = append(all, k)
	}
	return all, rows.Err()
}

// Followed are the sources a person follows.
func (s *Store) Followed(ctx context.Context) (map[string]bool, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT source_id FROM subscriptions")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		all[id] = true
	}
	return all, rows.Err()
}

// AddEcho keeps that an article relates to something a person kept; found again, it stays as it was. The article of a
// page that was kept by its address is that page, not news about it.
func (s *Store) AddEcho(ctx context.Context, keptID, itemID int64, score float32, now time.Time) error {
	var kept, item string
	err := s.rd.QueryRowContext(ctx, "SELECT m.url, i.url FROM memory m, items i WHERE m.id = ? AND i.id = ?", keptID, itemID).Scan(&kept, &item)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && kept != "" && AddressKey(kept) == AddressKey(item)) {
		return nil
	} else if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT OR IGNORE INTO memory_echoes (memory_id, item_id, score, found_at)
		VALUES (?, ?, ?, ?)`, keptID, itemID, score, now.Unix())
	return err
}

// Echo is a new article related to something kept.
type Echo struct {
	KeptID    int64
	KeptTitle string
	ItemID    int64
	Score     float64
	FoundAt   time.Time
}

// Echoes are the articles related to what the person kept, found since a time, newest first; with keptID, only those
// related to it.
func (s *Store) Echoes(ctx context.Context, keptID int64, since time.Time, limit int) ([]Echo, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT e.memory_id, m.title, e.item_id, e.score, e.found_at FROM memory_echoes e
		JOIN memory m ON m.id = e.memory_id WHERE (? = 0 OR e.memory_id = ?) AND e.found_at >= ?
		ORDER BY e.found_at DESC, e.item_id DESC, e.score DESC LIMIT ?`, keptID, keptID, since.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Echo
	for rows.Next() {
		var e Echo
		var at int64
		if err := rows.Scan(&e.KeptID, &e.KeptTitle, &e.ItemID, &e.Score, &at); err != nil {
			return nil, err
		}
		e.FoundAt = time.Unix(at, 0)
		all = append(all, e)
	}
	return all, rows.Err()
}

// KeptCounts says how many kept things have vectors of model, of how many.
func (s *Store) KeptCounts(ctx context.Context, model string) (done, all int, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT count(*), coalesce(sum(vec_model = ? AND passages IS NOT NULL), 0) FROM memory", model).Scan(&all, &done)
	return done, all, err
}
