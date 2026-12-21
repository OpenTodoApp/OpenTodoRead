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

// SourceStats counts, for each source followed, its articles of the last weeks and how many the person opened.
func (s *Store) SourceStats(ctx context.Context, now time.Time) (map[string]*SourceStats, error) {
	stats := map[string]*SourceStats{}
	rows, err := s.rd.QueryContext(ctx, `SELECT sub.source_id, (SELECT max(published) FROM items WHERE source_id = sub.source_id)
		FROM subscriptions sub`)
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
	// Counted in SQLite, by source and week: the covering index (source, published) is read, not the articles, so a
	// year of 200 sources costs a few milliseconds (docs/review/2026-12-21-architecture-review.md, plan full).
	week := int64(7 * 24 * time.Hour / time.Second)
	at := now.Unix()
	rows, err = s.rd.QueryContext(ctx, `SELECT i.source_id, max(0, ? - i.published) / ?, i.published >= ?,
		count(*), sum(coalesce(st.opened_at, 0) > 0)
		FROM subscriptions sub JOIN items i INDEXED BY items_source_published
		  ON i.source_id = sub.source_id AND i.published >= ?
		LEFT JOIN item_states st ON st.item_id = i.id
		GROUP BY 1, 2, 3`, at, week, now.Add(-30*24*time.Hour).Unix(), now.Add(-Weeks*7*24*time.Hour).Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var ago int64
		var recent bool
		var articles, opened int
		if err := rows.Scan(&id, &ago, &recent, &articles, &opened); err != nil {
			return nil, err
		}
		st := stats[id]
		w := Weeks - 1 - int(ago)
		if st == nil || w < 0 {
			continue
		}
		st.Weeks[w] += articles
		st.Opened[w] += opened
		if recent {
			st.Articles30 += articles
			st.Opened30 += opened
		}
	}
	return stats, rows.Err()
}
