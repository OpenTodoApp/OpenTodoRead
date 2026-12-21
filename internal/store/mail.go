package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// Mailbox is a person's mailbox, read for newsletters. Password comes from the secrets file, never the database.
type Mailbox struct {
	UserID, Address, Host, Login, Password, Folder string
	// Mode is MailSenders (only the senders the person follows) or MailFolder (every message of the folder).
	Mode      string
	Validity  uint32
	LastUID   uint32
	CreatedAt time.Time
	CheckedAt time.Time
	Problem   string
}

// The ways of reading a mailbox.
const (
	MailSenders = "senders"
	MailFolder  = "folder"
)

// MailSourcePrefix starts the address of a newsletter's source: mail:<person>:<sender>. Such a source is the
// person's alone and is read with their mailbox, not fetched.
const MailSourcePrefix = "mail:"

// MailSourceURL is the address of the source of a sender in a person's mailbox.
func MailSourceURL(userID, sender string) string { return MailSourcePrefix + userID + ":" + sender }

// MailboxOf is a person's mailbox.
func (s *Store) MailboxOf(ctx context.Context, userID string) (*Mailbox, error) {
	m := Mailbox{UserID: userID}
	var created, checked int64
	err := s.rd.QueryRowContext(ctx, `SELECT address, host, login, folder, mode, validity, last_uid, created_at, checked_at, problem
		FROM mailboxes WHERE user_id = ?`, userID).Scan(&m.Address, &m.Host, &m.Login, &m.Folder, &m.Mode, &m.Validity, &m.LastUID,
		&created, &checked, &m.Problem)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	m.CreatedAt = time.Unix(created, 0)
	if checked > 0 {
		m.CheckedAt = time.Unix(checked, 0)
	}
	if m.Password, err = s.mailPasswords.Get(userID); err != nil {
		return nil, err
	}
	return &m, nil
}

// SetMailbox connects a mailbox, or changes it. Another address, server or folder starts reading it anew.
func (s *Store) SetMailbox(ctx context.Context, m Mailbox, now time.Time) error {
	if err := s.mailPasswords.Set(m.UserID, m.Password); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO mailboxes (user_id, address, host, login, folder, mode, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET address = excluded.address, host = excluded.host, login = excluded.login,
		  mode = excluded.mode, folder = excluded.folder, problem = '',
		  validity = CASE WHEN mailboxes.host = excluded.host AND mailboxes.login = excluded.login AND mailboxes.folder = excluded.folder
		    THEN mailboxes.validity ELSE 0 END,
		  last_uid = CASE WHEN mailboxes.host = excluded.host AND mailboxes.login = excluded.login AND mailboxes.folder = excluded.folder
		    THEN mailboxes.last_uid ELSE 0 END`,
		m.UserID, m.Address, m.Host, m.Login, m.Folder, m.Mode, now.Unix())
	return err
}

// RemoveMailbox disconnects a person's mailbox and forgets its senders and password. The newsletters already read
// stay, as do their sources, until the person stops following them.
func (s *Store) RemoveMailbox(ctx context.Context, userID string) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM mail_senders WHERE user_id = ?", userID); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, "DELETE FROM mailboxes WHERE user_id = ?", userID)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.mailPasswords.Delete(userID)
}

// MailboxRead records how far a mailbox was read, and what went wrong.
func (s *Store) MailboxRead(ctx context.Context, userID string, validity, lastUID uint32, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE mailboxes SET validity = ?, last_uid = ?, checked_at = ?, problem = ? WHERE user_id = ?",
		int64(validity), int64(lastUID), at.Unix(), problem, userID)
	return err
}

// MailboxOwners are the people with a mailbox connected.
func (s *Store) MailboxOwners(ctx context.Context) ([]string, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT user_id FROM mailboxes ORDER BY user_id")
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

// Sender is someone who sends newsletters to a person's mailbox.
type Sender struct {
	Address, Name string
	// SourceID is its source when the person follows it.
	SourceID    string
	Following   bool
	Letters     []time.Time // of the last 30 days
	LastSubject string
	LastAt      time.Time
	Dismissed   bool
}

// SenderWindow is how far back a sender's letters are counted.
const SenderWindow = 30 * 24 * time.Hour

// SeenLetter notes a newsletter from a sender: who, what and when. Letters older than SenderWindow are forgotten.
func (s *Store) SeenLetter(ctx context.Context, userID, address, name, subject string, at, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var raw string
		var lastAt int64
		err := tx.QueryRowContext(ctx, "SELECT letters, last_at FROM mail_senders WHERE user_id = ? AND address = ?", userID, address).
			Scan(&raw, &lastAt)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var letters []int64
		_ = json.Unmarshal([]byte(raw), &letters)
		if !slices.Contains(letters, at.Unix()) {
			letters = append(letters, at.Unix())
		}
		letters = slices.DeleteFunc(letters, func(t int64) bool { return t < now.Add(-SenderWindow).Unix() })
		slices.Sort(letters)
		out, _ := json.Marshal(letters)
		if at.Unix() < lastAt {
			subject = "" // keep the newest subject
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO mail_senders (user_id, address, name, letters, last_subject, last_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (user_id, address) DO UPDATE SET letters = excluded.letters,
			  name = CASE WHEN excluded.last_subject != '' THEN excluded.name ELSE name END,
			  last_subject = CASE WHEN excluded.last_subject != '' THEN excluded.last_subject ELSE last_subject END,
			  last_at = max(last_at, excluded.last_at)`,
			userID, address, name, string(out), subject, at.Unix())
		return err
	})
}

// Senders are the senders of a person's mailbox, the most recent first.
func (s *Store) Senders(ctx context.Context, userID string) ([]Sender, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT m.address, m.name, coalesce(m.source_id, ''), sub.source_id IS NOT NULL,
		  m.letters, m.last_subject, m.last_at, m.dismissed_at
		FROM mail_senders m LEFT JOIN subscriptions sub ON sub.user_id = m.user_id AND sub.source_id = m.source_id
		WHERE m.user_id = ? ORDER BY m.last_at DESC, m.address`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Sender{}
	for rows.Next() {
		var x Sender
		var raw string
		var last, dismissed int64
		if err := rows.Scan(&x.Address, &x.Name, &x.SourceID, &x.Following, &raw, &x.LastSubject, &last, &dismissed); err != nil {
			return nil, err
		}
		var letters []int64
		_ = json.Unmarshal([]byte(raw), &letters)
		for _, t := range letters {
			x.Letters = append(x.Letters, time.Unix(t, 0))
		}
		x.LastAt, x.Dismissed = time.Unix(last, 0), dismissed > 0
		out = append(out, x)
	}
	return out, rows.Err()
}

// FollowSender makes a sender a source the person follows, in folder. Its source is the person's alone.
func (s *Store) FollowSender(ctx context.Context, userID, address, folder string, now time.Time) (*Source, error) {
	var name string
	err := s.rd.QueryRowContext(ctx, "SELECT name FROM mail_senders WHERE user_id = ? AND address = ?", userID, address).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	_, domain, _ := strings.Cut(address, "@")
	src, err := s.Subscribe(ctx, userID, MailSourceURL(userID, address), name, "https://"+domain, folder, now)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE mail_senders SET source_id = ?, dismissed_at = 0 WHERE user_id = ? AND address = ?",
		src.ID, userID, address)
	return src, err
}

// DismissSender notes that the person does not want a sender; it is no longer proposed.
func (s *Store) DismissSender(ctx context.Context, userID, address string, now time.Time) error {
	r, err := s.db.ExecContext(ctx, "UPDATE mail_senders SET dismissed_at = ? WHERE user_id = ? AND address = ?", now.Unix(), userID, address)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MailSourcesRead records on a person's newsletters when their mailbox was read and what went wrong, so that the
// sources page tells their health like any other source's.
func (s *Store) MailSourcesRead(ctx context.Context, userID string, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sources SET last_fetch = ?, last_error = ?, next_fetch = ?,
		  failures = CASE WHEN ? != '' THEN failures + 1 ELSE 0 END WHERE substr(url, 1, ?) = ?`,
		at.Unix(), problem, at.Unix(), problem, len(MailSourceURL(userID, "")), MailSourceURL(userID, ""))
	return err
}
