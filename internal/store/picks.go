package store

import (
	"context"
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
}

// MaxPickPrompt is the longest prompt a person can give to choose their five.
const MaxPickPrompt = 2000

// Picks are the person's current picks, best first.
func (s *Store) Picks(ctx context.Context, userID string) ([]Pick, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT item_id, rank, why, picked_by, picked_at FROM picks WHERE user_id = ?
		ORDER BY rank, item_id`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Pick
	for rows.Next() {
		var p Pick
		var at int64
		if err := rows.Scan(&p.ItemID, &p.Rank, &p.Why, &p.By, &at); err != nil {
			return nil, err
		}
		p.PickedAt = time.Unix(at, 0)
		all = append(all, p)
	}
	return all, rows.Err()
}

// SetPicks replaces the person's picks with these, in this order. Articles the person does not follow are left out.
func (s *Store) SetPicks(ctx context.Context, userID string, picks []Pick, by string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "DELETE FROM picks WHERE user_id = ?", userID); err != nil {
		return err
	}
	for i, p := range picks {
		why := strings.TrimSpace(p.Why)
		if r := []rune(why); len(r) > 200 {
			why = string(r[:200])
		}
		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO picks (user_id, item_id, rank, why, picked_by, picked_at)
			SELECT ?, i.id, ?, ?, ?, ? FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
			WHERE i.id = ?`, userID, i, why, by, now.Unix(), userID, p.ItemID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PickPrompt is what the person asks the AI to choose their five by; empty when they asked nothing.
func (s *Store) PickPrompt(ctx context.Context, userID string) (string, error) {
	var p string
	err := s.db.QueryRowContext(ctx, "SELECT pick_prompt FROM users WHERE id = ?", userID).Scan(&p)
	return p, err
}

// SetPickPrompt keeps what the person asks the AI to choose their five by.
func (s *Store) SetPickPrompt(ctx context.Context, userID, prompt string) error {
	prompt = strings.TrimSpace(prompt)
	if r := []rune(prompt); len(r) > MaxPickPrompt {
		prompt = string(r[:MaxPickPrompt])
	}
	_, err := s.db.ExecContext(ctx, "UPDATE users SET pick_prompt = ? WHERE id = ?", prompt, userID)
	return err
}

// Taste is, per source the person follows, the share of its articles of the last days that they opened: what they
// tend to read, a signal for choosing without a model.
func (s *Store) Taste(ctx context.Context, userID string, since time.Time) (map[string]float64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT i.source_id, count(*), sum(coalesce(st.opened_at, 0) > 0)
		FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = sub.user_id
		WHERE i.published >= ? GROUP BY i.source_id`, userID, since.Unix())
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
