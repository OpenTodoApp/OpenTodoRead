package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// OTDLink is a person's own OpenTodo: where it is, the token Read uses there, and what the person chose.
type OTDLink struct {
	UserID, URL, Token, Account string
	// Choices is JSON, read by the server.
	Choices   string
	CreatedAt time.Time
	CheckedAt time.Time
	Problem   string
}

// OTDLink reads a person's link, or ErrNotFound.
func (s *Store) OTDLink(ctx context.Context, userID string) (*OTDLink, error) {
	l := OTDLink{UserID: userID}
	var created, checked int64
	err := s.rd.QueryRowContext(ctx, `SELECT url, token, account, choices, created_at, checked_at, problem FROM otd_links
		WHERE user_id = ?`, userID).Scan(&l.URL, &l.Token, &l.Account, &l.Choices, &created, &checked, &l.Problem)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	l.CreatedAt, l.CheckedAt = time.Unix(created, 0), unixOrZero(checked)
	// The token is kept in the secrets file, not in the database; a token still in the database was not moved yet.
	if token, err := s.otdTokens.Get(userID); err != nil {
		return nil, err
	} else if token != "" {
		l.Token = token
	}
	return &l, nil
}

// SetOTDLink saves a link. A link to another address or account starts again: what was sent before is forgotten. The
// token goes to the secrets file, before the link is saved.
func (s *Store) SetOTDLink(ctx context.Context, l OTDLink) error {
	if err := s.otdTokens.Set(l.UserID, l.Token); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var url, account string
	err = tx.QueryRowContext(ctx, "SELECT url, account FROM otd_links WHERE user_id = ?", l.UserID).Scan(&url, &account)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return err
	case url != l.URL || account != l.Account:
		if _, err := tx.ExecContext(ctx, "DELETE FROM otd_tasks WHERE user_id = ?", l.UserID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO otd_links (user_id, url, token, account, choices, created_at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET url = excluded.url, token = excluded.token,
		account = excluded.account, choices = excluded.choices, problem = '',
		created_at = CASE WHEN otd_links.url = excluded.url THEN otd_links.created_at ELSE excluded.created_at END`,
		l.UserID, l.URL, "", l.Account, l.Choices, l.CreatedAt.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// SetOTDChoices changes only what the person chose.
func (s *Store) SetOTDChoices(ctx context.Context, userID, choices string) error {
	r, err := s.db.ExecContext(ctx, "UPDATE otd_links SET choices = ? WHERE user_id = ?", choices, userID)
	return one(r, err)
}

// DeleteOTDLink unlinks, and forgets what was sent. The tasks stay in OpenTodo.
func (s *Store) DeleteOTDLink(ctx context.Context, userID string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM otd_tasks WHERE user_id = ?", userID); err != nil {
		return err
	}
	r, err := s.db.ExecContext(ctx, "DELETE FROM otd_links WHERE user_id = ?", userID)
	if err := one(r, err); err != nil {
		return err
	}
	return s.otdTokens.Delete(userID)
}

// OTDChecked notes a pass, and what went wrong in it ("" when nothing did).
func (s *Store) OTDChecked(ctx context.Context, userID string, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE otd_links SET checked_at = ?, problem = ? WHERE user_id = ?", at.Unix(), problem, userID)
	return err
}

// OTDLinked lists who has linked an OpenTodo.
func (s *Store) OTDLinked(ctx context.Context) ([]string, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT user_id FROM otd_links ORDER BY user_id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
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
func (s *Store) OTDWaiting(ctx context.Context, userID string, moments []string, since time.Time, limit int) ([]OTDArticle, error) {
	var where []string
	args := []any{userID, userID}
	for _, m := range moments {
		switch m {
		case MomentLater:
			where = append(where, "coalesce(st.later_at, 0) >= ?")
			args = append(args, since.Unix())
		case MomentKept:
			where = append(where, "EXISTS (SELECT 1 FROM memory m WHERE m.user_id = ? AND m.item_id = i.id AND m.kept_at >= ?)")
			args = append(args, userID, since.Unix())
		case MomentFive:
			where = append(where, "EXISTS (SELECT 1 FROM picks p WHERE p.user_id = ? AND p.item_id = i.id AND p.picked_at >= ?)")
			args = append(args, userID, since.Unix())
		}
	}
	if len(where) == 0 {
		return nil, nil
	}
	args = append(args, userID, limit)
	return s.otdArticles(ctx, `FROM items i JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = ?
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN otd_tasks t ON 0
		WHERE coalesce(st.read_at, 0) = 0 AND (`+strings.Join(where, " OR ")+`)
		AND NOT EXISTS (SELECT 1 FROM otd_tasks o WHERE o.user_id = ? AND o.item_id = i.id)
		ORDER BY i.id LIMIT ?`, args...)
}

// OTDArticle reads one article for sending, whether sent or not.
func (s *Store) OTDArticle(ctx context.Context, userID string, itemID int64) (*OTDArticle, error) {
	list, err := s.otdArticles(ctx, `FROM items i JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = ?
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN otd_tasks t ON t.item_id = i.id AND t.user_id = ?
		WHERE i.id = ? AND (sub.user_id IS NOT NULL OR st.user_id IS NOT NULL)`, userID, userID, userID, itemID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return &list[0], nil
}

// OTDSent lists the articles sent to OpenTodo; open only, or the latest passages too, newest first.
func (s *Store) OTDSent(ctx context.Context, userID string, openOnly bool, limit int) ([]OTDArticle, error) {
	cond := ""
	if openOnly {
		cond = "AND t.closed_at = 0"
	}
	return s.otdArticles(ctx, `FROM otd_tasks t JOIN items i ON i.id = t.item_id JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = t.user_id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = t.user_id
		WHERE t.user_id = ? `+cond+` ORDER BY max(t.sent_at, t.closed_at) DESC, i.id DESC LIMIT ?`, userID, limit)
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
func (s *Store) OTDSentTo(ctx context.Context, userID string, itemID int64, taskID, digest string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO otd_tasks (user_id, item_id, task_id, digest, sent_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING`, userID, itemID, taskID, digest, now.Unix())
	return err
}

// OTDClose notes that an article's task or item is done, and on which side.
func (s *Store) OTDClose(ctx context.Context, userID string, itemID int64, by string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE otd_tasks SET closed_at = ?, closed_by = ? WHERE user_id = ? AND item_id = ?
		AND closed_at = 0`, now.Unix(), by, userID, itemID)
	return err
}

// OTDDigestTask finds the task of a digest, if one was made.
func (s *Store) OTDDigestTask(ctx context.Context, userID, digest string) (string, error) {
	var id string
	err := s.rd.QueryRowContext(ctx, "SELECT task_id FROM otd_tasks WHERE user_id = ? AND digest = ? LIMIT 1", userID, digest).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// OTDDigest lists the articles of one digest, oldest first.
func (s *Store) OTDDigest(ctx context.Context, userID, digest string) ([]OTDArticle, error) {
	return s.otdArticles(ctx, `FROM otd_tasks t JOIN items i ON i.id = t.item_id JOIN sources s ON s.id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = t.user_id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = t.user_id
		WHERE t.user_id = ? AND t.digest = ? ORDER BY t.sent_at, i.id`, userID, digest)
}

// OTDCount says how many articles went to OpenTodo, and how many of them are still open.
func (s *Store) OTDCount(ctx context.Context, userID string) (all, open int, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT count(*), coalesce(sum(closed_at = 0), 0) FROM otd_tasks WHERE user_id = ?", userID).Scan(&all, &open)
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
