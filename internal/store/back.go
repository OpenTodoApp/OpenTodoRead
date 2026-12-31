package store

import (
	"context"
	"encoding/json"
	"time"
)

// What comes back to the person by itself: what they left halfway, and what they highlighted (OpenSpec change
// calm-reading).

// halfwayPlace is how far into an article, in characters, somebody is halfway: before it they only looked.
const halfwayPlace = 400

// Halfway lists what the person started since a time and left before its end, the last one first: episodes half heard
// and articles half read. What they put off until later comes back by its own way.
func (s *Store) Halfway(ctx context.Context, since, now time.Time, limit int) ([]Item, error) {
	const touched = "max(coalesce(st.heard_at, 0), coalesce(st.opened_at, 0))"
	// #nosec G202 -- fixed columns and conditions; values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT "+listColumns+" FROM item_states st JOIN items i ON i.id = st.item_id "+halfwayJoins+
		" WHERE "+visible+" AND st.read_at = 0 AND (st.heard > 0 OR st.place >= ?1) AND "+touched+" >= ?2"+
		" AND NOT (st.later_at > 0 AND (st.later_until = 0 OR st.later_until > ?3))"+
		" ORDER BY "+touched+" DESC, i.id DESC LIMIT ?4", halfwayPlace, since.Unix(), now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *it)
	}
	return all, rows.Err()
}

// halfwayJoins are itemJoins for who already has the item's state.
const halfwayJoins = `JOIN sources s ON s.id = i.source_id
	LEFT JOIN subscriptions sub ON sub.source_id = i.source_id
	` + itemPage

// MarkRef is a highlight by its id and when it was made: enough to choose among them.
type MarkRef struct {
	ID   int64
	When time.Time
	// Due says that it rested as long as the person said, and Asked that they want to be asked before they see it.
	Due, Asked bool
}

// MarkRefs are the person's highlights that may come back at now, by id: not those resting, nor those they do not want
// again. category narrows them to a place in the memory and what is below it.
func (s *Store) MarkRefs(ctx context.Context, category string, now time.Time) ([]MarkRef, error) {
	where, args := "", []any{now.Unix()}
	if category != "" {
		where = " AND k.memory_id IN (SELECT m.id FROM memory m WHERE " + keptWithin + ")"
		args = append(args, itemWithinArgs(category)...)
	}
	// #nosec G202 -- where is a constant; values are parameters
	rows, err := s.rd.QueryContext(ctx, `SELECT k.id, k.created_at, k.rests_days > 0, k.question != '' OR k.hide != '[]'
		FROM marks k WHERE k.rests_days >= 0 AND k.rests_until <= ?`+where+" ORDER BY k.id", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []MarkRef
	for rows.Next() {
		var m MarkRef
		var at int64
		if err := rows.Scan(&m.ID, &at, &m.Due, &m.Asked); err != nil {
			return nil, err
		}
		m.When = time.Unix(at, 0)
		all = append(all, m)
	}
	return all, rows.Err()
}

// MarksByID are the highlights with these ids, in their order; one that is gone is left out.
func (s *Store) MarksByID(ctx context.Context, ids []int64) ([]Mark, error) {
	list, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	return s.marks(ctx, "JOIN json_each(?) want ON want.value = k.id ORDER BY want.key", string(list))
}
