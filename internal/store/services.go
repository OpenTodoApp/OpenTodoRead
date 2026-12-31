package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// Service is a service of the person's that what they keep goes to (OpenSpec: services).
type Service struct {
	Name, Address, Account string
	// Place and Choices are JSON, read by the server.
	Place, Choices string
	// Start is where in the memory's changes it begins, and Cursor the last one looked at.
	Start, Cursor int64
	CheckedAt     time.Time
	Problem       string
	// Secret is its token or password, from the secrets file.
	Secret string
}

// ServiceThing is what is known of a kept thing in a service.
type ServiceThing struct {
	Ref, Stamp, Sum, Refused string
	Marks                    []int64
	Removed                  bool
}

// RefusedThing is a thing a service did not take.
type RefusedThing struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Why   string `json:"why"`
}

// Services lists the connected ones, with their secrets.
func (s *Store) Services(ctx context.Context) (out []Service, err error) {
	keys, err := s.serviceTokens.Load()
	if err != nil {
		return nil, err
	}
	rows, err := s.rd.QueryContext(ctx, "SELECT name, address, account, place, choices, start, cursor, checked_at, problem FROM services ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v Service
		var checked int64
		if err := rows.Scan(&v.Name, &v.Address, &v.Account, &v.Place, &v.Choices, &v.Start, &v.Cursor, &checked, &v.Problem); err != nil {
			return nil, err
		}
		v.CheckedAt, v.Secret = unixOrZero(checked), keys.Get(v.Name)
		out = append(out, v)
	}
	return out, rows.Err()
}

// Service is one connected service, or ErrNotFound.
func (s *Store) Service(ctx context.Context, name string) (*Service, error) {
	list, err := s.Services(ctx)
	if err != nil {
		return nil, err // not that there is none: it would be connected again, and everything sent twice
	}
	for i := range list {
		if list[i].Name == name {
			return &list[i], nil
		}
	}
	return nil, ErrNotFound
}

// ConnectService saves a service, its secret first. fresh forgets what went before: it is another place.
func (s *Store) ConnectService(ctx context.Context, v Service, fresh bool) error {
	if err := s.serviceTokens.Set(v.Name, v.Secret); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if fresh {
			if _, err := tx.ExecContext(ctx, "DELETE FROM services WHERE name = ?", v.Name); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO services (name, address, account, place, choices, start, cursor) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET address = excluded.address, account = excluded.account, choices = excluded.choices,
			cursor = CASE WHEN choices = excluded.choices THEN cursor ELSE services.start END, problem = ''`,
			v.Name, v.Address, v.Account, v.Place, v.Choices, v.Start, v.Start)
		return err
	})
}

// DisconnectService forgets a service and what went there. What went stays there.
func (s *Store) DisconnectService(ctx context.Context, name string) error {
	r, err := s.db.ExecContext(ctx, "DELETE FROM services WHERE name = ?", name)
	if err := one(r, err); err != nil {
		return err
	}
	return s.serviceTokens.Delete(name)
}

// ChooseService changes what the person chose, and looks at everything again: what is there already as it would be sent
// now is left alone.
func (s *Store) ChooseService(ctx context.Context, name, choices string) error {
	r, err := s.db.ExecContext(ctx, "UPDATE services SET choices = ?, cursor = start WHERE name = ?", choices, name)
	return one(r, err)
}

// ServiceChecked notes a pass, and what stopped it ("" when nothing did).
func (s *Store) ServiceChecked(ctx context.Context, name string, at time.Time, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE services SET checked_at = ?, problem = ? WHERE name = ?", at.Unix(), problem, name)
	return err
}

// ServiceSeen moves a service past a change.
func (s *Store) ServiceSeen(ctx context.Context, name string, cursor int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE services SET cursor = ? WHERE name = ?", cursor, name)
	return err
}

// onlyMarked keeps the things with a highlight or a note.
const onlyMarked = " AND (m.note != '' OR EXISTS (SELECT 1 FROM marks k WHERE k.memory_id = m.id))"

// ChangedKept is the next kept thing changed after a cursor, whole, with its place among the changes; ErrNotFound when
// there is none. marked passes over those without a highlight or a note.
func (s *Store) ChangedKept(ctx context.Context, cursor int64, marked bool) (e Exported, at int64, err error) {
	q := "SELECT m.id, m.changed FROM memory m WHERE m.changed > ?"
	if marked {
		q += onlyMarked
	}
	var id int64
	err = s.rd.QueryRowContext(ctx, q+" ORDER BY m.changed LIMIT 1", cursor).Scan(&id, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return e, 0, ErrNotFound
	} else if err != nil {
		return e, 0, err
	}
	list, err := s.exportPage(ctx, 0, id-1, 1)
	if err != nil {
		return e, 0, err
	}
	if len(list) == 0 || list[0].ID != id { // forgotten meanwhile: the next one
		return s.ChangedKept(ctx, at, marked)
	}
	return list[0], at, nil
}

// ChangedCount is how many kept things changed after a cursor.
func (s *Store) ChangedCount(ctx context.Context, cursor int64, marked bool) (n int, err error) {
	q := "SELECT count(*) FROM memory m WHERE m.changed > ?"
	if marked {
		q += onlyMarked
	}
	err = s.rd.QueryRowContext(ctx, q, cursor).Scan(&n)
	return n, err
}

// ServiceThing is what is known of a thing in a service, or ErrNotFound when it never went.
func (s *Store) ServiceThing(ctx context.Context, name string, id int64) (t ServiceThing, err error) {
	var marks string
	err = s.rd.QueryRowContext(ctx, "SELECT ref, stamp, marks, sum, removed, refused FROM service_things WHERE service = ? AND memory_id = ?", name, id).
		Scan(&t.Ref, &t.Stamp, &marks, &t.Sum, &t.Removed, &t.Refused)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	} else if err != nil {
		return t, err
	}
	return t, json.Unmarshal([]byte(marks), &t.Marks)
}

// SetServiceThing notes what is known of a thing in a service.
func (s *Store) SetServiceThing(ctx context.Context, name string, id int64, t ServiceThing, now time.Time) error {
	if t.Marks == nil {
		t.Marks = []int64{}
	}
	marks, err := json.Marshal(t.Marks)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO service_things (service, memory_id, ref, stamp, marks, sum, sent_at, removed, refused)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET ref = excluded.ref, stamp = excluded.stamp, marks = excluded.marks,
		sum = excluded.sum, sent_at = excluded.sent_at, removed = excluded.removed, refused = excluded.refused`,
		name, id, t.Ref, t.Stamp, string(marks), t.Sum, now.Unix(), t.Removed, t.Refused)
	return err
}

// ServiceForgotten lists the things of a service that are no longer kept.
func (s *Store) ServiceForgotten(ctx context.Context, name string, limit int) (ids []int64, err error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT memory_id FROM service_things t WHERE service = ?
		AND NOT EXISTS (SELECT 1 FROM memory m WHERE m.id = t.memory_id) ORDER BY memory_id LIMIT ?`, name, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ForgetServiceThing forgets that a thing went to a service.
func (s *Store) ForgetServiceThing(ctx context.Context, name string, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM service_things WHERE service = ? AND memory_id = ?", name, id)
	return err
}

// ServiceSent says how many things are in a service.
func (s *Store) ServiceSent(ctx context.Context, name string) (n int, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT count(*) FROM service_things WHERE service = ? AND ref != '' AND removed = 0", name).Scan(&n)
	return n, err
}

// ServiceRefused lists the last things a service did not take.
func (s *Store) ServiceRefused(ctx context.Context, name string, limit int) ([]RefusedThing, error) {
	out := []RefusedThing{}
	rows, err := s.rd.QueryContext(ctx, `SELECT m.id, m.title, t.refused FROM service_things t JOIN memory m ON m.id = t.memory_id
		WHERE t.service = ? AND t.refused != '' ORDER BY t.sent_at DESC, m.id LIMIT ?`, name, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var r RefusedThing
		if err := rows.Scan(&r.ID, &r.Title, &r.Why); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
