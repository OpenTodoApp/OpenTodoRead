package store

import (
	"context"
	"strings"
	"time"
)

// ToEmbed is an article waiting for a vector.
type ToEmbed struct {
	ID                       int64
	SourceID, Title, Content string
	Published                time.Time
}

// Unembedded lists the newest articles published since then, or saved by someone, that someone follows and that
// have no vectors of model, with their passages.
func (s *Store) Unembedded(ctx context.Context, model string, since time.Time, limit int) ([]ToEmbed, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.source_id, i.title, i.content, i.published FROM items i
		WHERE (i.published >= ? OR i.id IN (SELECT item_id FROM item_states WHERE saved_at > 0))
		AND NOT EXISTS (SELECT 1 FROM vectors v WHERE v.item_id = i.id AND v.model = ? AND v.passages IS NOT NULL)
		AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = i.source_id)
		ORDER BY i.published DESC, i.id DESC LIMIT ?`, since.Unix(), model, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []ToEmbed
	for rows.Next() {
		var t ToEmbed
		var published int64
		if err := rows.Scan(&t.ID, &t.SourceID, &t.Title, &t.Content, &published); err != nil {
			return nil, err
		}
		t.Published = time.Unix(published, 0)
		all = append(all, t)
	}
	return all, rows.Err()
}

// SetVector keeps the vectors model made of an article: of all of it, and of its passages.
func (s *Store) SetVector(ctx context.Context, itemID int64, model string, vec, passages []byte) error {
	if passages == nil {
		passages = []byte{}
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO vectors (item_id, model, vec, passages) VALUES (?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET model = excluded.model, vec = excluded.vec, passages = excluded.passages`, itemID, model, vec, passages)
	return err
}

// VectorCounts says how many articles that someone follows of those published since then, or saved, have vectors of
// model, of how many.
func (s *Store) VectorCounts(ctx context.Context, model string, since time.Time) (done, all int, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(EXISTS (SELECT 1 FROM vectors v WHERE v.item_id = i.id AND v.model = ? AND v.passages IS NOT NULL)), 0)
		FROM items i WHERE (i.published >= ? OR i.id IN (SELECT item_id FROM item_states WHERE saved_at > 0))
		AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = i.source_id)`, model, since.Unix()).Scan(&all, &done)
	return done, all, err
}

// Vector is one article's vector.
type Vector struct {
	ItemID    int64
	SourceID  string
	Published time.Time
	Vec       []byte
	Passages  []byte
	// Saved says someone saved the article: it is searched however old it is.
	Saved bool
}

// Vectors calls each with the vectors of model of the articles published since then or saved, or by itemID when it is
// not 0.
func (s *Store) Vectors(ctx context.Context, model string, since time.Time, itemID int64, each func(Vector)) error {
	rows, err := s.rd.QueryContext(ctx, `SELECT v.item_id, i.source_id, i.published, v.vec, coalesce(v.passages, x''),
		i.id IN (SELECT item_id FROM item_states WHERE saved_at > 0) FROM vectors v JOIN items i ON i.id = v.item_id
		WHERE v.model = ? AND (i.published >= ? OR i.id = ? OR (? = 0 AND i.id IN (SELECT item_id FROM item_states WHERE saved_at > 0)))`,
		model, since.Unix(), itemID, itemID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v Vector
		var published int64
		if err := rows.Scan(&v.ItemID, &v.SourceID, &published, &v.Vec, &v.Passages, &v.Saved); err != nil {
			return err
		}
		v.Published = time.Unix(published, 0)
		each(v)
	}
	return rows.Err()
}

// ItemsByID reads the items of ids a person can read (from a source they follow, or saved), in the order of ids.
func (s *Store) ItemsByID(ctx context.Context, userID string, ids []int64) ([]Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := []any{userID, userID, userID}
	for _, id := range ids {
		args = append(args, id)
	}
	// #nosec G202 -- fixed columns and one placeholder per id
	rows, err := s.rd.QueryContext(ctx, "SELECT "+itemColumns+` FROM items i JOIN sources s ON s.id = i.source_id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = ?
		WHERE `+visible+` AND i.id IN (?`+strings.Repeat(", ?", len(ids)-1)+")", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	byID := map[int64]Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		byID[it.ID] = *it
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Item
	for _, id := range ids {
		if it, ok := byID[id]; ok {
			out = append(out, it)
		}
	}
	return out, nil
}
