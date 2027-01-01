package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
)

// One change to many articles, and taking it back (OpenSpec change many-at-once).

// What a Bulk does besides putting articles in a state.
const (
	DoLater   = "later"
	DoSkip    = "skip"
	DoKeep    = "keep"
	DoLabel   = "label"
	DoUnlabel = "unlabel"
	// DoForget is for kept things only.
	DoForget = "forget"
)

// Bulk is one change to many articles.
type Bulk struct {
	IDs []int64
	// Kept are kept things, by their own id, for DoLabel, DoUnlabel and DoForget: what is filed is their article, or the
	// thing itself when it is a page or a book.
	Kept []int64
	// Do is StateNew, StateRead or one of those above.
	Do string
	// Until is when what is put off comes back; zero when the person has time.
	Until time.Time
	// Label is for DoLabel and DoUnlabel, Category for DoKeep.
	Label, Category string
	// Once takes what is skipped together with the articles on the same news.
	Once bool
}

// Undo is what a Bulk took the place of.
type Undo struct {
	ids     []int64
	label   string
	touched []tableRows
	kept    []int64
	placed  []place
	// filed are those placed in label without an article, as they were; gone is what was forgotten.
	filed []place
	now   string // where those filed are now
	gone  *forgotten
}

// place is where something kept was, before its article was taken out of there.
type place struct {
	kept         int64
	category, by string
}

// placesOf are the places, in a collection, of what is kept of ids.
func placesOf(ctx context.Context, tx *sql.Tx, ids []int64, label string) (all []place, err error) {
	// #nosec G202 -- a fixed condition on a fixed column; the collection is a parameter
	rows, err := tx.QueryContext(ctx, "SELECT id, category, placed_by FROM memory WHERE item_id > 0 AND item_id IN (SELECT value FROM json_each(?)) AND "+
		within("category"), append([]any{idList(ids)}, withinArgs(label)...)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var p place
		if err := rows.Scan(&p.kept, &p.category, &p.by); err != nil {
			return nil, err
		}
		all = append(all, p)
	}
	return all, rows.Err()
}

// tableRows are the rows of a table that were about some items, with every column, whatever columns it has.
type tableRows struct {
	table, columns string
	rows           [][]any
	item           int // which column is the item's id
}

// ListIDs are the ids of what q lists, in its order and without its pages, up to most.
func (s *Store) ListIDs(ctx context.Context, q Query, most int) ([]int64, error) {
	q.Before = nil
	from, args := q.where()
	key, keyArgs, way := q.key()
	var list []Item
	// #nosec G202 -- fixed columns and the filter of Query.where, whose values are parameters
	err := s.each(ctx, func(scan func(...any) error) error {
		var it Item
		var at int64
		if err := scan(&it.ID, &at); err != nil {
			return err
		}
		if at > 0 {
			it.TouchedAt = time.Unix(at, 0)
		}
		list = append(list, it)
		return nil
	}, "SELECT i.id, coalesce(st.touched_at, 0) "+from+" ORDER BY "+key+" "+way+", i.id "+way, slices.Concat(args, keyArgs)...)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, min(len(list), most))
	for some := range slices.Chunk(list, max(1, most)) { // so many are often enough, of a list that may be all there is
		folded := map[int64]bool{}
		if q.Once {
			if err := s.WithVersions(ctx, some); err != nil {
				return nil, err
			}
			if folded, err = s.folded(ctx, q, some); err != nil {
				return nil, err
			}
		}
		for i := range some {
			if !folded[some[i].ID] && len(ids) < most {
				ids = append(ids, some[i].ID)
			}
		}
		if len(ids) == most {
			break
		}
	}
	return ids, nil
}

// changes are, for what a Bulk does, the condition that it changes something in item i.
var changes = map[string]string{
	StateNew:  "st.item_id IS NOT NULL",
	StateRead: "NOT (coalesce(st.read_at, 0) > 0 AND " + wasOpened + ")",
	DoLater:   "true",
	DoSkip:    "coalesce(st.read_at, 0) = 0",
	DoKeep:    "NOT " + isKept,
	DoLabel:   "NOT EXISTS (SELECT 1 FROM item_labels l WHERE l.item_id = i.id AND l.label = ?2 AND l.by_ai = 0) AND NOT EXISTS (SELECT 1 FROM memory k WHERE k.item_id = i.id AND k.item_id > 0 AND k.category = ?2 AND k.placed_by = '')",
	DoUnlabel: "EXISTS (SELECT 1 FROM json_each(" + collectionsOf("i.id") + ") l WHERE l.value = ?2 OR (l.value > ?2 || '/' AND l.value < ?2 || '0'))",
}

// ChangeItems makes one change to many articles, and says how many of those named it changed, what they are kept as when
// it keeps them, and how to take it back. What the person cannot see, and what is so already, is left alone.
func (s *Store) ChangeItems(ctx context.Context, b Bulk, now time.Time) (n int, kept map[int64]int64, undo *Undo, err error) {
	if b.Do == DoForget {
		n, undo, err = s.forgetMany(ctx, b.Kept)
		return n, nil, undo, err
	}
	where, ok := changes[b.Do]
	if !ok {
		return 0, nil, nil, ErrState
	}
	if b.Category, err = CleanCategory(b.Category); err != nil {
		return 0, nil, nil, err
	}
	var also []int64
	if b.Once && b.Do == DoSkip {
		if also, err = s.SameNews(ctx, b.IDs); err != nil {
			return 0, nil, nil, err
		}
	}
	undo = &Undo{label: b.Label}
	var last int64 // the newest thing kept before this
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM memory").Scan(&last); err != nil {
			return err
		}
		alone, err := b.withKept(ctx, tx)
		if err != nil {
			return err
		}
		// In the order they were named, which is that of their places in a collection that has one.
		// #nosec G202 -- fixed conditions
		found, err := idsOf(ctx, tx, "SELECT i.id FROM (SELECT value, min(key) AS at FROM json_each(?1) GROUP BY value) j JOIN items i ON i.id = j.value "+
			itemJoins+" WHERE "+visible+" AND ?2 IS NOT NULL AND "+where+" ORDER BY j.at", idList(append(slices.Clone(b.IDs), also...)), b.Label)
		if err != nil {
			return err
		}
		undo.ids = found
		for _, id := range found {
			if slices.Contains(b.IDs, id) {
				n++
			}
		}
		for _, t := range []string{"item_states", "item_labels", "queue"} {
			rows, err := rowsOf(ctx, tx, t, undo)
			if err != nil {
				return err
			}
			undo.touched = append(undo.touched, rows)
		}
		if b.Do == DoUnlabel {
			if undo.placed, err = placesOf(ctx, tx, found, b.Label); err != nil {
				return err
			}
		}
		if b.Do == DoLabel {
			undo.now = b.Label
		}
		if undo.filed, err = fileAlone(ctx, tx, b, alone, now); err != nil {
			return err
		}
		n += len(undo.filed)
		return change(ctx, tx, b, found, now)
	})
	if err != nil || b.Do != DoKeep {
		return n, nil, undo, err
	}
	kept = map[int64]int64{}
	for _, id := range undo.ids {
		it, err := s.Item(ctx, id)
		if errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return n, kept, undo, err
		}
		k, err := s.Keep(ctx, it, b.Category, "", now)
		if err != nil {
			return n, kept, undo, err
		}
		if kept[id] = k.ID; k.ID > last {
			undo.kept = append(undo.kept, k.ID)
		}
	}
	return n, kept, undo, nil
}

// change writes what b does to ids; keeping is done one by one, each with its text.
func change(ctx context.Context, tx *sql.Tx, b Bulk, ids []int64, now time.Time) error {
	const forget = "opened_at = 0, heard = 0, heard_at = 0, place = 0"
	at, list := now.Unix(), idList(ids)
	set := func(columns, values, update string, args ...any) error {
		// #nosec G202 -- fixed columns and values; what changes is a parameter
		_, err := tx.ExecContext(ctx, "INSERT INTO item_states (item_id, "+columns+") SELECT value, "+values+
			" FROM json_each(?1) WHERE true ON CONFLICT DO UPDATE SET "+update, append([]any{list}, args...)...)
		return err
	}
	switch b.Do {
	case StateNew:
		return set("read_at", "0", "read_at = 0, touched_at = 0, later_at = 0, later_until = 0, "+forget)
	case StateRead:
		if err := set("read_at, opened_at, touched_at", "?2, ?2, ?2", "read_at = ?2, opened_at = iif(opened_at > 0, opened_at, ?2), touched_at = ?2, heard = 0", at); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM queue WHERE item_id IN (SELECT value FROM json_each(?))", list)
		return err
	case DoSkip:
		// Many together are cleared away, which is not something done with each: they are not among the recent ones.
		return set("read_at", "?2", "read_at = ?2", at)
	case DoLater:
		until := int64(0)
		if !b.Until.IsZero() {
			until = b.Until.Unix()
		}
		return set("later_at, later_until, touched_at", "?2, ?3, ?2", "later_at = ?2, later_until = ?3, touched_at = ?2, read_at = 0", at, until)
	case DoLabel:
		for _, id := range ids {
			if err := putLabel(ctx, tx, id, b.Label, now); err != nil {
				return err
			}
		}
	case DoUnlabel:
		return takeOut(ctx, tx, ids, b.Label, now)
	}
	return nil
}

// Restore takes a change back: every article is as it was before it. What was kept with it and then written or
// highlighted in stays, because taking it out would lose what the person made.
func (s *Store) Restore(ctx context.Context, u *Undo) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM memory WHERE id IN (SELECT value FROM json_each(?)) AND note = ''
			AND NOT EXISTS (SELECT 1 FROM marks k WHERE k.memory_id = memory.id)`, idList(u.kept)); err != nil {
			return err
		}
		for _, p := range u.placed {
			// Not one the person placed elsewhere meanwhile.
			if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = ?, placed_by = ? WHERE id = ? AND category = ''", p.category, p.by, p.kept); err != nil {
				return err
			}
		}
		for _, p := range u.filed {
			if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = ?, placed_by = ? WHERE id = ? AND category = ?", p.category, p.by, p.kept, u.now); err != nil {
				return err
			}
		}
		if err := u.gone.back(ctx, tx); err != nil {
			return err
		}
		for _, t := range u.touched {
			where, args := u.about(t.table)
			// #nosec G202 -- the names of the tables above, and of their columns
			if _, err := tx.ExecContext(ctx, "DELETE FROM "+t.table+where, args...); err != nil {
				return err
			}
			for _, row := range t.rows {
				// Not of an article that is gone meanwhile.
				// #nosec G202 -- as above
				if _, err := tx.ExecContext(ctx, "INSERT INTO "+t.table+" ("+t.columns+") SELECT ?"+strings.Repeat(", ?", len(row)-1)+
					" WHERE EXISTS (SELECT 1 FROM items WHERE id = ?)", append(slices.Clone(row), row[t.item])...); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// about is the condition of the rows of a table that a change may touch.
func (u *Undo) about(table string) (where string, args []any) {
	where, args = " WHERE item_id IN (SELECT value FROM json_each(?))", []any{idList(u.ids)}
	if table == "item_labels" {
		where, args = where+" AND "+within("label"), append(args, withinArgs(u.label)...)
	}
	return where, args
}

func rowsOf(ctx context.Context, tx *sql.Tx, table string, u *Undo) (t tableRows, err error) {
	where, args := u.about(table)
	// #nosec G202 -- the name of a table of ChangeItems
	rows, err := tx.QueryContext(ctx, "SELECT * FROM "+table+where, args...)
	if err != nil {
		return t, err
	}
	defer func() { _ = rows.Close() }()
	columns, err := rows.Columns()
	if err != nil {
		return t, err
	}
	t = tableRows{table: table, columns: strings.Join(columns, ", "), item: slices.Index(columns, "item_id")}
	for rows.Next() {
		row, into := make([]any, len(columns)), make([]any, len(columns))
		for i := range row {
			into[i] = &row[i]
		}
		if err := rows.Scan(into...); err != nil {
			return t, err
		}
		t.rows = append(t.rows, row)
	}
	return t, rows.Err()
}

func idsOf(ctx context.Context, tx *sql.Tx, query string, args ...any) (ids []int64, err error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
