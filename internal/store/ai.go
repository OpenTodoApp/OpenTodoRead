package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
)

// Summary reads what the model wrote of an item in lang with the instructions marked madeWith, if it did.
func (s *Store) Summary(ctx context.Context, itemID int64, lang, madeWith string) (string, error) {
	var text string
	err := s.rd.QueryRowContext(ctx, "SELECT text FROM summaries WHERE item_id = ? AND lang = ? AND made_with = ?", itemID, lang, madeWith).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return text, err
}

// SetSummary keeps what the model wrote of an item in lang, in place of what it wrote with other instructions.
func (s *Store) SetSummary(ctx context.Context, itemID int64, lang, madeWith, text, model string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO summaries (item_id, lang, made_with, text, model, created_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET made_with = excluded.made_with, text = excluded.text, model = excluded.model, created_at = excluded.created_at`,
		itemID, lang, madeWith, text, model, now.Unix())
	return err
}

// Related lists the items a person can read that share the most words with question, best first, with their
// content. It is how a question finds its material without a model.
func (s *Store) Related(ctx context.Context, question string, limit int) ([]Item, error) {
	var terms []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(fold(question), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) < 3 || stopwords[w] || questionWords[w] || seen[w] {
			continue
		}
		seen[w] = true
		terms = append(terms, `"`+w+`"*`)
	}
	if len(terms) == 0 {
		return nil, nil
	}
	rows, err := s.rd.QueryContext(ctx, "SELECT "+itemColumns+`
		FROM (SELECT rowid, rank FROM items_fts WHERE items_fts MATCH ? ORDER BY rank LIMIT 200) f
		JOIN items i ON i.id = f.rowid `+itemJoins+`
		WHERE `+visible+`
		ORDER BY f.rank LIMIT ?`, strings.Join(terms, " OR "), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *it)
	}
	return all, rows.Err()
}

// questionWords are words of a question that say nothing about its subject.
var questionWords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`what who why how when where which did does the and for are was were has have
		say said says about cosa chi come quando dove quale quali perche hanno detto dice dicono parla parlato the una uno
		del dei che non per con tra fra gli sul sui nel`) {
		questionWords[w] = true
	}
}
