package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// User is a person with an account.
type User struct {
	ID, Email, Name, Role string
	CreatedAt             time.Time
	// DemoUntil is when a demo visitor goes, or zero for an ordinary account.
	DemoUntil time.Time
}

// Owner says whether u runs this server.
func (u *User) Owner() bool { return u.Role == "owner" }

// SessionLasts is how long a sign-in lasts without being used.
const SessionLasts = 90 * 24 * time.Hour

// ErrTaken says that the email address already has an account.
var ErrTaken = errors.New("taken")

// NewID is a random identifier for a row.
func NewID() string { return Secret()[:22] }

// Secret is 32 random bytes, as URL-safe text.
func Secret() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails (crypto/rand)
	return base64.RawURLEncoding.EncodeToString(b)
}

func hash(secret string) []byte { h := sha256.Sum256([]byte(secret)); return h[:] }

// argon2id parameters: OWASP's minimum, about 30 ms here.
const (
	argonTime    = 2
	argonMemory  = 19 * 1024
	argonThreads = 1
	argonLen     = 32
)

// HashPassword encodes a password as $argon2id$v=19$m=…,t=…,p=…$salt$key.
func HashPassword(password string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonLen)
	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s", argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

// CheckPassword says whether password is the one encoded.
func CheckPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	key, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(key) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, t, m, p, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1
}

// dummy is checked against when there is no such user, so that the answer takes as long.
var dummy = HashPassword("not a password")

const userColumns = "id, email, name, role, created_at, demo_until"

func scanUser(row interface{ Scan(...any) error }) (*User, error) {
	var u User
	var created, demo int64
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &created, &demo)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.CreatedAt = time.Unix(created, 0)
	if demo > 0 {
		u.DemoUntil = time.Unix(demo, 0)
	}
	return &u, nil
}

// HasUsers says whether anyone has an account (the server is set up).
func (s *Store) HasUsers(ctx context.Context) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE demo_until = 0").Scan(&n)
	return n > 0, err
}

// CreateUser adds an account. password may be empty only for a demo visitor (demoUntil not zero).
func (s *Store) CreateUser(ctx context.Context, email, name, password, role string, now, demoUntil time.Time) (*User, error) {
	encoded := ""
	if password != "" {
		encoded = HashPassword(password)
	}
	var demo int64
	if !demoUntil.IsZero() {
		demo = demoUntil.Unix()
	}
	u := &User{ID: NewID(), Email: strings.TrimSpace(email), Name: strings.TrimSpace(name), Role: role, CreatedAt: now, DemoUntil: demoUntil}
	_, err := s.db.ExecContext(ctx, "INSERT INTO users (id, email, name, password, role, created_at, demo_until) VALUES (?, ?, ?, ?, ?, ?, ?)",
		u.ID, u.Email, u.Name, encoded, role, now.Unix(), demo)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return nil, ErrTaken
	}
	return u, err
}

// SetupOwner creates the first account, only while there is none.
func (s *Store) SetupOwner(ctx context.Context, email, name, password string, now time.Time) (*User, error) {
	var u *User
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE demo_until = 0").Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrTaken
		}
		u = &User{ID: NewID(), Email: strings.TrimSpace(email), Name: strings.TrimSpace(name), Role: "owner", CreatedAt: now}
		_, err := tx.ExecContext(ctx, "INSERT INTO users (id, email, name, password, role, created_at) VALUES (?, ?, ?, ?, 'owner', ?)",
			u.ID, u.Email, u.Name, HashPassword(password), now.Unix())
		return err
	})
	return u, err
}

// SignIn checks an email address and password. ErrNotFound for either being wrong.
func (s *Store) SignIn(ctx context.Context, email, password string) (*User, error) {
	var encoded string
	err := s.db.QueryRowContext(ctx, "SELECT password FROM users WHERE email = ?", strings.TrimSpace(email)).Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		CheckPassword(dummy, password)
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if encoded == "" || !CheckPassword(encoded, password) {
		return nil, ErrNotFound
	}
	return scanUser(s.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE email = ?", strings.TrimSpace(email)))
}

// SetPassword changes a password and ends every other sign-in of that person.
func (s *Store) SetPassword(ctx context.Context, userID, password string, keep []byte) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE users SET password = ? WHERE id = ?", HashPassword(password), userID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ? AND hash != ?", userID, keep)
		return err
	})
}

// CheckUserPassword says whether password is the user's.
func (s *Store) CheckUserPassword(ctx context.Context, userID, password string) (bool, error) {
	var encoded string
	if err := s.db.QueryRowContext(ctx, "SELECT password FROM users WHERE id = ?", userID).Scan(&encoded); err != nil {
		return false, err
	}
	return encoded != "" && CheckPassword(encoded, password), nil
}

// Users lists the accounts, oldest first, without demo visitors.
func (s *Store) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+userColumns+" FROM users WHERE demo_until = 0 ORDER BY created_at, email")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *u)
	}
	return all, rows.Err()
}

// DeleteUser removes an account and everything that is only theirs. The owner cannot be removed.
func (s *Store) DeleteUser(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id = ? AND role != 'owner'", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := s.otdTokens.Delete(id); err != nil { // the link went with the account
		return err
	}
	return s.mailPasswords.Delete(id) // and so did the mailbox
}

// StartSession signs a user in on a device and returns the cookie's secret.
func (s *Store) StartSession(ctx context.Context, userID, device string, now time.Time) (string, error) {
	secret := Secret()
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions (hash, user_id, device, created_at, used_at) VALUES (?, ?, ?, ?, ?)",
		hash(secret), userID, device, now.Unix(), now.Unix())
	return secret, err
}

// Session finds who a cookie's secret signs in, and notes that it was used.
func (s *Store) Session(ctx context.Context, secret string, now time.Time) (*User, []byte, error) {
	h := hash(secret)
	var used int64
	u, err := scanUser(s.db.QueryRowContext(ctx, "SELECT u.id, u.email, u.name, u.role, u.created_at, u.demo_until FROM sessions s JOIN users u ON u.id = s.user_id WHERE s.hash = ?", h))
	if err != nil {
		return nil, nil, err
	}
	if err := s.db.QueryRowContext(ctx, "SELECT used_at FROM sessions WHERE hash = ?", h).Scan(&used); err != nil {
		return nil, nil, err
	}
	if now.Sub(time.Unix(used, 0)) > SessionLasts || (!u.DemoUntil.IsZero() && now.After(u.DemoUntil)) {
		_, _ = s.db.ExecContext(ctx, "DELETE FROM sessions WHERE hash = ?", h)
		return nil, nil, ErrNotFound
	}
	if now.Sub(time.Unix(used, 0)) > time.Hour { // one write an hour is enough to know it is in use
		if _, err := s.db.ExecContext(ctx, "UPDATE sessions SET used_at = ? WHERE hash = ?", now.Unix(), h); err != nil {
			return nil, nil, err
		}
	}
	return u, h, nil
}

// EndSession signs a device out.
func (s *Store) EndSession(ctx context.Context, h []byte) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE hash = ?", h)
	return err
}

// CreateInvite makes a link's secret that lets one person make an account until until.
func (s *Store) CreateInvite(ctx context.Context, by string, now, until time.Time) (string, error) {
	secret := Secret()
	_, err := s.db.ExecContext(ctx, "INSERT INTO invites (hash, made_by, created_at, until) VALUES (?, ?, ?, ?)", hash(secret), by, now.Unix(), until.Unix())
	return secret, err
}

// Invite says whether an invite's secret is still good.
func (s *Store) Invite(ctx context.Context, secret string, now time.Time) error {
	var until int64
	err := s.db.QueryRowContext(ctx, "SELECT until FROM invites WHERE hash = ?", hash(secret)).Scan(&until)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && now.Unix() > until) {
		return ErrNotFound
	}
	return err
}

// Join uses an invite once to make a member's account.
func (s *Store) Join(ctx context.Context, secret, email, name, password string, now time.Time) (*User, error) {
	var u *User
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM invites WHERE hash = ? AND until >= ?", hash(secret), now.Unix())
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		u = &User{ID: NewID(), Email: strings.TrimSpace(email), Name: strings.TrimSpace(name), Role: "member", CreatedAt: now}
		_, err = tx.ExecContext(ctx, "INSERT INTO users (id, email, name, password, role, created_at) VALUES (?, ?, ?, ?, 'member', ?)",
			u.ID, u.Email, u.Name, HashPassword(password), now.Unix())
		if err != nil && strings.Contains(err.Error(), "UNIQUE") {
			return ErrTaken
		}
		return err
	})
	return u, err
}

// RemoveExpired deletes demo visitors whose time is up, expired invites and sessions, and sources nobody follows.
func (s *Store) RemoveExpired(ctx context.Context, now time.Time) error {
	for _, q := range []string{
		"DELETE FROM users WHERE demo_until > 0 AND demo_until < ?",
		"DELETE FROM invites WHERE until < ?",
		fmt.Sprintf("DELETE FROM sessions WHERE used_at < ? - %d", int64(SessionLasts/time.Second)),
	} {
		if _, err := s.db.ExecContext(ctx, q, now.Unix()); err != nil {
			return err
		}
	}
	// A source no one follows any more goes with its articles, except those someone chose: the source stays, unfetched,
	// as long as one of them does.
	// #nosec G202 -- chosen is fixed SQL with a fixed column name
	_, err := s.db.ExecContext(ctx, `DELETE FROM items WHERE source_id IN (SELECT id FROM sources WHERE id NOT IN
		(SELECT source_id FROM subscriptions)) AND NOT `+chosen("items.id"))
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM sources WHERE id NOT IN (SELECT source_id FROM subscriptions)
		AND NOT EXISTS (SELECT 1 FROM items WHERE items.source_id = sources.id)`)
	return err
}
