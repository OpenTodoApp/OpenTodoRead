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

// Mailbox is the person's mailbox, read for newsletters. Password comes from the secrets file, never the database.
type Mailbox struct {
	Address, Host, Login, Password, Folder string
	// Mode is MailSenders (only the senders the person follows) or MailFolder (every message of the folder).
	Mode string
	// Letters is the address made for newsletters, whose every sender is followed; empty: none.
	Letters   string
	Validity  uint32
	LastUID   uint32
	CreatedAt time.Time
	CheckedAt time.Time
	Problem   string
}

// mailPassword is the mailbox's password in its secrets file.
const mailPassword = "password"

// The ways of reading a mailbox.
const (
	MailSenders = "senders"
	MailFolder  = "folder"
)

// MailSourcePrefix starts the address of a newsletter's source: mail:<sender>. Such a source is read
// with the mailbox, not fetched.
const MailSourcePrefix = "mail:"

// MailSourceURL is the address of the source of a sender in the mailbox.
func MailSourceURL(sender string) string { return MailSourcePrefix + sender }

// Mailbox is the connected mailbox, or ErrNotFound.
func (s *Store) Mailbox(ctx context.Context) (*Mailbox, error) {
	var m Mailbox
	var created, checked int64
	err := s.rd.QueryRowContext(ctx, `SELECT address, host, login, folder, mode, validity, last_uid, created_at, checked_at, problem, letters
		FROM mailbox`).Scan(&m.Address, &m.Host, &m.Login, &m.Folder, &m.Mode, &m.Validity, &m.LastUID,
		&created, &checked, &m.Problem, &m.Letters)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	m.CreatedAt = time.Unix(created, 0)
	if checked > 0 {
		m.CheckedAt = time.Unix(checked, 0)
	}
	if m.Password, err = s.mailPasswords.Get(mailPassword); err != nil {
		return nil, err
	}
	return &m, nil
}

// SetMailbox connects a mailbox, or changes it. Another address, server or folder starts reading it anew.
func (s *Store) SetMailbox(ctx context.Context, m Mailbox, now time.Time) error {
	if err := s.mailPasswords.Set(mailPassword, m.Password); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO mailbox (address, host, login, folder, mode, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET address = excluded.address, host = excluded.host, login = excluded.login,
		  mode = excluded.mode, folder = excluded.folder, problem = '',
		  validity = CASE WHEN mailbox.host = excluded.host AND mailbox.login = excluded.login AND mailbox.folder = excluded.folder
		    THEN mailbox.validity ELSE 0 END,
		  letters = CASE WHEN mailbox.address = excluded.address THEN mailbox.letters ELSE '' END,
		  last_uid = CASE WHEN mailbox.host = excluded.host AND mailbox.login = excluded.login AND mailbox.folder = excluded.folder
		    THEN mailbox.last_uid ELSE 0 END`,
		m.Address, m.Host, m.Login, m.Folder, m.Mode, now.Unix())
	return err
}

// SetLettersAddress keeps the address made for newsletters in place of the one of before; empty: none.
func (s *Store) SetLettersAddress(ctx context.Context, address string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE mailbox SET letters = ?", address)
	return err
}

// RemoveMailbox disconnects the mailbox and forgets its senders and password. The newsletters already read
// stay, as do their sources, until the person stops following them.
func (s *Store) RemoveMailbox(ctx context.Context) error {
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM mail_senders"); err != nil {
			return err
		}
		r, err := tx.ExecContext(ctx, "DELETE FROM mailbox")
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
	return s.mailPasswords.Delete(mailPassword)
}

// MailboxRead records how far a mailbox was read, and what went wrong.
func (s *Store) MailboxRead(ctx context.Context, validity, lastUID uint32, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE mailbox SET validity = ?, last_uid = ?, checked_at = ?, problem = ?",
		int64(validity), int64(lastUID), at.Unix(), problem)
	return err
}

// Sender is someone who sends newsletters to the mailbox.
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
func (s *Store) SeenLetter(ctx context.Context, address, name, subject string, at, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var raw string
		var lastAt int64
		err := tx.QueryRowContext(ctx, "SELECT letters, last_at FROM mail_senders WHERE address = ?", address).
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
		_, err = tx.ExecContext(ctx, `INSERT INTO mail_senders (address, name, letters, last_subject, last_at)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (address) DO UPDATE SET letters = excluded.letters,
			  name = CASE WHEN excluded.last_subject != '' THEN excluded.name ELSE name END,
			  last_subject = CASE WHEN excluded.last_subject != '' THEN excluded.last_subject ELSE last_subject END,
			  last_at = max(last_at, excluded.last_at)`,
			address, name, string(out), subject, at.Unix())
		return err
	})
}

// Senders are the senders of the mailbox, the most recent first.
func (s *Store) Senders(ctx context.Context) ([]Sender, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT m.address, m.name, coalesce(m.source_id, ''), sub.source_id IS NOT NULL,
		  m.letters, m.last_subject, m.last_at, m.dismissed_at
		FROM mail_senders m LEFT JOIN subscriptions sub ON sub.source_id = m.source_id ORDER BY m.last_at DESC, m.address`)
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

// FollowSender makes a sender a source the person follows, in folder.
func (s *Store) FollowSender(ctx context.Context, address, folder string, now time.Time) (*Source, error) {
	var name string
	err := s.rd.QueryRowContext(ctx, "SELECT name FROM mail_senders WHERE address = ?", address).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	_, domain, _ := strings.Cut(address, "@")
	src, err := s.Subscribe(ctx, MailSourceURL(address), name, "https://"+domain, folder, now)
	if err != nil {
		return nil, err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE mail_senders SET source_id = ?, dismissed_at = 0 WHERE address = ?",
		src.ID, address)
	return src, err
}

// DismissSender notes that the person does not want a sender; it is no longer proposed.
func (s *Store) DismissSender(ctx context.Context, address string, now time.Time) error {
	r, err := s.db.ExecContext(ctx, "UPDATE mail_senders SET dismissed_at = ? WHERE address = ?", now.Unix(), address)
	if err != nil {
		return err
	}
	if n, _ := r.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MailSourcesRead records on the newsletters when the mailbox was read and what went wrong, so that the
// sources page tells their health like any other source's.
func (s *Store) MailSourcesRead(ctx context.Context, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sources SET last_fetch = ?, last_error = ?, next_fetch = ?,
		  failures = CASE WHEN ? != '' THEN failures + 1 ELSE 0 END WHERE substr(url, 1, ?) = ?`,
		at.Unix(), problem, at.Unix(), problem, len(MailSourceURL("")), MailSourceURL(""))
	return err
}
