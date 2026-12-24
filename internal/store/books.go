package store

import (
	"context"
	"database/sql"
	"html"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/readlater"
)

// What a person highlighted in a book comes without the book (OpenSpec: memory, "Bringing in highlights"). It is kept as
// one thing without an address, whose text is the highlights themselves, a paragraph each: so searching, asking, routes
// and what comes back work on it as on an article.

// ImportedBook is what was highlighted in one book elsewhere, to keep.
type ImportedBook struct {
	readlater.Book
	Source, Category string
}

// ImportBooks keeps the books that are not in the memory yet, and gives the others the highlights they lack. It says how
// many books and how many highlights were new; without keep, how many would be.
func (s *Store) ImportBooks(ctx context.Context, list []ImportedBook, keep bool, now time.Time) (added, marks int, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		known, err := keptBooks(ctx, tx)
		if err != nil {
			return err
		}
		for _, b := range list {
			id, content := known[bookKey(b.Title, b.Author)], ""
			if id == 0 {
				added++
			} else if err := tx.QueryRowContext(ctx, "SELECT content FROM memory WHERE id = ?", id).Scan(&content); err != nil {
				return err
			}
			fresh := newQuotes(content, b.Quotes)
			marks += len(fresh)
			if !keep {
				continue
			}
			if err := importBook(ctx, tx, id, content, fresh, b, now); err != nil {
				return err
			}
		}
		return nil
	})
	return added, marks, err
}

func bookKey(title, author string) string { return strings.ToLower(title + "\n" + author) }

// keptBooks are the books in the memory, by title and author.
func keptBooks(ctx context.Context, tx *sql.Tx) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT id, title, author FROM memory WHERE url = '' AND item_id = 0 ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	known := map[string]int64{}
	for rows.Next() {
		var id int64
		var title, author string
		if err := rows.Scan(&id, &title, &author); err != nil {
			return nil, err
		}
		known[bookKey(title, author)] = id
	}
	return known, rows.Err()
}

// quoteLine is a highlight as a paragraph of its book's text.
func quoteLine(text string) string {
	return "<p>" + html.EscapeString(strings.Join(strings.Fields(text), " ")) + "</p>"
}

// newQuotes are those not among the paragraphs of a book, each once. One the person took the mark from is still a
// paragraph, and does not come back.
func newQuotes(content string, quotes []readlater.Quote) []readlater.Quote {
	known := map[string]bool{quoteLine(""): true}
	for _, l := range strings.Split(content, "\n") {
		known[l] = true
	}
	var fresh []readlater.Quote
	for _, q := range quotes {
		if l := quoteLine(q.Text); !known[l] {
			known[l] = true
			fresh = append(fresh, q)
		}
	}
	return fresh
}

func importBook(ctx context.Context, tx *sql.Tx, id int64, content string, fresh []readlater.Quote, b ImportedBook, now time.Time) error {
	if id == 0 {
		category, err := CleanCategory(b.Category)
		if err != nil {
			return err
		}
		// It is kept from the day of its last highlight, so that old books do not come before this week's articles.
		var last time.Time
		for _, q := range fresh {
			if q.At.After(last) {
				last = q.At
			}
		}
		if last.IsZero() || last.After(now) {
			last = now
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO memory (url, title, author, source, published, content, text, category,
			kept_at, imported_at) VALUES ('', ?, ?, ?, 0, '', '', ?, ?, ?)`, b.Title, b.Author, b.Source, category, last.Unix(), now.Unix())
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
	}
	if len(fresh) > 0 {
		var lines []string
		if content != "" {
			lines = append(lines, content)
		}
		for _, q := range fresh {
			lines = append(lines, quoteLine(q.Text))
		}
		var text string
		if err := tx.QueryRowContext(ctx, "SELECT text FROM memory WHERE id = ?", id).Scan(&text); err != nil {
			return err
		}
		for _, q := range fresh {
			text += " " + q.Text
		}
		if err := retextKept(ctx, tx, id, strings.Join(lines, "\n"), text); err != nil {
			return err
		}
	}
	if b.Note != "" {
		var note string
		if err := tx.QueryRowContext(ctx, "SELECT note FROM memory WHERE id = ?", id).Scan(&note); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE memory SET note = ? WHERE id = ?", addNote(note, b.Note), id); err != nil {
			return err
		}
	}
	return placeQuotes(ctx, tx, id, fresh, now)
}
