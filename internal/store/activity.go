package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"
)

// Activity is what the statistics are counted from (OpenSpec: statistics): for each hour, how many times each kind of
// thing happened. It is kept apart because articles go (KeepItems) and what was read of them must not go with them. It
// never holds a title, a search or a question: only numbers, a source's id, a tool's name, a model's name.

// Kinds of activity. Key says what each is told apart by.
const (
	// ActArrived: new articles, by source. The archive a source brings when first followed is not news: only what
	// was published in the freshFor before it was fetched counts.
	ActArrived = "arrived"
	// ActOpened: articles opened for the first time, by source; the amount is the minutes they take to read.
	ActOpened = "opened"
	// ActChosen: articles put among the five, by who chose them; ActChosenOpened: those of them opened, by source.
	ActChosen       = "chosen"
	ActChosenOpened = "chosen_opened"
	// ActSearch, ActAsk and ActKnow: searches, questions to the articles and to the memory, by where they came from:
	// app, api, cli or mcp.
	ActSearch = "search"
	ActAsk    = "ask"
	ActKnow   = "know"
	// ActTool: tools called by agents, by tool.
	ActTool = "tool"
	// ActModelIn and ActModelOut: requests to the AI model, by "task model"; the amount is the tokens in and out.
	ActModelIn  = "ai_in"
	ActModelOut = "ai_out"
	// ActFetch: sources asked for what is new, "ok" or "failed".
	ActFetch = "fetch"
	// actSize: the bytes of the database, once a day; n is the size, not a count.
	actSize = "size"
)

// freshFor is how old an article can be when it is fetched and still count as arrived.
const freshFor = 48 * time.Hour

// activityTable is migration 21, with what the articles still here tell of the past.
const activityTable = `CREATE TABLE activity ( -- what happened in each hour, in numbers: the statistics
	  hour INTEGER NOT NULL, -- hours since 1970, UTC
	  kind TEXT NOT NULL,
	  key TEXT NOT NULL DEFAULT '', -- what the kind is told apart by, such as the source
	  n INTEGER NOT NULL,
	  amount INTEGER NOT NULL DEFAULT 0, -- minutes or tokens
	  PRIMARY KEY (hour, kind, key)
	) STRICT, WITHOUT ROWID;
	INSERT INTO activity (hour, kind, key, n) SELECT fetched_at / 3600, 'arrived', source_id, count(*) FROM items
	  WHERE published >= fetched_at - 172800 GROUP BY 1, 3;
	INSERT INTO activity (hour, kind, key, n, amount) SELECT st.opened_at / 3600, 'opened', i.source_id, count(*),
	  sum(max(1, length(i.content) / 7 / 230)) FROM item_states st JOIN items i ON i.id = st.item_id
	  WHERE st.opened_at > 0 GROUP BY 1, 3;`

func hourOf(t time.Time) int64 { return t.Unix() / 3600 }

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func note(ctx context.Context, db execer, now time.Time, kind, key string, n int, amount int64) error {
	_, err := db.ExecContext(ctx, `INSERT INTO activity (hour, kind, key, n, amount) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET n = n + excluded.n, amount = amount + excluded.amount`, hourOf(now), kind, key, n, amount)
	return err
}

// Note adds to the activity of the hour of now.
func (s *Store) Note(ctx context.Context, now time.Time, kind, key string, n int, amount int64) error {
	return note(ctx, s.db, now, kind, key, n, amount)
}

// NoteSize keeps the size of the database, one number a day.
func (s *Store) NoteSize(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO activity (hour, kind, key, n) VALUES (?, ?, '', ?)
		ON CONFLICT DO UPDATE SET n = excluded.n`, now.Unix()/86400*24, actSize, size(filepath.Join(s.dir, File)))
	return err
}

// Opened notes that a person opened an item, which tells suggestions what they read. The first time counts in the
// statistics.
func (s *Store) Opened(ctx context.Context, itemID int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		var source string
		var before, minutes int64
		var chosen bool
		if err := tx.QueryRowContext(ctx, `SELECT i.source_id, max(1, length(`+itemContent+`) / 7 / 230), coalesce(st.opened_at, 0),
			EXISTS (SELECT 1 FROM picks WHERE item_id = i.id)
			FROM items i LEFT JOIN item_states st ON st.item_id = i.id `+itemPage+` WHERE i.id = ?`, itemID).Scan(&source, &minutes, &before, &chosen); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, opened_at, touched_at) VALUES (?1, ?2, ?2)
			ON CONFLICT DO UPDATE SET opened_at = excluded.opened_at, touched_at = excluded.touched_at`, itemID, now.Unix()); err != nil || before > 0 {
			return err
		}
		if chosen {
			if err := note(ctx, tx, now, ActChosenOpened, source, 1, 0); err != nil {
				return err
			}
		}
		return note(ctx, tx, now, ActOpened, source, 1, minutes)
	})
}

// Happened is how many times something happened: in an hour, or, by key, in a span of time.
type Happened struct {
	Hour      int64 // since 1970, UTC
	Kind, Key string
	N, Amount int64
}

// At is the start of the hour.
func (h Happened) At() time.Time { return time.Unix(h.Hour*3600, 0) }

func (s *Store) happened(ctx context.Context, query string, args ...any) ([]Happened, error) {
	rows, err := s.rd.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Happened
	for rows.Next() {
		var h Happened
		if err := rows.Scan(&h.Hour, &h.Kind, &h.Key, &h.N, &h.Amount); err != nil {
			return nil, err
		}
		all = append(all, h)
	}
	return all, rows.Err()
}

// ActivityByHour is what happened from a time until just before another, by hour and kind.
func (s *Store) ActivityByHour(ctx context.Context, from, to time.Time) ([]Happened, error) {
	return s.happened(ctx, `SELECT hour, kind, '', sum(n), sum(amount) FROM activity WHERE hour >= ? AND hour < ? AND kind <> 'size'
		GROUP BY hour, kind`, hourOf(from), hourOf(to))
}

// ActivityByKey is what happened from a time until another, by kind and key, most often first.
func (s *Store) ActivityByKey(ctx context.Context, from, to time.Time) ([]Happened, error) {
	return s.happened(ctx, `SELECT 0, kind, key, sum(n), sum(amount) FROM activity WHERE hour >= ? AND hour < ? AND kind <> 'size'
		GROUP BY kind, key ORDER BY sum(n) DESC, key`, hourOf(from), hourOf(to))
}

// Sizes is the size of the database, day by day, since a time.
func (s *Store) Sizes(ctx context.Context, from time.Time) ([]Happened, error) {
	return s.happened(ctx, "SELECT hour, kind, key, n, amount FROM activity WHERE kind = 'size' AND hour >= ? ORDER BY hour", hourOf(from))
}

// Counted are the numbers that the person's own things tell, which stay: they need no activity.
type Counted struct {
	// First is the first hour of any activity, or the first thing kept; zero when there is none.
	First time.Time
	// KeptAt are when each thing kept was kept, oldest first.
	KeptAt []time.Time
	// Marks and Notes are all the highlights and notes; FreshMarks are the highlights of the period; Echoes the new
	// articles found in the period that follow up something kept.
	Marks, Notes, FreshMarks, Echoes int
	// More and Less are the corrections of the five in the period.
	More, Less int
	// Newsletters are those followed; Letters those that arrived in the period.
	Newsletters, Letters int
	// Sent and Done are the articles sent to OpenTodo in the period, and those done there.
	Sent, Done int
}

// Count reads them for a period.
func (s *Store) Count(ctx context.Context, from time.Time) (Counted, error) {
	var c Counted
	var first int64
	since := from.Unix()
	if err := s.rd.QueryRowContext(ctx, `SELECT
		coalesce(min((SELECT coalesce(min(hour) * 3600, 9000000000000000) FROM activity), (SELECT coalesce(min(kept_at), 9000000000000000) FROM memory WHERE imported_at = 0)), 0),
		(SELECT count(*) FROM marks), (SELECT count(*) FROM marks WHERE note <> '') + (SELECT count(*) FROM memory WHERE note <> ''),
		(SELECT count(*) FROM marks WHERE created_at >= ?1),
		(SELECT count(DISTINCT item_id) FROM memory_echoes WHERE found_at >= ?1),
		(SELECT count(*) FROM pick_feedback WHERE at >= ?1 AND more = 1), (SELECT count(*) FROM pick_feedback WHERE at >= ?1 AND more = 0),
		(SELECT count(*) FROM mail_senders WHERE source_id IS NOT NULL),
		(SELECT coalesce(sum(a.n), 0) FROM activity a JOIN sources s ON s.id = a.key WHERE a.kind = 'arrived' AND a.hour >= ?2 AND s.url LIKE 'mail:%'),
		(SELECT count(*) FROM otd_tasks WHERE sent_at >= ?1), (SELECT count(*) FROM otd_tasks WHERE sent_at >= ?1 AND closed_by = 'opentodo')`,
		since, hourOf(from)).Scan(&first, &c.Marks, &c.Notes, &c.FreshMarks, &c.Echoes, &c.More, &c.Less, &c.Newsletters, &c.Letters, &c.Sent, &c.Done); err != nil {
		return c, err
	}
	if first < 9e15 {
		c.First = time.Unix(first, 0)
	}
	rows, err := s.rd.QueryContext(ctx, "SELECT kept_at FROM memory ORDER BY kept_at")
	if err != nil {
		return c, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var at int64
		if err := rows.Scan(&at); err != nil {
			return c, err
		}
		c.KeptAt = append(c.KeptAt, time.Unix(at, 0))
	}
	return c, rows.Err()
}

// Subject is a category of the memory, with how many things it holds and how many of them were kept in the period.
type Subject struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
	Fresh    int    `json:"fresh"`
}

// Subjects are what the memory speaks of, most first; an empty category is what has no place yet.
func (s *Store) Subjects(ctx context.Context, from time.Time) ([]Subject, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT category, count(*), count(*) FILTER (WHERE kept_at >= ?) FROM memory
		GROUP BY category ORDER BY count(*) DESC, category`, from.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := []Subject{}
	for rows.Next() {
		var t Subject
		if err := rows.Scan(&t.Category, &t.Count, &t.Fresh); err != nil {
			return nil, err
		}
		all = append(all, t)
	}
	return all, rows.Err()
}

func pickedBefore(ctx context.Context, tx *sql.Tx) (map[int64]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT item_id FROM picks")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	before := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		before[id] = true
	}
	return before, rows.Err()
}

// NoteAll adds many things that happened at once: the sample reading of the demo.
func (s *Store) NoteAll(ctx context.Context, all []Happened) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, h := range all {
			if err := note(ctx, tx, h.At(), h.Kind, h.Key, int(h.N), h.Amount); err != nil {
				return err
			}
		}
		return nil
	})
}
