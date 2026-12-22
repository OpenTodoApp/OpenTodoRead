package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// OTDLink is the person's own OpenTodo: where it is, the token Read uses there, and what the person chose.
type OTDLink struct {
	URL, Token, Account string
	// Choices is JSON, read by the server.
	Choices   string
	CreatedAt time.Time
	CheckedAt time.Time
	Problem   string
}

// otdToken is the OpenTodo token in its secrets file.
const otdToken = "token"

// OTDLink reads the link, or ErrNotFound.
func (s *Store) OTDLink(ctx context.Context) (*OTDLink, error) {
	var l OTDLink
	var created, checked int64
	err := s.rd.QueryRowContext(ctx, `SELECT url, token, account, choices, created_at, checked_at, problem FROM otd_link`).
		Scan(&l.URL, &l.Token, &l.Account, &l.Choices, &created, &checked, &l.Problem)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	l.CreatedAt, l.CheckedAt = time.Unix(created, 0), unixOrZero(checked)
	// The token is kept in the secrets file, not in the database; a token still in the database was not moved yet.
	if token, err := s.otdTokens.Get(otdToken); err != nil {
		return nil, err
	} else if token != "" {
		l.Token = token
	}
	return &l, nil
}

// SetOTDLink saves a link. A link to another address or account starts again: what was sent before is forgotten. The
// token goes to the secrets file, before the link is saved.
func (s *Store) SetOTDLink(ctx context.Context, l OTDLink) error {
	if err := s.otdTokens.Set(otdToken, l.Token); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var url, account string
	err = tx.QueryRowContext(ctx, "SELECT url, account FROM otd_link").Scan(&url, &account)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	case url != l.URL || account != l.Account:
		if _, err := tx.ExecContext(ctx, "DELETE FROM otd_tasks"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO otd_link (url, token, account, choices, created_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET url = excluded.url, token = excluded.token,
		account = excluded.account, choices = excluded.choices, problem = '',
		created_at = CASE WHEN otd_link.url = excluded.url THEN otd_link.created_at ELSE excluded.created_at END`,
		l.URL, "", l.Account, l.Choices, l.CreatedAt.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// SetOTDChoices changes only what the person chose.
func (s *Store) SetOTDChoices(ctx context.Context, choices string) error {
	r, err := s.db.ExecContext(ctx, "UPDATE otd_link SET choices = ?", choices)
	return one(r, err)
}

// DeleteOTDLink unlinks, and forgets what was sent. The tasks stay in OpenTodo.
func (s *Store) DeleteOTDLink(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM otd_tasks"); err != nil {
		return err
	}
	r, err := s.db.ExecContext(ctx, "DELETE FROM otd_link")
	if err := one(r, err); err != nil {
		return err
	}
	return s.otdTokens.Delete(otdToken)
}

// OTDChecked notes a pass, and what went wrong in it ("" when nothing did).
func (s *Store) OTDChecked(ctx context.Context, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE otd_link SET checked_at = ?, problem = ?", at.Unix(), problem)
	return err
}

// OTDArticle is an article to send, or one sent: what a task needs to name it.
type OTDArticle struct {
	ItemID                 int64
	Title, URL, Source     string
	LaterUntil             time.Time // zero: no date
	Read                   bool
	TaskID, Digest, Closed string
	SentAt, ClosedAt       time.Time
}

// Moments an article is sent at, as the person chose them.
const (
	MomentLater = "later"
	MomentFive  = "five"
	MomentKept  = "kept"
)

// OTDWaiting lists the unread articles that one of moments chose since the link was made and that were not sent yet,
// oldest first.
func (s *Store) OTDWaiting(ctx context.Context, moments []string, since time.Time, limit int) ([]OTDArticle, error) {
	var where []string
	var args []any
	for _, m := range moments {
		switch m {
		case MomentLater:
			where = append(where, "coalesce(st.later_at, 0) >= ?")
			args = append(args, since.Unix())
		case MomentKept:
			where = append(where, "EXISTS (SELECT 1 FROM memory m WHERE m.item_id = i.id AND m.item_id > 0 AND m.kept_at >= ? AND m.from_saved = 0)")
			args = append(args, since.Unix())
		case MomentFive:
			where = append(where, "EXISTS (SELECT 1 FROM picks p WHERE p.item_id = i.id AND p.picked_at >= ?)")
			args = append(args, since.Unix())
		}
	}
	if len(where) == 0 {
		return nil, nil
	}
	args = append(args, limit)
	return s.otdArticles(ctx, `FROM items i JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		LEFT JOIN otd_tasks t ON 0
		WHERE coalesce(st.read_at, 0) = 0 AND (`+strings.Join(where, " OR ")+`)
		AND NOT EXISTS (SELECT 1 FROM otd_tasks o WHERE o.item_id = i.id)
		ORDER BY i.id LIMIT ?`, args...)
}

// OTDArticle reads one article for sending, whether sent or not.
func (s *Store) OTDArticle(ctx context.Context, itemID int64) (*OTDArticle, error) {
	list, err := s.otdArticles(ctx, `FROM items i JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		LEFT JOIN otd_tasks t ON t.item_id = i.id
		WHERE i.id = ? AND (sub.source_id IS NOT NULL OR st.item_id IS NOT NULL)`, itemID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

// OTDSent lists the articles sent to OpenTodo; open only, or the latest passages too, newest first.
func (s *Store) OTDSent(ctx context.Context, openOnly bool, limit int) ([]OTDArticle, error) {
	cond := ""
	if openOnly {
		cond = "AND t.closed_at = 0"
	}
	return s.otdArticles(ctx, `FROM otd_tasks t JOIN items i ON i.id = t.item_id JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE 1 `+cond+` ORDER BY max(t.sent_at, t.closed_at) DESC, i.id DESC LIMIT ?`, limit)
}

func (s *Store) otdArticles(ctx context.Context, from string, args ...any) ([]OTDArticle, error) {
	// #nosec G202 -- from is a constant of this package; values are parameters
	rows, err := s.rd.QueryContext(ctx, `SELECT i.id, i.title, i.url, coalesce(nullif(sub.title, ''), s.title, ''),
		coalesce(st.later_until, 0), coalesce(st.read_at, 0) > 0, coalesce(t.task_id, ''), coalesce(t.digest, ''),
		coalesce(t.closed_by, ''), coalesce(t.sent_at, 0), coalesce(t.closed_at, 0) `+from, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []OTDArticle
	for rows.Next() {
		var a OTDArticle
		var until, sent, closed int64
		if err := rows.Scan(&a.ItemID, &a.Title, &a.URL, &a.Source, &until, &a.Read, &a.TaskID, &a.Digest, &a.Closed,
			&sent, &closed); err != nil {
			return nil, err
		}
		a.LaterUntil, a.SentAt, a.ClosedAt = unixOrZero(until), unixOrZero(sent), unixOrZero(closed)
		out = append(out, a)
	}
	return out, rows.Err()
}

// OTDSentTo notes that an article went to a task, or into a digest.
func (s *Store) OTDSentTo(ctx context.Context, itemID int64, taskID, digest string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO otd_tasks (item_id, task_id, digest, sent_at) VALUES (?, ?, ?, ?)
		ON CONFLICT DO NOTHING`, itemID, taskID, digest, now.Unix())
	return err
}

// OTDClose notes that an article's task or item is done, and on which side.
func (s *Store) OTDClose(ctx context.Context, itemID int64, by string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE otd_tasks SET closed_at = ?, closed_by = ? WHERE item_id = ?
		AND closed_at = 0`, now.Unix(), by, itemID)
	return err
}

// OTDDigestTask finds the task of a digest, if one was made.
func (s *Store) OTDDigestTask(ctx context.Context, digest string) (string, error) {
	var id string
	err := s.rd.QueryRowContext(ctx, "SELECT task_id FROM otd_tasks WHERE digest = ? LIMIT 1", digest).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// OTDDigest lists the articles of one digest, oldest first.
func (s *Store) OTDDigest(ctx context.Context, digest string) ([]OTDArticle, error) {
	return s.otdArticles(ctx, `FROM otd_tasks t JOIN items i ON i.id = t.item_id JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
		WHERE t.digest = ? ORDER BY t.sent_at, i.id`, digest)
}

// OTDCount says how many articles went to OpenTodo, and how many of them are still open.
func (s *Store) OTDCount(ctx context.Context) (all, open int, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT count(*), coalesce(sum(closed_at = 0), 0) FROM otd_tasks").Scan(&all, &open)
	return all, open, err
}

func unixOrZero(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

// one is ErrNotFound when a write changed no row.
func one(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
