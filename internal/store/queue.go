package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"time"
)

// What the person lined up to hear, one after the other (OpenSpec: listening, "A queue"): episodes, and articles said by
// a voice. An item is in it once. The place of one is its rank, from 1; the items are few, so a change writes them all.

// ErrTooMany says that the queue would hold more than QueueMost.
var ErrTooMany = errors.New("too many in the queue")

// QueueMost is how many items the queue holds.
const QueueMost = 500

// Queue lists what is lined up, the next one first.
func (s *Store) Queue(ctx context.Context) ([]Item, error) {
	// #nosec G202 -- fixed columns and conditions
	rows, err := s.rd.QueryContext(ctx, "SELECT "+listColumns+", q.place FROM queue q JOIN items i ON i.id = q.item_id "+itemJoins+
		" WHERE "+visible+" ORDER BY q.place")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Item{}
	for rows.Next() {
		var place int64
		it, err := scanItem(rows, &place)
		if err != nil {
			return nil, err
		}
		all = append(all, *it)
	}
	return all, rows.Err()
}

// ChangeQueue makes of the ids lined up what change says, in its order; those it brings that the person cannot see, or
// that have nothing to hear, are ErrNotFound. More than QueueMost is ErrTooMany.
func (s *Store) ChangeQueue(ctx context.Context, now time.Time, change func([]int64) []int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		was, err := queued(ctx, tx)
		if err != nil {
			return err
		}
		ids := change(slices.Clone(was))
		if len(ids) > QueueMost {
			return ErrTooMany
		}
		for _, id := range ids {
			if slices.Contains(was, id) {
				continue
			}
			var there bool
			// #nosec G202 -- fixed conditions
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM items i "+itemJoins+" WHERE i.id = ? AND "+visible+" AND "+hearable+")", id).Scan(&there); err != nil {
				return err
			}
			if !there {
				return ErrNotFound
			}
		}
		if _, err := tx.ExecContext(ctx, "UPDATE queue SET place = -place"); err != nil {
			return err
		}
		for n, id := range ids {
			if _, err := tx.ExecContext(ctx, `INSERT INTO queue (item_id, place, added_at) VALUES (?, ?, ?)
				ON CONFLICT DO UPDATE SET place = excluded.place`, id, n+1, now.Unix()); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM queue WHERE place < 0")
		return err
	})
}

// hearable is the condition that item i is an episode, or has a text for a voice to say.
const hearable = "(" + isAudio + " OR i.content != '')"

func queued(ctx context.Context, tx *sql.Tx) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, "SELECT item_id FROM queue ORDER BY place")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// lineUp puts an item a rule chose after all the others, never before what the person lined up; a full queue stays as
// it is.
func lineUp(ctx context.Context, tx *sql.Tx, id int64, now time.Time) error {
	// #nosec G202 -- fixed conditions
	_, err := tx.ExecContext(ctx, `INSERT INTO queue (item_id, place, added_at)
		SELECT i.id, 1 + (SELECT coalesce(max(place), 0) FROM queue), ?2 FROM items i
		WHERE i.id = ?1 AND `+hearable+` AND (SELECT count(*) FROM queue) < ?3
		ON CONFLICT DO NOTHING`, id, now.Unix(), QueueMost)
	return err
}
