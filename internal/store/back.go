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
		" WHERE "+visible+" AND (st.heard > 0 OR st.place >= ?1) AND "+touched+" >= ?2"+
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
}

// MarkRefs are all the person's highlights, by id.
func (s *Store) MarkRefs(ctx context.Context) ([]MarkRef, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT id, created_at FROM marks ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []MarkRef
	for rows.Next() {
		var m MarkRef
		var at int64
		if err := rows.Scan(&m.ID, &at); err != nil {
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
