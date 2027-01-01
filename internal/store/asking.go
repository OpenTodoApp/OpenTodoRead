package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Rules that ask the AI what an article is about (Condition about). The articles that meet the other conditions wait in
// rule_waiting until the server's pass has the AI read them (internal/server/rulewords.go); then the rule acts, or not. Those
// of a rule on who may read them wait there too, for their page (access.go).
const (
	// askedDays is how old an article can be for the AI to read it for a rule, and askMost how many of those there are
	// already it reads when a rule is made: the newest.
	askedDays = 30
	askMost   = 200
)

// askLater has articles wait for the AI or for their page, for a rule: the newest askMost of those published in the last askedDays. It
// says how many.
func askLater(ctx context.Context, tx *sql.Tx, ruleID string, ids []int64, now time.Time) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO rule_waiting (rule_id, item_id)
		SELECT ?, i.id FROM items i WHERE i.id IN (SELECT value FROM json_each(?)) AND i.published >= ?
		ORDER BY i.published DESC, i.id DESC LIMIT ?
		ON CONFLICT DO NOTHING`, ruleID, asJSON(ids), now.AddDate(0, 0, -askedDays).Unix(), askMost)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// Asking is a rule with the articles that wait for the AI, newest first.
type Asking struct {
	Rule  Rule
	Items []ToTag
}

// endOldWaits ends the wait of what the person read meanwhile, or grew old.
func (s *Store) endOldWaits(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM rule_waiting WHERE
		EXISTS (SELECT 1 FROM item_states st WHERE st.item_id = rule_waiting.item_id AND st.read_at > 0)
		OR EXISTS (SELECT 1 FROM items i WHERE i.id = rule_waiting.item_id AND i.published < ?)`, now.AddDate(0, 0, -askedDays).Unix())
	return err
}

// RulesAsking lists the rules with articles that wait for the AI, up to limit articles each. What the person read
// meanwhile, or grew old, waits no more.
func (s *Store) RulesAsking(ctx context.Context, now time.Time, limit int) ([]Asking, error) {
	since := now.AddDate(0, 0, -askedDays)
	if err := s.endOldWaits(ctx, now); err != nil {
		return nil, err
	}
	rules, err := s.Rules(ctx)
	if err != nil {
		return nil, err
	}
	var all []Asking
	for _, r := range rules {
		if r.Paused || r.Waiting == 0 || !r.Asks() {
			continue
		}
		waits := "EXISTS (SELECT 1 FROM rule_waiting w WHERE w.item_id = i.id AND w.rule_id = ?)"
		if r.Looks() { // first its page says whether the rule can take it, which costs nothing
			waits += " AND " + accessKnown
		}
		items, err := s.toTag(ctx, waits, since, limit, r.ID)
		if err != nil {
			return nil, err
		}
		if len(items) > 0 {
			all = append(all, Asking{Rule: r, Items: items})
		}
	}
	return all, nil
}

// SettleAsked ends the wait of the articles the AI read for a rule, and applies it to those it took. A rule that was
// changed, paused or removed while the AI read does nothing, and neither does an article the person read meanwhile.
func (s *Store) SettleAsked(ctx context.Context, r *Rule, read, took []int64, now time.Time) (int, error) {
	n := 0
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		is, err := scanRule(tx.QueryRowContext(ctx, "SELECT "+ruleColumns+" FROM rules WHERE id = ?", r.ID))
		if errors.Is(err, ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		if is.Paused || asJSON(is.When) != asJSON(r.When) || asJSON(is.Then) != asJSON(r.Then) {
			return nil
		}
		var left []int64
		rows, err := tx.QueryContext(ctx, `SELECT w.item_id FROM rule_waiting w LEFT JOIN item_states st ON st.item_id = w.item_id
			WHERE w.rule_id = ? AND w.item_id IN (SELECT value FROM json_each(?)) AND coalesce(st.read_at, 0) = 0`, r.ID, asJSON(took))
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return err
			}
			left = append(left, id)
		}
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		for _, id := range left {
			if err := applyRule(ctx, tx, is, id, now); err != nil {
				return err
			}
		}
		n = len(left)
		if _, err := tx.ExecContext(ctx, "UPDATE rules SET hits = hits + ? WHERE id = ?", n, r.ID); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM rule_waiting WHERE rule_id = ? AND item_id IN (SELECT value FROM json_each(?))", r.ID, asJSON(read))
		return err
	})
	return n, err
}
