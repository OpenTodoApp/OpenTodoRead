package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Kinds of entity: who and what an article is about.
const (
	Person = "person"
	Org    = "org"
	Place  = "place"
	Topic  = "topic"
)

// Entity is a person, an organisation, a place or a topic that articles are about.
type Entity struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// EntityCount is an entity with how many articles a person follows are about it.
type EntityCount struct {
	Entity
	Count int `json:"count"`
}

// ToTag is an article waiting for the model to read it for entities.
type ToTag struct {
	ID             int64
	Title, Content string
}

// Untagged lists the newest articles published since then that the person follows and the model has not read yet.
func (s *Store) Untagged(ctx context.Context, since time.Time, limit int) ([]ToTag, error) {
	return s.toTag(ctx, "i.id NOT IN (SELECT item_id FROM tagged)", since, limit)
}

// toTag lists the newest articles published since then that the person follows and that still wait, by a fixed condition
// with its args.
func (s *Store) toTag(ctx context.Context, waits string, since time.Time, limit int, args ...any) ([]ToTag, error) {
	// #nosec G202 -- waits is fixed SQL of the callers; the values are parameters
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.title, `+itemContent+` FROM items i `+itemPage+`
		WHERE i.published >= ? AND `+waits+`
		AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = i.source_id)
		ORDER BY i.published DESC, i.id DESC LIMIT ?`, append(append([]any{since.Unix()}, args...), limit)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []ToTag
	for rows.Next() {
		var t ToTag
		if err := rows.Scan(&t.ID, &t.Title, &t.Content); err != nil {
			return nil, err
		}
		all = append(all, t)
	}
	return all, rows.Err()
}

// SetEntities records what the model found in an article, and that it read it. An article that is gone is skipped.
func (s *Store) SetEntities(ctx context.Context, itemID int64, model string, found []Entity, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var one int
		err := tx.QueryRowContext(ctx, "SELECT 1 FROM items WHERE id = ?", itemID).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, e := range found {
			key := fold(strings.TrimSpace(e.Name))
			if key == "" {
				continue
			}
			var id int64
			err := tx.QueryRowContext(ctx, `INSERT INTO entities (kind, name, key) VALUES (?, ?, ?)
				ON CONFLICT (kind, key) DO UPDATE SET kind = kind RETURNING id`, e.Kind, strings.TrimSpace(e.Name), key).Scan(&id)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO item_entities VALUES (?, ?) ON CONFLICT DO NOTHING", itemID, id); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO tagged VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET model = excluded.model, tagged_at = excluded.tagged_at`, itemID, model, now.Unix())
		return err
	})
}

// ItemEntities lists what an article is about: people, then organisations, places and topics.
func (s *Store) ItemEntities(ctx context.Context, itemID int64) ([]Entity, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT e.id, e.kind, e.name FROM item_entities ie JOIN entities e ON e.id = ie.entity_id
		WHERE ie.item_id = ? ORDER BY `+kindOrder+`, e.name COLLATE NOCASE`, itemID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Entity{}
	for rows.Next() {
		var e Entity
		if err := rows.Scan(&e.ID, &e.Kind, &e.Name); err != nil {
			return nil, err
		}
		all = append(all, e)
	}
	return all, rows.Err()
}

const kindOrder = "CASE e.kind WHEN 'person' THEN 0 WHEN 'org' THEN 1 WHEN 'place' THEN 2 ELSE 3 END"

// EntityByID reads one entity.
func (s *Store) EntityByID(ctx context.Context, id int64) (*Entity, error) {
	var e Entity
	err := s.rd.QueryRowContext(ctx, "SELECT id, kind, name FROM entities WHERE id = ?", id).Scan(&e.ID, &e.Kind, &e.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &e, err
}

// FindEntity finds an entity by its name, of any kind; people and organisations come first.
func (s *Store) FindEntity(ctx context.Context, name string) (*Entity, error) {
	var e Entity
	err := s.rd.QueryRowContext(ctx, "SELECT e.id, e.kind, e.name FROM entities e WHERE e.key = ? ORDER BY "+kindOrder+" LIMIT 1",
		fold(strings.TrimSpace(name))).Scan(&e.ID, &e.Kind, &e.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &e, err
}

// TopEntities lists what most articles a person follows, published since then, are about. kind may be empty for all.
// An entity of one article only is left out: it says nothing about what is being talked about.
func (s *Store) TopEntities(ctx context.Context, since time.Time, kind string, limit int) ([]EntityCount, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT e.id, e.kind, e.name, count(*) AS n FROM item_entities ie
		JOIN entities e ON e.id = ie.entity_id
		JOIN items i ON i.id = ie.item_id
		JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE i.published >= ? AND (? = '' OR e.kind = ?)
		GROUP BY e.id HAVING n > 1 ORDER BY n DESC, e.name COLLATE NOCASE LIMIT ?`, since.Unix(), kind, kind, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []EntityCount{}
	for rows.Next() {
		var e EntityCount
		if err := rows.Scan(&e.ID, &e.Kind, &e.Name, &e.Count); err != nil {
			return nil, err
		}
		all = append(all, e)
	}
	return all, rows.Err()
}

// ForgetEntities removes entities that no article is about any more.
func (s *Store) ForgetEntities(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM entities WHERE id NOT IN (SELECT entity_id FROM item_entities)")
	return err
}

// Mentions says whether name is written in text as whole words, ignoring case and accents. It keeps a model from
// naming someone an article does not.
func Mentions(text, name string) bool {
	n := fold(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	hay := fold(text)
	for at := 0; ; {
		i := strings.Index(hay[at:], n)
		if i < 0 {
			return false
		}
		start, end := at+i, at+i+len(n)
		before, _ := utf8.DecodeLastRuneInString(hay[:start])
		after, _ := utf8.DecodeRuneInString(hay[end:])
		if !word(before) && !word(after) {
			return true
		}
		at = start + 1
	}
}

func word(r rune) bool { return r != utf8.RuneError && (unicode.IsLetter(r) || unicode.IsDigit(r)) }
