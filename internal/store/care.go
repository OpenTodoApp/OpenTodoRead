package store

import (
	"context"
	"time"
)

// Weeks is how many weeks of articles SourceStats counts.
const Weeks = 8

// SourceStats is how a source writes and how a person reads it.
type SourceStats struct {
	// Weeks are the articles of each of the last Weeks weeks, oldest first; Opened are those the person opened.
	Weeks, Opened [Weeks]int
	// Articles30 and Opened30 count the last 30 days.
	Articles30, Opened30 int
	// Last is when its newest article came out; zero if it has none.
	Last time.Time
}

// SourceStats counts, for each source the user follows, its articles of the last weeks and how many the user opened.
func (s *Store) SourceStats(ctx context.Context, userID string, now time.Time) (map[string]*SourceStats, error) {
	stats := map[string]*SourceStats{}
	rows, err := s.rd.QueryContext(ctx, `SELECT sub.source_id, (SELECT max(published) FROM items WHERE source_id = sub.source_id)
		FROM subscriptions sub WHERE sub.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var last *int64
		if err := rows.Scan(&id, &last); err != nil {
			_ = rows.Close()
			return nil, err
		}
		st := &SourceStats{}
		if last != nil && *last > 0 {
			st.Last = time.Unix(*last, 0)
		}
		stats[id] = st
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	week := 7 * 24 * time.Hour
	since := now.Add(-Weeks * week)
	rows, err = s.rd.QueryContext(ctx, `SELECT i.source_id, i.published, coalesce(st.opened_at, 0) > 0
		FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = sub.user_id
		WHERE i.published >= ?`, userID, since.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var published int64
		var opened bool
		if err := rows.Scan(&id, &published, &opened); err != nil {
			return nil, err
		}
		st := stats[id]
		if st == nil {
			continue
		}
		age := now.Sub(time.Unix(published, 0))
		w := Weeks - 1 - int(max(0, age)/week)
		if w < 0 {
			continue
		}
		st.Weeks[w]++
		if opened {
			st.Opened[w]++
		}
		if age <= 30*24*time.Hour {
			st.Articles30++
			if opened {
				st.Opened30++
			}
		}
	}
	return stats, rows.Err()
}
