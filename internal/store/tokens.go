package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// TokenPrefix starts every token, so that one pasted by mistake is easy to recognise and to search for.
const TokenPrefix = "otr_"

// Token is a named key for scripts, the CLI and agents. Its secret is shown once, when it is made.
type Token struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	Used    time.Time `json:"used,omitzero"`
}

// AddToken makes a token for userID and returns its secret.
func (s *Store) AddToken(ctx context.Context, userID, name string, now time.Time) (Token, string, error) {
	secret := TokenPrefix + Secret()
	t := Token{ID: Secret()[:16], Name: name, Created: now}
	_, err := s.db.ExecContext(ctx, "INSERT INTO tokens (id, hash, user_id, name, created_at) VALUES (?, ?, ?, ?, ?)",
		t.ID, hash(secret), userID, name, now.Unix())
	return t, secret, err
}

// Tokens lists a person's tokens, newest first.
func (s *Store) Tokens(ctx context.Context, userID string) ([]Token, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, name, created_at, used_at FROM tokens WHERE user_id = ? ORDER BY created_at DESC, rowid DESC", userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Token
	for rows.Next() {
		var t Token
		var created, used int64
		if err := rows.Scan(&t.ID, &t.Name, &created, &used); err != nil {
			return nil, err
		}
		t.Created = time.Unix(created, 0).UTC()
		if used > 0 {
			t.Used = time.Unix(used, 0).UTC()
		}
		all = append(all, t)
	}
	return all, rows.Err()
}

// DeleteToken removes one of a person's tokens.
func (s *Store) DeleteToken(ctx context.Context, userID, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tokens WHERE user_id = ? AND id = ?", userID, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TokenUser is the person a token's secret belongs to.
func (s *Store) TokenUser(ctx context.Context, secret string, now time.Time) (*User, error) {
	if !strings.HasPrefix(secret, TokenPrefix) {
		return nil, ErrNotFound
	}
	h := hash(secret)
	var used int64
	var userID string
	err := s.rd.QueryRowContext(ctx, "SELECT user_id, used_at FROM tokens WHERE hash = ?", h).Scan(&userID, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u, err := scanUser(s.rd.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE id = ?", userID))
	if err != nil {
		return nil, err
	}
	if now.Sub(time.Unix(used, 0)) > time.Hour {
		if _, err := s.db.ExecContext(ctx, "UPDATE tokens SET used_at = ? WHERE hash = ?", now.Unix(), h); err != nil {
			return nil, err
		}
	}
	return u, nil
}
