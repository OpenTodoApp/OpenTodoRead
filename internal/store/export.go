package store

import (
	"context"
	"database/sql"
	"errors"
)

// Exported is one kept thing as an export gives it: everything about it, its plain text and every highlight.
type Exported struct {
	Kept
	Text string `json:"text"`
}

// ExportMemory gives each kept thing, oldest first, with its content, text and every highlight, to each. It
// reads in pages, so that years of memory are never all in memory at once; after is the id to start after, and since a
// MemoryCursor: only what changed after it, 0 for everything.
func (s *Store) ExportMemory(ctx context.Context, since, after int64, limit int, each func(Exported) error) (last int64, err error) {
	if limit <= 0 {
		limit = 1 << 30
	}
	for limit > 0 {
		page := min(limit, 100)
		got, err := s.exportPage(ctx, since, after, page)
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

// MemoryCursor is where the changes of the memory are now. Read before an export, so that what changes meanwhile is in
// the next one.
func (s *Store) MemoryCursor(ctx context.Context) (n int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT n FROM memory_clock").Scan(&n)
	return n, err
}

// MemoryGone lists what is no longer kept since a cursor.
func (s *Store) MemoryGone(ctx context.Context, since int64) ([]int64, error) {
	gone := []int64{}
	rows, err := s.rd.QueryContext(ctx, "SELECT id FROM memory_gone WHERE changed > ? ORDER BY id", since)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		gone = append(gone, id)
	}
	return gone, rows.Err()
}

func (s *Store) exportPage(ctx context.Context, since, after int64, limit int) ([]Exported, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+keptColumns+`, m.content, m.text FROM memory m
		WHERE m.id > ? AND m.changed > ? ORDER BY m.id LIMIT ?`, after, since, limit)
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
	marks, err := s.rd.QueryContext(ctx, "SELECT "+markColumns+` FROM marks k
		WHERE k.memory_id BETWEEN ? AND ? ORDER BY k.memory_id, k.at, k.id`,
		all[0].ID, all[len(all)-1].ID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = marks.Close() }()
	for marks.Next() {
		mk, err := scanMark(marks)
		if err != nil {
			return nil, err
		}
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
