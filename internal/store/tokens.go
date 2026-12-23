package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"time"
	"unicode"
)

// TokenPrefix starts every token, so that one pasted by mistake is easy to recognise and to search for.
const TokenPrefix = "otr_"

// Token is a named key for scripts, the CLI and agents. Its secret is shown once, when it is made.
type Token struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	Used    time.Time `json:"used,omitzero"`
	// App says that it is the password of another RSS app: it opens the Google Reader API and nothing else.
	App bool `json:"app,omitempty"`
}

// AddToken makes a token and returns its secret.
func (s *Store) AddToken(ctx context.Context, name string, now time.Time) (Token, string, error) {
	secret := TokenPrefix + Secret()
	t := Token{ID: Secret()[:16], Name: name, Created: now}
	_, err := s.db.ExecContext(ctx, "INSERT INTO tokens (id, hash, name, created_at) VALUES (?, ?, ?, ?)",
		t.ID, hash(secret), name, now.Unix())
	return t, secret, err
}

// appLetters are those of app passwords: digits and lower-case letters nobody takes for one another (Crockford's
// base32), because such a password may be typed on a phone.
const (
	appLetters = "0123456789abcdefghjkmnpqrstvwxyz"
	appLength  = 20
)

// AddAppPassword makes a password for another RSS app and returns it, in groups of four: 20 letters, 100 random bits,
// so its plain hash cannot be guessed back.
func (s *Store) AddAppPassword(ctx context.Context, name string, now time.Time) (Token, string, error) {
	raw := make([]byte, appLength)
	_, _ = rand.Read(raw) // never fails (crypto/rand)
	var b strings.Builder
	for i, r := range raw {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(appLetters[int(r)%len(appLetters)]) // 32 divides 256: every letter is as likely
	}
	t := Token{ID: Secret()[:16], Name: name, Created: now, App: true}
	_, err := s.db.ExecContext(ctx, "INSERT INTO tokens (id, hash, name, created_at, app) VALUES (?, ?, ?, ?, 1)",
		t.ID, hash(b.String()), name, now.Unix())
	return t, b.String(), err
}

// appPassword is an app password as it was made, however it was typed: capitals, spaces, dashes and look-alike letters do
// not matter. It is written anew from appLetters, so nothing else that was typed is ever hashed or sent back. ok is false
// when it cannot be one.
func appPassword(typed string) (password string, ok bool) {
	var b strings.Builder
	n := 0
	for _, r := range strings.NewReplacer("o", "0", "i", "1", "l", "1").Replace(strings.ToLower(typed)) {
		if r == '-' || unicode.IsSpace(r) {
			continue
		}
		at := strings.IndexRune(appLetters, r)
		if at < 0 || n == appLength {
			return "", false
		}
		if n > 0 && n%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(appLetters[at])
		n++
	}
	return b.String(), n == appLength
}

// Tokens lists the tokens, newest first.
func (s *Store) Tokens(ctx context.Context) ([]Token, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, name, created_at, used_at, app FROM tokens ORDER BY created_at DESC, rowid DESC")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Token
	for rows.Next() {
		var t Token
		var created, used int64
		if err := rows.Scan(&t.ID, &t.Name, &created, &used, &t.App); err != nil {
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

// UseToken checks a token's secret and notes that it was used. ErrNotFound when there is no such token, also when the
// secret is an app password's.
func (s *Store) UseToken(ctx context.Context, secret string, now time.Time) error {
	if !strings.HasPrefix(secret, TokenPrefix) {
		return ErrNotFound
	}
	return s.useSecret(ctx, hash(secret), false, now)
}

// UseAppPassword checks an app password, notes that it was used, and returns it as it was made, however it was typed.
// ErrNotFound when there is no such password, also when the secret is a token's.
func (s *Store) UseAppPassword(ctx context.Context, typed string, now time.Time) (string, error) {
	password, ok := appPassword(typed)
	if !ok {
		return "", ErrNotFound
	}
	return password, s.useSecret(ctx, hash(password), true, now)
}

func (s *Store) useSecret(ctx context.Context, h []byte, app bool, now time.Time) error {
	var used int64
	err := s.rd.QueryRowContext(ctx, "SELECT used_at FROM tokens WHERE hash = ? AND app = ?", h, app).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err == nil && now.Sub(time.Unix(used, 0)) > time.Hour {
		_, err = s.db.ExecContext(ctx, "UPDATE tokens SET used_at = ? WHERE hash = ?", now.Unix(), h)
	}
	return err
}
