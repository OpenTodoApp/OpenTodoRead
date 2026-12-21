package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Exported is one kept thing as an export gives it: everything about it, its plain text and every highlight.
type Exported struct {
	Kept
	Text string `json:"text"`
}

// ExportMemory gives each thing userID kept, oldest first, with its content, text and every highlight, to each. It
// reads in pages, so that years of memory are never all in memory at once; after is the id to start after.
func (s *Store) ExportMemory(ctx context.Context, userID string, after int64, limit int, each func(Exported) error) (last int64, err error) {
	if limit <= 0 {
		limit = 1 << 30
	}
	for limit > 0 {
		page := min(limit, 100)
		got, err := s.exportPage(ctx, userID, after, page)
		if err != nil {
			return after, err
		}
		for _, e := range got {
			if err := each(e); err != nil {
				return after, err
			}
			after = e.ID
		}
		limit -= len(got)
		if len(got) < page {
			break
		}
	}
	return after, nil
}

func (s *Store) exportPage(ctx context.Context, userID string, after int64, limit int) ([]Exported, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+keptColumns+`, m.content, m.text FROM memory m
		WHERE m.user_id = ? AND m.id > ? ORDER BY m.id LIMIT ?`, userID, after, limit)
	if err != nil {
		return nil, err
	}
	var all []Exported
	byID := map[int64]int{}
	for rows.Next() {
		var e Exported
		var text string
		k, err := scanKept(scanWith{rows, &text}, &e.Content)
		if err != nil {
			_ = rows.Close()
			return nil, err
		}
		content := e.Content
		e.Kept, e.Kept.Content, e.Text = *k, content, text
		e.Marks = []Mark{}
		byID[e.ID] = len(all)
		all = append(all, e)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(all) == 0 {
		return all, err
	}
	marks, err := s.rd.QueryContext(ctx, `SELECT k.id, k.quote, k.at, k.note, k.created_at, k.memory_id FROM marks k
		JOIN memory m ON m.id = k.memory_id WHERE m.user_id = ? AND k.memory_id BETWEEN ? AND ? ORDER BY k.memory_id, k.at, k.id`,
		userID, all[0].ID, all[len(all)-1].ID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = marks.Close() }()
	for marks.Next() {
		var mk Mark
		var at int64
		if err := marks.Scan(&mk.ID, &mk.Quote, &mk.At, &mk.Note, &at, &mk.Kept); err != nil {
			return nil, err
		}
		mk.When = time.Unix(at, 0)
		if i, ok := byID[mk.Kept]; ok {
			all[i].Marks = append(all[i].Marks, mk)
		}
	}
	return all, marks.Err()
}

// scanWith scans the columns of keptColumns and content, then one more into extra.
type scanWith struct {
	rows  *sql.Rows
	extra *string
}

func (s scanWith) Scan(dest ...any) error { return s.rows.Scan(append(dest, s.extra)...) }
