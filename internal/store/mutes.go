package store

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Mute is a subject a person does not want to see for a while: the articles a search for Words finds leave the lists.
type Mute struct {
	ID    string
	Words string
	Until time.Time // zero: until the person ends it
	// Hidden is how many articles it keeps out of the lists now.
	Hidden int
}

// ErrMute says that a mute has no words to look for, or too many.
var ErrMute = errors.New("mute")

// chosenByHand is the condition that the person did something with item i (its state is st): opened it, listened to it,
// put it off, kept it or put it in a collection themselves. A mute does not hide it.
var chosenByHand = `(coalesce(st.opened_at, 0) > 0 OR coalesce(st.heard_at, 0) > 0 OR coalesce(st.later_at, 0) > 0
	OR EXISTS (SELECT 1 FROM memory k WHERE k.item_id = i.id AND k.item_id > 0)
	OR ` + filedByHand("i.id") + `)`

// hidden is the condition that a mute keeps item i (its state is st) out of the lists.
var hidden = `(EXISTS (SELECT 1 FROM muted h WHERE h.item_id = i.id)
	AND coalesce(st.read_at, 0) = 0 AND NOT ` + chosenByHand + `)`

// toMute is the condition, with its arguments, that item i of itemJoins is unread and on the subject.
func toMute(typed string, now time.Time) (string, []any) {
	conds, args := itemSearch.where(words.Parse(typed), now, 0)
	return "coalesce(st.read_at, 0) = 0 AND " + strings.Join(conds, " AND "), args
}

// checkMute cleans the words of a mute, and says whether they look for something: only words to leave out would hide
// everything else.
func checkMute(typed string) (string, error) {
	typed = strings.Join(strings.Fields(typed), " ")
	if len(typed) > 200 || !words.Parse(typed).Names() {
		return "", ErrMute
	}
	return typed, nil
}

// Mutes lists what is muted at now, the first to end first.
func (s *Store) Mutes(ctx context.Context, now time.Time) ([]Mute, error) {
	return mutes(ctx, s.rd, now)
}

func mutes(ctx context.Context, db querier, now time.Time) ([]Mute, error) {
	// #nosec G202 -- fixed SQL; the value is a parameter
	rows, err := db.QueryContext(ctx, `SELECT m.id, m.words, m.until, (SELECT count(*) FROM muted x JOIN items i ON i.id = x.item_id
		LEFT JOIN item_states st ON st.item_id = i.id WHERE x.mute_id = m.id AND `+hidden+`)
		FROM mutes m WHERE m.until = 0 OR m.until > ? ORDER BY m.until = 0, m.until, m.created_at, m.rowid`, now.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Mute{}
	for rows.Next() {
		var m Mute
		var until int64
		if err := rows.Scan(&m.ID, &m.Words, &until, &m.Hidden); err != nil {
			return nil, err
		}
		if until > 0 {
			m.Until = time.Unix(until, 0)
		}
		all = append(all, m)
	}
	return all, rows.Err()
}

// AddMute mutes a subject until then (zero: until the person ends it) and hides the unread articles on it, also from
// today's five; picked is whether any was there. Words already muted get the new end.
func (s *Store) AddMute(ctx context.Context, typed string, until, now time.Time) (m Mute, picked bool, err error) {
	if typed, err = checkMute(typed); err != nil {
		return m, false, err
	}
	end := int64(0)
	if !until.IsZero() {
		end = until.Unix()
	}
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		there, err := mutes(ctx, tx, now)
		if err != nil {
			return err
		}
		id := ""
		for _, old := range there {
			if fold(old.Words) == fold(typed) {
				id = old.ID
			}
		}
		if id == "" {
			id = NewID()
			_, err = tx.ExecContext(ctx, "INSERT INTO mutes (id, words, until, created_at) VALUES (?, ?, ?, ?)", id, typed, end, now.Unix())
		} else {
			_, err = tx.ExecContext(ctx, "UPDATE mutes SET until = ? WHERE id = ?", end, id)
		}
		if err != nil {
			return err
		}
		if err := hide(ctx, tx, id, typed, 0, math.MaxInt64, now); err != nil {
			return err
		}
		// #nosec G202 -- a fixed condition, put together from fixed ones
		if _, err := tx.ExecContext(ctx, `DELETE FROM front_picks WHERE item_id IN (SELECT i.id FROM front_picks p JOIN items i ON i.id = p.item_id
			LEFT JOIN item_states st ON st.item_id = i.id WHERE `+hidden+`)`); err != nil {
			return err
		}
		// #nosec G202 -- the same
		res, err := tx.ExecContext(ctx, `DELETE FROM picks WHERE item_id IN (SELECT i.id FROM picks p JOIN items i ON i.id = p.item_id
			LEFT JOIN item_states st ON st.item_id = i.id WHERE `+hidden+`)`)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		picked = n > 0
		if there, err = mutes(ctx, tx, now); err != nil {
			return err
		}
		for _, x := range there {
			if x.ID == id {
				m = x
			}
		}
		return nil
	})
	return m, picked, err
}

// hide notes the unread items, from an id to another, that are on the subject of a mute.
func hide(ctx context.Context, tx *sql.Tx, muteID, typed string, from, to int64, now time.Time) error {
	cond, args := toMute(typed, now)
	// #nosec G202 -- cond is fixed fragments of itemSearch; the words typed are parameters
	_, err := tx.ExecContext(ctx, `INSERT INTO muted (item_id, mute_id) SELECT i.id, ? FROM items i `+itemJoins+`
		WHERE i.id BETWEEN ? AND ? AND `+cond+" ON CONFLICT DO NOTHING", append([]any{muteID, from, to}, args...)...)
	return err
}

// applyMutes hides the items, from an id to another, that are on a subject muted at now: those just stored, and one whose
// whole text was just read.
func applyMutes(ctx context.Context, tx *sql.Tx, from, to int64, now time.Time) error {
	all, err := mutes(ctx, tx, now)
	if err != nil {
		return err
	}
	for _, m := range all {
		if err := hide(ctx, tx, m.ID, m.Words, from, to, now); err != nil {
			return err
		}
	}
	return nil
}

// PreviewMute says how many articles would leave the lists if a subject were muted, and the newest few of them.
func (s *Store) PreviewMute(ctx context.Context, typed string, now time.Time, most int) (int, []Item, error) {
	typed, err := checkMute(typed)
	if err != nil {
		return 0, nil, err
	}
	q := Query{Search: typed, Unread: true, Untouched: true, Now: now, Limit: most}
	n, err := s.CountItems(ctx, q)
	if err != nil {
		return 0, nil, err
	}
	sample, err := s.Items(ctx, q)
	return n, sample, err
}

// EndMute ends a mute now, and says how many articles came back to the lists.
func (s *Store) EndMute(ctx context.Context, id string) (back int, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM muted x JOIN items i ON i.id = x.item_id
			LEFT JOIN item_states st ON st.item_id = i.id WHERE x.mute_id = ? AND `+hidden+`
			AND NOT EXISTS (SELECT 1 FROM muted o WHERE o.item_id = i.id AND o.mute_id != x.mute_id)`, id).Scan(&back); err != nil {
			return err
		}
		return affected(tx.ExecContext(ctx, "DELETE FROM mutes WHERE id = ?", id)) // and what it noted
	})
	return back, err
}
