package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
)

// Pick is one of the few articles chosen for a person, with why it was chosen and by what: "rules" (the reader's own
// signals), "ai" (the model, by the person's prompt) or "agent" (an agent through the API or MCP).
type Pick struct {
	ItemID   int64
	Rank     int
	Why      string
	By       string
	PickedAt time.Time
	// Reason is the kind of signal that Why states, when the signals chose it; Signals what each said of it then, as the
	// server wrote it (JSON), so a pick still explains itself once read. Both are empty when an agent chose it.
	Reason, Signals string
}

// MaxPickPrompt is the longest prompt a person can give to choose their five.
const MaxPickPrompt = 2000

// Picks are the person's current picks, best first.
func (s *Store) Picks(ctx context.Context) ([]Pick, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT item_id, rank, why, picked_by, picked_at, reason, signals FROM picks
		ORDER BY rank, item_id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Pick
	for rows.Next() {
		var p Pick
		var at int64
		if err := rows.Scan(&p.ItemID, &p.Rank, &p.Why, &p.By, &at, &p.Reason, &p.Signals); err != nil {
			return nil, err
		}
		p.PickedAt = time.Unix(at, 0)
		all = append(all, p)
	}
	return all, rows.Err()
}

// FirstArticlesSince says whether a source followed lately brought its first articles after a moment.
func (s *Store) FirstArticlesSince(ctx context.Context, t time.Time) (bool, error) {
	var yes bool
	err := s.rd.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.created_at > ?
		AND (SELECT min(fetched_at) FROM items WHERE source_id = sub.source_id AND archive = 0) > ?)`,
		t.Add(-24*time.Hour).Unix(), t.Unix()).Scan(&yes)
	return yes, err
}

// SetPicks replaces the person's picks with these, in this order. Articles the person does not follow are left out,
// and so are the episodes of podcasts, which have a place of their own.
func (s *Store) SetPicks(ctx context.Context, picks []Pick, by string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	before, err := pickedBefore(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM picks"); err != nil {
		return err
	}
	chosen := 0
	for i, p := range picks {
		why := strings.TrimSpace(p.Why)
		if r := []rune(why); len(r) > 200 {
			why = string(r[:200])
		}
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO picks (item_id, rank, why, picked_by, picked_at, reason, signals)
			SELECT i.id, ?, ?, ?, ?, ?, ? FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id
			WHERE i.id = ? AND NOT `+isAudio, i, why, by, now.Unix(), p.Reason, p.Signals, p.ItemID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 && !before[p.ItemID] {
			chosen++
		}
	}
	if chosen > 0 {
		if err := note(ctx, tx, now, ActChosen, by, chosen, 0); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PickPrompt is what the person asks the AI to choose their five by; empty when they asked nothing.
func (s *Store) PickPrompt(ctx context.Context) (string, error) {
	var p string
	err := s.rd.QueryRowContext(ctx, "SELECT pick_prompt FROM owner").Scan(&p)
	return p, err
}

// SetPickPrompt keeps what the person asks the AI to choose their five by.
func (s *Store) SetPickPrompt(ctx context.Context, prompt string) error {
	prompt = strings.TrimSpace(prompt)
	if r := []rune(prompt); len(r) > MaxPickPrompt {
		prompt = string(r[:MaxPickPrompt])
	}
	_, err := s.db.ExecContext(ctx, "UPDATE owner SET pick_prompt = ?", prompt)
	return err
}

// Taste is, per source the person follows, the share of its articles of the last days that they opened: what they
// tend to read, a signal for choosing without a model.
func (s *Store) Taste(ctx context.Context, since time.Time) (map[string]float64, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT i.source_id, count(*), sum(coalesce(st.opened_at, 0) > 0)
		FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id
		LEFT JOIN item_states st ON st.item_id = i.id
		WHERE i.published >= ? GROUP BY i.source_id`, since.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	taste := map[string]float64{}
	for rows.Next() {
		var id string
		var n, opened int
		if err := rows.Scan(&id, &n, &opened); err != nil {
			return nil, err
		}
		if n > 0 {
			taste[id] = float64(opened) / float64(n)
		}
	}
	return taste, rows.Err()
}

// Feedback is a person's correction of a pick: more like this, or less.
type Feedback struct {
	ItemID     int64     `json:"id"`
	SourceID   string    `json:"sourceId"`
	SourceName string    `json:"source"`
	Title      string    `json:"title"`
	More       bool      `json:"more"`
	Why        string    `json:"why,omitempty"`
	At         time.Time `json:"at"`
}

// SetFeedback keeps the person's correction of an article; a second one replaces the first.
func (s *Store) SetFeedback(ctx context.Context, it *Item, more bool, why string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO pick_feedback (item_id, source_id, title, more, why, at)
		VALUES (?, ?, ?, ?, ?, ?) ON CONFLICT DO UPDATE SET more = excluded.more, why = excluded.why, at = excluded.at`,
		it.ID, it.SourceID, it.Title, more, why, now.Unix())
	return err
}

// ClearFeedback takes a correction back.
func (s *Store) ClearFeedback(ctx context.Context, itemID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM pick_feedback WHERE item_id = ?", itemID)
	return err
}

// Feedbacks are the person's corrections since a time, newest first.
func (s *Store) Feedbacks(ctx context.Context, since time.Time) ([]Feedback, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT f.item_id, f.source_id, coalesce(nullif(sub.title, ''), so.title, ''), f.title,
		f.more, f.why, f.at FROM pick_feedback f
		LEFT JOIN subscriptions sub ON sub.source_id = f.source_id
		LEFT JOIN sources so ON so.id = f.source_id
		WHERE f.at >= ? ORDER BY f.at DESC, f.item_id DESC`, since.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Feedback
	for rows.Next() {
		var f Feedback
		var at int64
		if err := rows.Scan(&f.ItemID, &f.SourceID, &f.SourceName, &f.Title, &f.More, &f.Why, &at); err != nil {
			return nil, err
		}
		f.At = time.Unix(at, 0)
		all = append(all, f)
	}
	return all, rows.Err()
}

// Weight is how much more (up to 2) or less (down to -2) of a source the person wants in their five, and since when.
type Weight struct {
	N  int
	At time.Time
}

// PickWeights are the weights of the sources the person follows.
func (s *Store) PickWeights(ctx context.Context) (map[string]Weight, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT source_id, pick_weight, pick_weight_at FROM subscriptions")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[string]Weight{}
	for rows.Next() {
		var id string
		var w Weight
		var at int64
		if err := rows.Scan(&id, &w.N, &at); err != nil {
			return nil, err
		}
		w.At = time.Unix(at, 0)
		all[id] = w
	}
	return all, rows.Err()
}

// SetPickWeight sets how much of a source the person wants in their five, from -2 to 2.
func (s *Store) SetPickWeight(ctx context.Context, sourceID string, n int, now time.Time) error {
	n = max(-2, min(2, n))
	res, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET pick_weight = ?, pick_weight_at = ? WHERE source_id = ?",
		n, now.Unix(), sourceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DismissProposal remembers that the person answered a proposal, so that it is not made again.
func (s *Store) DismissProposal(ctx context.Context, key string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO pick_dismissed (key, at) VALUES (?, ?)", key, now.Unix())
	return err
}

// DismissedProposals are the proposals the person answered.
func (s *Store) DismissedProposals(ctx context.Context) (map[string]bool, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT key FROM pick_dismissed")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		all[k] = true
	}
	return all, rows.Err()
}

// SignalKinds are the signals a person can weigh in the choice of their five.
var SignalKinds = []string{"covered", "echo", "taste", "rule", "recent"}

// MaxSignal is the most a signal can weigh: twice its usual weight. 0 turns it off.
const MaxSignal = 2.0

// PickSignals is how much each signal weighs for the person, 1 when they did not change it.
func (s *Store) PickSignals(ctx context.Context) (map[string]float64, error) {
	var raw string
	if err := s.rd.QueryRowContext(ctx, "SELECT pick_signals FROM owner").Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			err = ErrNotFound
		}
		return nil, err
	}
	saved := map[string]float64{}
	_ = json.Unmarshal([]byte(raw), &saved) // a broken value is the default
	out := map[string]float64{}
	for _, k := range SignalKinds {
		out[k] = 1
		if v, ok := saved[k]; ok && v >= 0 && v <= MaxSignal {
			out[k] = v
		}
	}
	return out, nil
}

// SetPickSignals keeps how much each signal weighs; kinds it does not know and weights out of 0..MaxSignal are an
// error, kinds left out keep their weight.
func (s *Store) SetPickSignals(ctx context.Context, in map[string]float64) error {
	now, err := s.PickSignals(ctx)
	if err != nil {
		return err
	}
	for k, v := range in {
		if _, ok := now[k]; !ok || v < 0 || v > MaxSignal {
			return ErrSignal
		}
		now[k] = math.Round(v*4) / 4
	}
	raw, err := json.Marshal(now)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE owner SET pick_signals = ?", string(raw))
	return err
}

// ErrSignal is a signal that does not exist, or a weight out of range.
var ErrSignal = errors.New("store: unknown signal or weight out of range")
