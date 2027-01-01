package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/names"
)

// Kinds of entity: who and what an article is about. A name found without a model may have none.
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
			id, err := nameID(ctx, tx, names.Key(e.Name), strings.TrimSpace(e.Name), e.Kind, byModel)
			if err != nil {
				return err
			}
			if id == 0 {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO item_names (item_id, name_id, main, told) VALUES (?, ?, 1, 1)
				ON CONFLICT DO UPDATE SET main = 1, told = 1`, itemID, id); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO tagged VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET model = excluded.model, tagged_at = excluded.tagged_at`, itemID, model, now.Unix())
		return err
	})
}

const kindOrder = "CASE e.kind WHEN 'person' THEN 0 WHEN 'org' THEN 1 WHEN 'place' THEN 2 WHEN 'topic' THEN 4 ELSE 3 END"

// FindEntity finds an entity by its name, of any kind; people and organisations come first.
func (s *Store) FindEntity(ctx context.Context, name string) (*Entity, error) {
	var id int64
	err := s.rd.QueryRowContext(ctx, "SELECT e.id FROM names e WHERE e.key = ? AND e.hidden = 0 ORDER BY "+kindOrder+" LIMIT 1",
		names.Key(name)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.EntityByID(ctx, id)
}

// TopEntities lists what most articles a person follows, published since then, are about. kind may be empty for all.
// An entity of one article only is left out: it says nothing about what is being talked about.
func (s *Store) TopEntities(ctx context.Context, since time.Time, kind string, limit int) ([]EntityCount, error) {
	return s.entityCounts(ctx, `SELECT e.id, e.kind, e.name, count(DISTINCT i.id) AS n FROM items i
		JOIN subscriptions sub ON sub.source_id = i.source_id
		JOIN item_names l ON l.item_id = i.id AND l.main = 1
		JOIN names w ON w.id = l.name_id
		JOIN names e ON e.id = `+theOne("w")+` AND e.hidden = 0
		WHERE i.published >= ? AND (? = '' OR e.kind = ?)
		GROUP BY e.id HAVING n > 1 ORDER BY n DESC, e.name COLLATE NOCASE, e.id LIMIT ?`, since.Unix(), kind, kind, limit)
}

func (s *Store) entityCounts(ctx context.Context, query string, args ...any) ([]EntityCount, error) {
	rows, err := s.rd.QueryContext(ctx, query, args...)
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

// ForgetEntities removes the names that nothing has any more, but for those the person said something of and those a
// watcher looks for.
func (s *Store) ForgetEntities(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM names WHERE sure < 2 AND same_as = 0 AND hidden = 0
		AND NOT EXISTS (SELECT 1 FROM item_names WHERE name_id = names.id) AND NOT EXISTS (SELECT 1 FROM kept_names WHERE name_id = names.id)
		AND id NOT IN (SELECT same_as FROM names WHERE same_as != 0) AND id NOT IN (SELECT entity_id FROM watchers)`)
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
