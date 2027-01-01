package store

import (
	"context"
	"encoding/hex"
	"hash/fnv"
	"io"
	"strconv"
	"time"
)

// How much a device keeps to read without a network.
const (
	OfflineArticles = 300
	OfflineKept     = 500
)

// Copy names something a device keeps a copy of. Version changes when what is read changes, so that the device takes
// again only what is new.
type Copy struct {
	ID      int64  `json:"id"`
	Version string `json:"version"`
}

// Offline is what a device keeps to read without a network.
type Offline struct {
	// Articles are, in this order, the five of today, those put off, and the unread of the last WholeDays of Sources,
	// newest first.
	Articles []Copy `json:"articles"`
	// Kept are the things kept last.
	Kept []Copy `json:"kept"`
	// Sources are those the person wants whole as soon as they arrive.
	Sources []string `json:"sources"`
}

func versionOf(parts ...string) string {
	h := fnv.New64a()
	for _, p := range parts {
		_, _ = io.WriteString(h, strconv.Itoa(len(p))+":"+p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Offline lists what a device keeps to read without a network, most wanted first.
func (s *Store) Offline(ctx context.Context, now time.Time) (*Offline, error) {
	o := &Offline{Articles: []Copy{}, Kept: []Copy{}, Sources: []string{}}
	err := s.each(ctx, func(scan func(...any) error) error {
		var id int64
		var title, content string
		if err := scan(&id, &title, &content); err != nil {
			return err
		}
		o.Articles = append(o.Articles, Copy{id, versionOf(title, content)})
		return nil
	}, `SELECT i.id, i.title, `+itemContent+` FROM (SELECT id, min(rank) AS rank FROM (
		  SELECT item_id AS id, 0 AS rank FROM picks
		  UNION ALL SELECT item_id, 0 FROM front_picks
		  UNION ALL SELECT item_id, 1 FROM item_states WHERE later_at > 0 AND read_at = 0
		  UNION ALL SELECT * FROM (SELECT i.id, 2 FROM items i `+itemJoins+`
		    WHERE sub.pages = 'always' AND i.published >= ? AND `+listedNow+` ORDER BY i.published DESC, i.id DESC LIMIT ?)
		) GROUP BY id) w JOIN items i ON i.id = w.id `+itemJoins+`
		WHERE `+visible+` ORDER BY w.rank, i.published DESC, i.id DESC LIMIT ?`, wholeSince(now), now.Unix(), OfflineArticles, OfflineArticles)
	if err != nil {
		return nil, err
	}
	err = s.each(ctx, func(scan func(...any) error) error {
		var id int64
		var title, content, category, note, marks string
		if err := scan(&id, &title, &content, &category, &note, &marks); err != nil {
			return err
		}
		o.Kept = append(o.Kept, Copy{id, versionOf(title, content, category, note, marks)})
		return nil
	}, `SELECT m.id, m.title, m.content, m.category, m.note,
		coalesce((SELECT json_group_array(json_array(k.id, k.quote, k.at, k.note)) FROM marks k WHERE k.memory_id = m.id), '')
		FROM memory m ORDER BY m.kept_at DESC, m.id DESC LIMIT ?`, OfflineKept)
	if err != nil {
		return nil, err
	}
	err = s.each(ctx, func(scan func(...any) error) error {
		var id string
		if err := scan(&id); err != nil {
			return err
		}
		o.Sources = append(o.Sources, id)
		return nil
	}, "SELECT source_id FROM subscriptions WHERE pages = 'always' ORDER BY source_id")
	return o, err
}

// each runs a query and gives every row to row.
func (s *Store) each(ctx context.Context, row func(scan func(...any) error) error, query string, args ...any) error {
	rows, err := s.rd.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := row(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}
