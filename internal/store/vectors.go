package store

import (
	"context"
	"errors"
	"strings"
	"time"
)

// origin is where item i comes from, to tell whether two articles on the same news are of two sources: those found on the
// web are of as many as their sites.
const origin = "(SELECT iif(o.url = '" + WebSourceURL + "', " + siteOf + "(i.url), o.id) FROM sources o WHERE o.id = i.source_id)"

// ToEmbed is an article waiting for a vector.
type ToEmbed struct {
	ID                     int64
	Origin, Title, Content string
	Published              time.Time
}

// Unembedded lists the newest articles published since then, or kept, that the person follows and that
// have no vectors of model, with their passages.
func (s *Store) Unembedded(ctx context.Context, model string, since time.Time, limit int) ([]ToEmbed, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, `+origin+`, i.title, `+itemContent+`, i.published FROM items i `+itemPage+`
		WHERE (i.published >= ? OR i.id IN (SELECT item_id FROM memory WHERE item_id > 0))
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
		if err := rows.Scan(&t.ID, &t.Origin, &t.Title, &t.Content, &published); err != nil {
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

// VectorCounts says how many articles that the person follows of those published since then, or kept, have vectors of
// model, of how many.
func (s *Store) VectorCounts(ctx context.Context, model string, since time.Time) (done, all int, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(EXISTS (SELECT 1 FROM vectors v WHERE v.item_id = i.id AND v.model = ? AND v.passages IS NOT NULL)), 0)
		FROM items i WHERE (i.published >= ? OR i.id IN (SELECT item_id FROM memory WHERE item_id > 0))
		AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = i.source_id)`, model, since.Unix()).Scan(&all, &done)
	return done, all, err
}

// Vector is one article's vector.
type Vector struct {
	ItemID    int64
	Origin    string
	Published time.Time
	Vec       []byte
	Passages  []byte
	// Kept says the person kept the article: it is searched however old it is.
	Kept bool
}

// Vectors calls each with the vectors of model of the articles published since then or kept, or by itemID when it is
// not 0.
func (s *Store) Vectors(ctx context.Context, model string, since time.Time, itemID int64, each func(Vector)) error {
	rows, err := s.rd.QueryContext(ctx, `SELECT v.item_id, `+origin+`, i.published, v.vec, coalesce(v.passages, x''),
		i.id IN (SELECT item_id FROM memory WHERE item_id > 0) FROM vectors v JOIN items i ON i.id = v.item_id
		WHERE v.model = ? AND (i.published >= ? OR i.id = ? OR (? = 0 AND i.id IN (SELECT item_id FROM memory WHERE item_id > 0)))`,
		model, since.Unix(), itemID, itemID)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v Vector
		var published int64
		if err := rows.Scan(&v.ItemID, &v.Origin, &published, &v.Vec, &v.Passages, &v.Kept); err != nil {
			return err
		}
		v.Published = time.Unix(published, 0)
		each(v)
	}
	return rows.Err()
}

// ItemsByID reads the items of ids a person can read (from a source they follow, or kept), in the order of ids.
func (s *Store) ItemsByID(ctx context.Context, ids []int64) ([]Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		args = append(args, id)
	}
	// #nosec G202 -- fixed columns and one placeholder per id
	rows, err := s.rd.QueryContext(ctx, "SELECT "+itemColumns+` FROM items i `+itemJoins+`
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

// VectorsOf calls each with the vectors of model of the articles ids: the whole article, and its passages.
func (s *Store) VectorsOf(ctx context.Context, model string, ids []int64, each func(id int64, vec, passages []byte)) error {
	return s.vectorsOf(ctx, "SELECT item_id, vec, coalesce(passages, x'') FROM vectors WHERE model = ? AND item_id IN ", model, ids, each)
}

// KeptVectorsOf calls each with the vectors of model of the kept things ids.
func (s *Store) KeptVectorsOf(ctx context.Context, model string, ids []int64, each func(id int64, vec, passages []byte)) error {
	return s.vectorsOf(ctx, "SELECT id, vec, coalesce(passages, x'') FROM memory WHERE vec_model = ? AND vec IS NOT NULL AND id IN ", model, ids, each)
}

func (s *Store) vectorsOf(ctx context.Context, query, model string, ids []int64, each func(id int64, vec, passages []byte)) error {
	for len(ids) > 0 {
		batch := ids[:min(len(ids), 500)]
		ids = ids[len(batch):]
		args := []any{model}
		for _, id := range batch {
			args = append(args, id)
		}
		// #nosec G202 -- a fixed query and one placeholder per id
		rows, err := s.rd.QueryContext(ctx, query+"(?"+strings.Repeat(", ?", len(batch)-1)+")", args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			var vec, passages []byte
			if err := rows.Scan(&id, &vec, &passages); err != nil {
				_ = rows.Close()
				return err
			}
			each(id, vec, passages)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
	}
	return nil
}
