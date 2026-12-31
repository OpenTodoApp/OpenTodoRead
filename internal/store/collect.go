package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// The AI's hand in the collections (OpenSpec: collections). A label the AI put on an article has by_ai = 1 in
// item_labels. A collection the AI made has a row in ai_labels: it is temporary until the person makes it theirs (by
// putting an article in it, naming it in a rule or keeping it), and refused once they empty it, so that it is not made
// again.

// AILabel is a collection the AI put an article in.
type AILabel struct {
	Label string `json:"label"`
	// Temporary says that the AI made the collection too, and the person has not made it theirs.
	Temporary bool `json:"temporary,omitempty"`
}

// temporary is the condition that the collection in the column named was made by the AI and is not the person's yet.
func temporary(label string) string {
	return "EXISTS (SELECT 1 FROM ai_labels a WHERE a.label = " + label + " AND a.kept_at = 0)"
}

// Uncollected lists the newest articles published since then that the person follows, that are in no collection and
// that the AI has not looked at yet.
func (s *Store) Uncollected(ctx context.Context, since time.Time, limit int) ([]ToTag, error) {
	return s.toTag(ctx, `NOT EXISTS (SELECT 1 FROM collected c WHERE c.item_id = i.id)
		AND NOT EXISTS (SELECT 1 FROM item_labels l WHERE l.item_id = i.id)
		AND NOT EXISTS (SELECT 1 FROM memory m WHERE m.item_id = i.id AND m.item_id > 0 AND m.category != '')`, since, limit)
}

// Shelf is what the AI needs to know to put articles in collections.
type Shelf struct {
	Collections []Collection
	// Refused are the collections the AI made and the person emptied.
	Refused []string
	// Made is how many collections the AI made since the time asked for.
	Made int
}

// Collection is a label with the titles of the last articles the person or a rule put in it, which say what it is for.
type Collection struct {
	Label  string
	Titles []string
}

// Shelf reads the collections: those with articles, and those a rule names. since is for Shelf.Made.
func (s *Store) Shelf(ctx context.Context, since time.Time) (*Shelf, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT n.label, coalesce((SELECT json_group_array(title) FROM (
			SELECT i.title, i.id FROM item_labels l JOIN items i ON i.id = l.item_id WHERE l.label = n.label AND l.by_ai = 0
			UNION SELECT m.title, m.item_id FROM memory m WHERE m.category = n.label ORDER BY 2 DESC LIMIT 3)), '[]')
		FROM (SELECT label FROM item_labels UNION SELECT category FROM memory WHERE category != '' UNION SELECT a.value ->> 'label' FROM rules, json_each(rules.actions) a WHERE a.value ->> 'do' = 'label') n
		ORDER BY n.label COLLATE NOCASE, n.label`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var shelf Shelf
	for rows.Next() {
		var c Collection
		var titles string
		if err := rows.Scan(&c.Label, &titles); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(titles), &c.Titles); err != nil {
			return nil, err
		}
		shelf.Collections = append(shelf.Collections, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var refused string
	err = s.rd.QueryRowContext(ctx, `SELECT coalesce(json_group_array(label) FILTER (WHERE refused_at > 0), '[]'),
		count(*) FILTER (WHERE made_at > ?) FROM ai_labels`, since.Unix()).Scan(&refused, &shelf.Made)
	if err != nil {
		return nil, err
	}
	return &shelf, json.Unmarshal([]byte(refused), &shelf.Refused)
}

// Collect puts articles in the collections the AI chose for each, by article, and remembers that it looked at them;
// an article in none is remembered too. made names the collection the AI makes with this, if any. An article that is
// gone is skipped, and a collection it was already in stays whose it was.
func (s *Store) Collect(ctx context.Context, chosen map[int64][]string, made string, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if made != "" {
			if _, err := tx.ExecContext(ctx, `INSERT INTO ai_labels (label, made_at) VALUES (?, ?)
				ON CONFLICT DO UPDATE SET made_at = excluded.made_at, kept_at = 0, refused_at = 0`, made, now.Unix()); err != nil {
				return err
			}
		}
		for id, labels := range chosen {
			if _, err := tx.ExecContext(ctx, `INSERT INTO collected SELECT id, ? FROM items WHERE id = ?
				ON CONFLICT DO UPDATE SET at = excluded.at`, now.Unix(), id); err != nil {
				return err
			}
			for _, label := range labels {
				if _, err := tx.ExecContext(ctx, `INSERT INTO item_labels (item_id, label, by_ai, added_at) SELECT id, ?, 1, ? FROM items WHERE id = ?
					ON CONFLICT DO NOTHING`, label, now.Unix(), id); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// RemoveAILabels takes an article out of every collection the AI put it in, and says how many. The AI does not put it
// back on its own.
func (s *Store) RemoveAILabels(ctx context.Context, itemID int64, now time.Time) (int, error) {
	if _, err := s.Item(ctx, itemID); err != nil {
		return 0, err
	}
	var n int64
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id = ? AND by_ai = 1", itemID)
		if err != nil {
			return err
		}
		if n, err = res.RowsAffected(); err != nil {
			return err
		}
		return refuseEmptied(ctx, tx, now)
	})
	return int(n), err
}

// KeepLabel makes a collection the AI made the person's own. It is not found when it is not a temporary one in use.
func (s *Store) KeepLabel(ctx context.Context, label string, now time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE ai_labels SET kept_at = ? WHERE label = ? AND kept_at = 0
		AND EXISTS (SELECT 1 FROM item_labels l WHERE l.label = ai_labels.label)`, now.Unix(), label)
	return affected(res, err)
}

// ownLabel makes a collection the person's when they use it themselves.
func ownLabel(ctx context.Context, tx *sql.Tx, label string, now time.Time) error {
	_, err := tx.ExecContext(ctx, "UPDATE ai_labels SET kept_at = ? WHERE label = ? AND kept_at = 0", now.Unix(), label)
	return err
}

// refuseEmptied remembers the temporary collections the person took the last article out of. It runs only when a
// person takes articles out: one that empties because its articles grew old may be made again.
func refuseEmptied(ctx context.Context, tx *sql.Tx, now time.Time) error {
	_, err := tx.ExecContext(ctx, `UPDATE ai_labels SET refused_at = ? WHERE kept_at = 0 AND refused_at = 0
		AND NOT EXISTS (SELECT 1 FROM item_labels l WHERE l.label = ai_labels.label)
		AND NOT EXISTS (SELECT 1 FROM memory m WHERE m.category = ai_labels.label)`, now.Unix())
	return err
}
