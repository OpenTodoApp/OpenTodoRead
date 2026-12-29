package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// WidgetPrefix starts the key of a phone's widget, which opens today's five and nothing else.
const WidgetPrefix = "otw_"

// WidgetKey makes the key of the widget on the phone signed in with this session, in place of the one it had. It ends
// with the session: signing out, wherever from, is enough.
func (s *Store) WidgetKey(ctx context.Context, session []byte, now time.Time) (string, error) {
	key := WidgetPrefix + Secret()
	_, err := s.db.ExecContext(ctx, `INSERT INTO widget_keys (session, hash, made_at) VALUES (?, ?, ?)
		ON CONFLICT (session) DO UPDATE SET hash = excluded.hash, made_at = excluded.made_at`, session, hash(key), now.Unix())
	return key, err
}

// UseWidgetKey checks a widget's key; ErrNotFound when it opens nothing. It does not count as using the session, which
// so ends by itself on a phone whose app is never opened.
func (s *Store) UseWidgetKey(ctx context.Context, key string, now time.Time) error {
	if !strings.HasPrefix(key, WidgetPrefix) {
		return ErrNotFound
	}
	var one int
	err := s.rd.QueryRowContext(ctx, `SELECT 1 FROM widget_keys k JOIN sessions s ON s.hash = k.session
		WHERE k.hash = ? AND s.used_at >= ?`, hash(key), now.Add(-SessionLasts).Unix()).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// EndWidgetKey ends a widget's key.
func (s *Store) EndWidgetKey(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM widget_keys WHERE hash = ?", hash(key))
	return err
}
