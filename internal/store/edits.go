package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/diff"
)

// An article is edited after it came out: its feed brings other words for it, or its page has others when it is looked
// at again. What it said before is kept (item_edits), so that the person can see what changed (OpenSpec: reading, "What
// changed in an article"). The text of a feed is never compared with that of a page.

const (
	// keepEdits is how many old versions of an article are kept: the first, and the last ones.
	keepEdits = 10
	// editText is the most characters kept of an old version, and compared.
	editText = 200_000
	// lookAfter is when a page is looked at again, once, after it was read: most corrections come within a day.
	lookAfter = 24 * time.Hour
	// lookNow in item_pages.look_at is for an article whose feed changed: its page is looked at again at the next pass.
	lookNow = 1
)

// Edit is an old version of an article: what it said from Since until Until.
type Edit struct {
	ID           int64
	Title, Text  string
	Since, Until time.Time
}

// EditText is the text of an article as its versions are kept and compared, one paragraph a line.
func EditText(safe string) string { return content.Text(safe, editText) }

// isEdit says whether an article that said was and says now was edited. One whose feed began to give it whole, or
// stopped, was not.
func isEdit(was, now string) bool {
	if was == "" || now == "" || diff.Same(was, now) {
		return false
	}
	long, short := utf8.RuneCountInString(was), utf8.RuneCountInString(now)
	return content.Cut(was) == content.Cut(now) || max(long, short) < 2*min(long, short)
}

// retitled says whether a title was changed for another.
func retitled(was, now string) bool {
	return was != "" && now != "" && strings.Join(strings.Fields(was), " ") != strings.Join(strings.Fields(now), " ")
}

// noteEdit keeps what an article said before now: its title and its text, the page's or the feed's. One that is again
// what it was once goes back to being that version. An article is not edited when only its cut changed (isEdit).
func noteEdit(ctx context.Context, tx *sql.Tx, id int64, page bool, title, was, newTitle, text string, now time.Time) error {
	if !retitled(title, newTitle) && !isEdit(was, text) {
		return nil
	}
	old, err := editsOf(ctx, tx, id, page)
	if err != nil {
		return err
	}
	for _, e := range old {
		if !retitled(e.Title, newTitle) && diff.Same(e.Text, text) {
			_, err := tx.ExecContext(ctx, "DELETE FROM item_edits WHERE item_id = ? AND page = ? AND id >= ?", id, page, e.ID)
			return err
		}
	}
	if len(old) >= keepEdits {
		if _, err := tx.ExecContext(ctx, "DELETE FROM item_edits WHERE id = ?", old[1].ID); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO item_edits (item_id, page, title, text, since, until)
		SELECT ?1, ?2, ?3, ?4, coalesce((SELECT max(until) FROM item_edits WHERE item_id = ?1 AND page = ?2), published), ?5 FROM items WHERE id = ?1`,
		id, page, title, was, now.Unix())
	return err
}

type queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func editsOf(ctx context.Context, db queryer, id int64, page bool) (all []Edit, err error) {
	rows, err := db.QueryContext(ctx, "SELECT id, title, text, since, until FROM item_edits WHERE item_id = ? AND page = ? ORDER BY id", id, page)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var e Edit
		var since, until int64
		if err := rows.Scan(&e.ID, &e.Title, &e.Text, &since, &until); err != nil {
			return nil, err
		}
		e.Since, e.Until = time.Unix(since, 0), time.Unix(until, 0)
		all = append(all, e)
	}
	return all, rows.Err()
}

// Edits are the old versions of an article, the first one first: of its page's text when that is what is read, or of its
// feed's.
func (s *Store) Edits(ctx context.Context, it *Item) ([]Edit, error) {
	return editsOf(ctx, s.rd, it.ID, it.FromPage)
}

// feedEdited follows an edit of the feed of article id, which said title and was and says it now. When the person reads
// it from its page, that is looked at again.
func feedEdited(ctx context.Context, tx *sql.Tx, id int64, title, was string, it NewItem, now time.Time) error {
	before, after := EditText(was), EditText(it.Content)
	var page string
	var said bool
	err := tx.QueryRowContext(ctx, "SELECT content, said FROM item_pages WHERE item_id = ?", id).Scan(&page, &said)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if said { // what is said in an episode does not change with its notes
		return nil
	}
	if page == "" {
		return noteEdit(ctx, tx, id, false, title, before, it.Title, after, now)
	}
	text := EditText(page)
	if err := noteEdit(ctx, tx, id, true, title, text, it.Title, text, now); err != nil {
		return err
	}
	if !retitled(title, it.Title) && diff.Same(before, after) {
		return nil
	}
	_, err = tx.ExecContext(ctx, "UPDATE item_pages SET look_at = ? WHERE item_id = ?", lookNow, id)
	return err
}

// LookLater has the page of an article, just read, looked at again when it is due, if the person chose the article by
// then.
func (s *Store) LookLater(ctx context.Context, id int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE item_pages SET look_at = ? WHERE item_id = ? AND content != ''", now.Add(lookAfter).Unix(), id)
	return err
}

// Looked notes that the page of an article was looked at again: not a second time, unless its feed changes.
func (s *Store) Looked(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE item_pages SET look_at = 0 WHERE item_id = ?", id)
	return err
}

// PagesToLookAt lists the articles whose page is to be looked at again: those whose feed changed, and those read a day
// ago or more that the person opened, kept or put off.
func (s *Store) PagesToLookAt(ctx context.Context, now time.Time, limit int) (all []int64, err error) {
	// #nosec G202 -- chosen is fixed SQL with a fixed column name; the values are parameters
	err = s.each(ctx, func(scan func(...any) error) error {
		var id int64
		err := scan(&id)
		all = append(all, id)
		return err
	}, `SELECT p.item_id FROM item_pages p JOIN items i ON i.id = p.item_id LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE p.look_at > 0 AND p.look_at <= ? AND p.content != '' AND p.said = 0 AND coalesce(sub.pages, '') != 'never'
		AND (p.look_at = ? OR `+chosen("p.item_id")+`) ORDER BY p.look_at LIMIT ?`, now.Unix(), lookNow, limit)
	return all, err
}

// RenewPage gives an article the text its page has now, and keeps the old one when its words are others. Where the
// person stopped reading stays. It says whether anything changed.
func (s *Store) RenewPage(ctx context.Context, id int64, safe, text string, now time.Time) (changed bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var was, title string
		err := tx.QueryRowContext(ctx, `SELECT p.content, i.title FROM item_pages p JOIN items i ON i.id = p.item_id
			WHERE p.item_id = ? AND p.content != '' AND p.said = 0`, id).Scan(&was, &title)
		if errors.Is(err, sql.ErrNoRows) { // the person went back to the feed's meanwhile
			return nil
		} else if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE item_pages SET look_at = 0 WHERE item_id = ?", id); err != nil {
			return err
		}
		before, after := EditText(was), EditText(safe)
		if diff.Same(before, after) {
			return nil
		}
		changed = true
		if err := noteEdit(ctx, tx, id, true, title, before, title, after, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE item_pages SET content = ?, text = ?, tried_at = ? WHERE item_id = ?", safe, text, now.Unix(), id); err != nil {
			return err
		}
		return textChanged(ctx, tx, id, safe, text)
	})
	return changed, err
}
