package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// Owner is the person this server belongs to. There is one, or none before the server is set up.
type Owner struct {
	// ID tells this server's owner from another server's, to a service both talk to.
	ID, Email, Name string
}

// SessionLasts is how long a sign-in lasts without being used.
const SessionLasts = 90 * 24 * time.Hour

// ErrTaken says that the server already has its owner.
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
	if err1 != nil || err2 != nil || len(key) != argonLen {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, t, m, p, argonLen)
	return subtle.ConstantTimeCompare(got, key) == 1
}

// dummy is checked against when the address is wrong, so that the answer takes as long.
var dummy = HashPassword("not a password")

// Owner reads who the server belongs to, or ErrNotFound before it is set up.
func (s *Store) Owner(ctx context.Context) (*Owner, error) {
	var o Owner
	err := s.rd.QueryRowContext(ctx, "SELECT id, email, name FROM owner").Scan(&o.ID, &o.Email, &o.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &o, err
}

// HasOwner says whether the server is set up.
func (s *Store) HasOwner(ctx context.Context) (bool, error) {
	_, err := s.Owner(ctx)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// SetOwner makes the server's one account, only while there is none. Without a password nobody can sign in to it: the
// public demo's is so.
func (s *Store) SetOwner(ctx context.Context, email, name, password string, now time.Time) (*Owner, error) {
	encoded := ""
	if password != "" {
		encoded = HashPassword(password)
	}
	o := &Owner{ID: NewID(), Email: strings.TrimSpace(email), Name: strings.TrimSpace(name)}
	err := one(s.db.ExecContext(ctx, `INSERT INTO owner (id, email, name, password, created_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO NOTHING`, o.ID, o.Email, o.Name, encoded, now.Unix()))
	if errors.Is(err, ErrNotFound) {
		return nil, ErrTaken
	}
	return o, err
}

// SignIn checks the owner's email address, in any case, and password. ErrNotFound for either being wrong.
func (s *Store) SignIn(ctx context.Context, email, password string) (*Owner, error) {
	var encoded string
	err := s.rd.QueryRowContext(ctx, "SELECT password FROM owner WHERE email = ?", strings.TrimSpace(email)).Scan(&encoded)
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
	return s.Owner(ctx)
}

// SetName changes the owner's name.
func (s *Store) SetName(ctx context.Context, name string) error {
	return one(s.db.ExecContext(ctx, "UPDATE owner SET name = ?", name))
}

// SetEmail changes the address the owner signs in with. Every sign-in stays.
func (s *Store) SetEmail(ctx context.Context, email string) error {
	return one(s.db.ExecContext(ctx, "UPDATE owner SET email = ?", email))
}

// SetPassword changes the password and ends every sign-in but the one to keep; nil keeps none.
func (s *Store) SetPassword(ctx context.Context, password string, keep []byte) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE owner SET password = ?", HashPassword(password)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE hash IS NOT ?", keep)
		return err
	})
}

// Identity is who the owner is to their OpenID Connect provider: the issuer and the subject say it, and Label, an
// address or a name, only shows it.
type Identity struct {
	Issuer  string `json:"issuer"`
	Subject string `json:"subject"`
	Label   string `json:"label"`
}

const identitySetting = "identity"

// Identity is the one connected to the owner, or ErrNotFound.
func (s *Store) Identity(ctx context.Context) (*Identity, error) {
	kept, err := s.Setting(ctx, identitySetting)
	if err != nil {
		return nil, err
	}
	var id Identity
	return &id, json.Unmarshal(kept, &id)
}

// SetIdentity connects an identity to the owner, as long as the session that asked for it is still signed in: a new
// password, or disconnecting, may have ended it meanwhile. ErrNotFound when it is not.
func (s *Store) SetIdentity(ctx context.Context, id Identity, session []byte) error {
	kept, err := json.Marshal(id)
	if err != nil {
		return err
	}
	return one(s.db.ExecContext(ctx, `INSERT INTO settings (name, value) SELECT ?, ? WHERE EXISTS (SELECT 1 FROM sessions WHERE hash = ?)
		ON CONFLICT (name) DO UPDATE SET value = excluded.value`, identitySetting, kept, session))
}

// ForgetIdentity disconnects the owner's identity and ends every sign-in but the one to keep.
func (s *Store) ForgetIdentity(ctx context.Context, keep []byte) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM settings WHERE name = ?", identitySetting); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE hash IS NOT ?", keep)
		return err
	})
}

// PasswordIs says whether password is the owner's.
func (s *Store) PasswordIs(ctx context.Context, password string) (bool, error) {
	var encoded string
	if err := s.rd.QueryRowContext(ctx, "SELECT password FROM owner").Scan(&encoded); err != nil {
		return false, err
	}
	return encoded != "" && CheckPassword(encoded, password), nil
}

// StartSession signs a device in and returns the cookie's secret.
func (s *Store) StartSession(ctx context.Context, device string, now time.Time) (string, error) {
	secret := Secret()
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions (hash, device, created_at, used_at) VALUES (?, ?, ?, ?)",
		hash(secret), device, now.Unix(), now.Unix())
	return secret, err
}

// Session finds the sign-in of a cookie's secret, notes that it was used, and returns its hash. ErrNotFound when
// there is none or it was not used for too long.
func (s *Store) Session(ctx context.Context, secret string, now time.Time) ([]byte, error) {
	h := hash(secret)
	var used int64
	err := s.rd.QueryRowContext(ctx, "SELECT used_at FROM sessions WHERE hash = ?", h).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	since := now.Sub(time.Unix(used, 0))
	if since > SessionLasts {
		return nil, errors.Join(ErrNotFound, s.EndSession(ctx, h))
	}
	if since > time.Hour { // one write an hour is enough to know it is in use
		_, err = s.db.ExecContext(ctx, "UPDATE sessions SET used_at = ? WHERE hash = ?", now.Unix(), h)
	}
	return h, err
}

// EndSession signs a device out.
func (s *Store) EndSession(ctx context.Context, h []byte) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE hash = ?", h)
	return err
}

// RemoveExpired deletes expired sessions and the sources not followed any more.
func (s *Store) RemoveExpired(ctx context.Context, now time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE used_at < ?", now.Add(-SessionLasts).Unix()); err != nil {
		return err
	}
	// A source not followed any more goes with its articles, except those the person chose: the source stays, unfetched,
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
