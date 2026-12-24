package store

import (
	"context"
	"os"
	"path/filepath"
	"time"
)

// Measures are the sizes and queues of the database, for whoever runs the server.
type Measures struct {
	// Bytes is the size of the database file, WALBytes of its write-ahead log; FreeBytes is the part of the file that
	// deleted rows left, used again before it grows.
	Bytes, WALBytes, FreeBytes int64
	Articles, Kept             int
	// Sources are those followed that are fetched (newsletters and saved pages are not); Failing are those whose last fetch failed;
	// Due are those whose time has come, and Lag is how long the first of them has waited.
	Sources, Failing, Due int
	Lag                   time.Duration
	Writer, Reader        Waits
}

// Waits are how often, and how long in all, something waited for a connection.
type Waits struct {
	Count int64
	Took  time.Duration
}

const fetched = ` FROM sources s WHERE s.url LIKE 'http%' AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = s.id)`

// Measure reads them.
func (s *Store) Measure(ctx context.Context, now time.Time) (Measures, error) {
	var m Measures
	var free, page, first int64
	for _, q := range []struct {
		sql  string
		args []any
		to   []any
	}{
		{"SELECT (SELECT freelist_count FROM pragma_freelist_count), (SELECT page_size FROM pragma_page_size)", nil, []any{&free, &page}},
		{"SELECT (SELECT count(*) FROM items), (SELECT count(*) FROM memory)", nil, []any{&m.Articles, &m.Kept}},
		{`SELECT count(*), count(*) FILTER (WHERE s.failures > 0), count(*) FILTER (WHERE s.next_fetch <= ?1),
			coalesce(min(s.next_fetch), ?1)` + fetched, []any{now.Unix()}, []any{&m.Sources, &m.Failing, &m.Due, &first}},
	} {
		if err := s.rd.QueryRowContext(ctx, q.sql, q.args...).Scan(q.to...); err != nil {
			return m, err
		}
	}
	m.FreeBytes = free * page
	if first > 0 { // 0 is a source just added, which has not waited
		m.Lag = max(0, now.Sub(time.Unix(first, 0)))
	}
	m.Bytes, m.WALBytes = size(filepath.Join(s.dir, File)), size(filepath.Join(s.dir, File+"-wal"))
	w, r := s.db.Stats(), s.rd.Stats()
	m.Writer, m.Reader = Waits{w.WaitCount, w.WaitDuration}, Waits{r.WaitCount, r.WaitDuration}
	return m, nil
}

func size(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return st.Size()
}

// Troubled is a source that cannot be fetched.
type Troubled struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Failures int       `json:"failures"`
	Error    string    `json:"error"`
	Next     time.Time `json:"nextFetch"`
}

// TroubledSources are the followed sources that fail, those that failed most often first.
func (s *Store) TroubledSources(ctx context.Context, most int) ([]Troubled, error) {
	// #nosec G202 -- fetched is fixed SQL
	rows, err := s.rd.QueryContext(ctx, "SELECT s.id, s.title, s.url, s.failures, s.last_error, s.next_fetch"+fetched+
		" AND s.failures > 0 ORDER BY s.failures DESC, s.id LIMIT ?", most)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Troubled{}
	for rows.Next() {
		var t Troubled
		var next int64
		if err := rows.Scan(&t.ID, &t.Name, &t.URL, &t.Failures, &t.Error, &next); err != nil {
			return nil, err
		}
		t.Next = time.Unix(next, 0)
		all = append(all, t)
	}
	return all, rows.Err()
}
