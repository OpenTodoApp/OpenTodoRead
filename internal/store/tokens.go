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

// AddToken makes a token and returns its secret.
func (s *Store) AddToken(ctx context.Context, name string, now time.Time) (Token, string, error) {
	secret := TokenPrefix + Secret()
	t := Token{ID: Secret()[:16], Name: name, Created: now}
	_, err := s.db.ExecContext(ctx, "INSERT INTO tokens (id, hash, name, created_at) VALUES (?, ?, ?, ?)",
		t.ID, hash(secret), name, now.Unix())
	return t, secret, err
}

// Tokens lists the tokens, newest first.
func (s *Store) Tokens(ctx context.Context) ([]Token, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, name, created_at, used_at FROM tokens ORDER BY created_at DESC, rowid DESC")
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

// DeleteToken removes a token.
func (s *Store) DeleteToken(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM tokens WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// UseToken checks a token's secret and notes that it was used. ErrNotFound when there is no such token.
func (s *Store) UseToken(ctx context.Context, secret string, now time.Time) error {
	if !strings.HasPrefix(secret, TokenPrefix) {
		return ErrNotFound
	}
	h := hash(secret)
	var used int64
	err := s.rd.QueryRowContext(ctx, "SELECT used_at FROM tokens WHERE hash = ?", h).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err == nil && now.Sub(time.Unix(used, 0)) > time.Hour {
		_, err = s.db.ExecContext(ctx, "UPDATE tokens SET used_at = ? WHERE hash = ?", now.Unix(), h)
	}
	return err
}
