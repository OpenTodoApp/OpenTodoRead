package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Device is a browser or a phone app the person allowed to be notified (OpenSpec: watchers, "Allowing a device"). It belongs to the
// sign-in that allowed it and goes with it.
type Device struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	AllowedAt time.Time  `json:"allowedAt"`
	SentAt    *time.Time `json:"sentAt,omitempty"`
	// Problem is why the last notification did not go through; empty when it did.
	Problem string `json:"problem,omitempty"`
	// App says that it is one of the phone apps, which asks for its notifications itself (notices.go).
	App bool `json:"app,omitempty"`
	// Here says that this is the browser that asks.
	Here bool `json:"here,omitempty"`

	Session []byte `json:"-"`
	// Endpoint and the keys are where its push service takes messages for it, and what to encrypt them with.
	Endpoint string `json:"-"`
	P256DH   string `json:"-"`
	Auth     string `json:"-"`
}

const deviceColumns = "id, session, name, endpoint, p256dh, auth, allowed_at, sent_at, problem, app"

func scanDevice(row interface{ Scan(...any) error }) (*Device, error) {
	var d Device
	var allowed, sent int64
	err := row.Scan(&d.ID, &d.Session, &d.Name, &d.Endpoint, &d.P256DH, &d.Auth, &allowed, &sent, &d.Problem, &d.App)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	d.AllowedAt = time.Unix(allowed, 0).UTC()
	if sent > 0 {
		at := time.Unix(sent, 0).UTC()
		d.SentAt = &at
	}
	return &d, err
}

// Devices lists the devices allowed, the oldest first.
func (s *Store) Devices(ctx context.Context) ([]Device, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+deviceColumns+" FROM push_devices ORDER BY allowed_at, rowid")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Device{}
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *d)
	}
	return all, rows.Err()
}

// DeviceOf reads the device a sign-in allowed.
func (s *Store) DeviceOf(ctx context.Context, session []byte) (*Device, error) {
	return scanDevice(s.rd.QueryRowContext(ctx, "SELECT "+deviceColumns+" FROM push_devices WHERE session = ?", session))
}

// AllowDevice keeps a device, in place of what its sign-in or its address had.
func (s *Store) AllowDevice(ctx context.Context, d *Device, now time.Time) error {
	d.ID, d.AllowedAt = NewID(), time.Unix(now.Unix(), 0).UTC()
	if d.App {
		d.Endpoint = "app:" + d.ID
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM push_devices WHERE session = ? OR endpoint = ?", d.Session, d.Endpoint); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO push_devices (id, session, name, endpoint, p256dh, auth, allowed_at, app)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, d.ID, d.Session, d.Name, d.Endpoint, d.P256DH, d.Auth, now.Unix(), d.App)
		return err
	})
}

// RemoveDevice forgets a device.
func (s *Store) RemoveDevice(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, "DELETE FROM push_devices WHERE id = ?", id))
}

// DeviceSent notes that a device was sent a notification or, with a problem, that it was not.
func (s *Store) DeviceSent(ctx context.Context, id, problem string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE push_devices SET problem = ?1, sent_at = iif(?1 = '', ?2, sent_at) WHERE id = ?3", problem, now.Unix(), id)
	return err
}
