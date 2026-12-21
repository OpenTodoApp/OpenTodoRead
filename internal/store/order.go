package store

import (
	"context"
	"time"
)

// KeptText is something kept, with what its vector or its place is made from.
type KeptText struct {
	ID       int64
	UserID   string
	Title    string
	Text     string
	Category string
	PlacedBy string
}

// KeptToEmbed are kept things without a vector of model, oldest first.
func (s *Store) KeptToEmbed(ctx context.Context, model string, limit int) ([]KeptText, error) {
	return s.keptTexts(ctx, "vec_model != ? ORDER BY id LIMIT ?", model, limit)
}

// Unordered are kept things not placed by anyone that the reader has not tried to place yet.
func (s *Store) Unordered(ctx context.Context, model string, limit int) ([]KeptText, error) {
	return s.keptTexts(ctx, "category = '' AND placed_by = '' AND ordered_at = 0 AND vec_model = ? ORDER BY id LIMIT ?", model, limit)
}

func (s *Store) keptTexts(ctx context.Context, where string, args ...any) ([]KeptText, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, user_id, title, substr(text, 1, 3000), category, placed_by FROM memory WHERE "+where, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []KeptText
	for rows.Next() {
		var k KeptText
		if err := rows.Scan(&k.ID, &k.UserID, &k.Title, &k.Text, &k.Category, &k.PlacedBy); err != nil {
			return nil, err
		}
		all = append(all, k)
	}
	return all, rows.Err()
}

// TryAgain lets the reader try once more to place what nobody placed of a person: when they ask to order it now.
func (s *Store) TryAgain(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET ordered_at = 0 WHERE user_id = ? AND category = '' AND placed_by = ''", userID)
	return err
}

// SetKeptVector keeps the vector of something kept.
func (s *Store) SetKeptVector(ctx context.Context, id int64, model string, vec []byte) error {
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET vec = ?, vec_model = ? WHERE id = ?", vec, model, id)
	return err
}

// MarkOrdered says the reader tried to place something kept, so that it does not try again on its own.
func (s *Store) MarkOrdered(ctx context.Context, id int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE memory SET ordered_at = ? WHERE id = ?", now.Unix(), id)
	return err
}

// KeptVector is the vector of something kept, with where it is.
type KeptVector struct {
	ID       int64
	UserID   string
	ItemID   int64
	Title    string
	Category string
	Vec      []byte
}

// KeptVectors are the vectors of model of what a person kept, or of everyone's when userID is empty.
func (s *Store) KeptVectors(ctx context.Context, userID, model string) ([]KeptVector, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, user_id, item_id, title, category, vec FROM memory
		WHERE vec_model = ? AND (? = '' OR user_id = ?) ORDER BY id`, model, userID, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []KeptVector
	for rows.Next() {
		var k KeptVector
		if err := rows.Scan(&k.ID, &k.UserID, &k.ItemID, &k.Title, &k.Category, &k.Vec); err != nil {
			return nil, err
		}
		all = append(all, k)
	}
	return all, rows.Err()
}

// Followed are the sources a person follows.
func (s *Store) Followed(ctx context.Context, userID string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT source_id FROM subscriptions WHERE user_id = ?", userID)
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

// AddEcho keeps that an article relates to something a person kept; found again, it stays as it was.
func (s *Store) AddEcho(ctx context.Context, userID string, keptID, itemID int64, score float32, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO memory_echoes (user_id, memory_id, item_id, score, found_at)
		VALUES (?, ?, ?, ?, ?)`, userID, keptID, itemID, score, now.Unix())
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
func (s *Store) Echoes(ctx context.Context, userID string, keptID int64, since time.Time, limit int) ([]Echo, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.memory_id, m.title, e.item_id, e.score, e.found_at FROM memory_echoes e
		JOIN memory m ON m.id = e.memory_id WHERE e.user_id = ? AND (? = 0 OR e.memory_id = ?) AND e.found_at >= ?
		ORDER BY e.found_at DESC, e.item_id DESC, e.score DESC LIMIT ?`, userID, keptID, keptID, since.Unix(), limit)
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
