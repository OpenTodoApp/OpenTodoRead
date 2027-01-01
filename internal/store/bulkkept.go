package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
)

// Kept things among many (OpenSpec change tidy-up): an article that is kept is filed as the article it is, a page or a
// book by its own place, and any of them can be taken out of the memory and put back as it was.

// withKept adds the articles of b.Kept to b.IDs, and gives those that have none the person can see.
func (b *Bulk) withKept(ctx context.Context, tx *sql.Tx) (alone []int64, err error) {
	if len(b.Kept) == 0 {
		return nil, nil
	}
	rows, err := rowsWhere(ctx, tx, 2, `SELECT m.id, coalesce((SELECT i.id FROM items i `+itemJoins+` WHERE i.id = m.item_id AND m.item_id > 0 AND `+visible+`), 0)
		FROM json_each(?) j JOIN memory m ON m.id = j.value GROUP BY m.id ORDER BY min(j.key)`, idList(b.Kept))
	if err != nil {
		return nil, err
	}
	b.IDs = slices.Clone(b.IDs)
	for _, r := range rows {
		if item := r[1].(int64); item == 0 {
			alone = append(alone, r[0].(int64))
		} else if !slices.Contains(b.IDs, item) {
			b.IDs = append(b.IDs, item)
		}
	}
	return alone, nil
}

// fileAlone puts kept things without an article in a collection, or takes them out, and says where they were.
func fileAlone(ctx context.Context, tx *sql.Tx, b Bulk, ids []int64, now time.Time) (was []place, err error) {
	if len(ids) == 0 {
		return nil, nil
	}
	where, args, to := within("category"), withinArgs(b.Label), ""
	if b.Do == DoLabel {
		where, args, to = "NOT (category = ? AND placed_by = '')", []any{b.Label}, b.Label
	}
	// #nosec G202 -- fixed conditions
	rows, err := rowsWhere(ctx, tx, 3, "SELECT id, category, placed_by FROM memory WHERE id IN (SELECT value FROM json_each(?)) AND "+where, append([]any{idList(ids)}, args...)...)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		p := place{r[0].(int64), r[1].(string), r[2].(string)}
		if _, err := tx.ExecContext(ctx, "UPDATE memory SET category = ?, placed_by = '', ordered_at = ? WHERE id = ?", to, now.Unix(), p.kept); err != nil {
			return nil, err
		}
		was = append(was, p)
	}
	if to != "" && len(was) > 0 {
		return was, ownLabel(ctx, tx, to, now)
	}
	return was, refuseEmptied(ctx, tx, now)
}

// forgotten is what was taken out of the memory: each kept thing with every row about it.
type forgotten struct {
	kept   tableRows
	about  []tableRows // item is which column names the kept thing
	labels [][2]any    // the article and collection of what stayed filed though it is kept no longer
}

// keptTables are the tables whose rows go with a kept thing, by the column that names it.
func keptTables(ctx context.Context, tx *sql.Tx) ([][]any, error) {
	return rowsWhere(ctx, tx, 2, `SELECT t.name, f."from" FROM sqlite_master t, pragma_foreign_key_list(t.name) f
		WHERE t.type = 'table' AND f."table" = 'memory' AND f.on_delete = 'CASCADE' ORDER BY t.name`)
}

func (s *Store) forgetMany(ctx context.Context, ids []int64) (n int, u *Undo, err error) {
	g := &forgotten{}
	list := idList(ids)
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		if g.kept, err = allRows(ctx, tx, "memory", "id", list); err != nil {
			return err
		}
		if n = len(g.kept.rows); n == 0 {
			return nil
		}
		tables, err := keptTables(ctx, tx)
		if err != nil {
			return err
		}
		for _, t := range tables {
			rows, err := allRows(ctx, tx, t[0].(string), t[1].(string), list)
			if err != nil {
				return err
			}
			g.about = append(g.about, rows)
		}
		// Its article stays in the collection it was kept in.
		rows, err := rowsWhere(ctx, tx, 2, `INSERT INTO item_labels (item_id, label, added_at, by_ai)
			SELECT m.item_id, m.category, m.kept_at, m.placed_by != '' FROM memory m JOIN items i ON i.id = m.item_id
			WHERE m.id IN (SELECT value FROM json_each(?)) AND m.item_id > 0 AND m.category != ''
			ON CONFLICT DO NOTHING RETURNING item_id, label`, list)
		if err != nil {
			return err
		}
		for _, r := range rows {
			g.labels = append(g.labels, [2]any{r[0], r[1]})
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM memory WHERE id IN (SELECT value FROM json_each(?))", list)
		return err
	})
	return n, &Undo{gone: g}, err
}

// back puts what was forgotten where it was, with its highlights and notes. What was kept again meanwhile gets them.
func (g *forgotten) back(ctx context.Context, tx *sql.Tx) error {
	if g == nil {
		return nil
	}
	item := slices.Index(strings.Split(g.kept.columns, ", "), "item_id")
	named := map[any]any{} // what each is called now
	for _, row := range g.kept.rows {
		id := row[g.kept.item]
		var there int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM memory WHERE item_id = ? AND item_id > 0", row[item]).Scan(&there)
		if errors.Is(err, sql.ErrNoRows) {
			named[id], err = g.kept.putBack(ctx, tx, row, g.kept.item)
		} else {
			named[id] = there
		}
		if err != nil {
			return err
		}
	}
	for _, t := range g.about {
		own := slices.Index(strings.Split(t.columns, ", "), "id")
		for _, row := range t.rows {
			row = slices.Clone(row)
			row[t.item] = named[row[t.item]]
			if own < 0 || t.table != "marks" {
				if err := t.insert(ctx, tx, row); err != nil {
					return err
				}
			} else if _, err := t.putBack(ctx, tx, row, own); err != nil {
				return err
			}
		}
	}
	for _, l := range g.labels {
		if _, err := tx.ExecContext(ctx, "DELETE FROM item_labels WHERE item_id = ? AND label = ?", l[0], l[1]); err != nil {
			return err
		}
	}
	for _, id := range named {
		if err := reindexKept(ctx, tx, id.(int64)); err != nil {
			return err
		}
	}
	return nil
}

// putBack writes a row again with its id, or with another when that one was given to something else meanwhile.
func (t tableRows) putBack(ctx context.Context, tx *sql.Tx, row []any, id int) (any, error) {
	row = slices.Clone(row)
	var taken bool
	// #nosec G202 -- the name of a table of this store
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM "+t.table+" WHERE id = ?)", row[id]).Scan(&taken); err != nil {
		return nil, err
	}
	if taken {
		row[id] = nil
	}
	if err := t.insert(ctx, tx, row); err != nil {
		return nil, err
	}
	if !taken {
		return row[id], nil
	}
	var now int64
	// #nosec G202 -- as above
	err := tx.QueryRowContext(ctx, "SELECT max(id) FROM "+t.table).Scan(&now)
	return now, err
}

// insert writes a row again, unless what it is about is gone or there is one in its place.
func (t tableRows) insert(ctx context.Context, tx *sql.Tx, row []any) error {
	// #nosec G202 -- the names of a table and its columns, as the database itself gives them
	query, args := "INSERT OR IGNORE INTO "+t.table+" ("+t.columns+") SELECT ?"+strings.Repeat(", ?", len(row)-1)+" WHERE true", slices.Clone(row)
	if item := slices.Index(strings.Split(t.columns, ", "), "item_id"); item >= 0 && t.table != "memory" {
		query, args = query+" AND EXISTS (SELECT 1 FROM items WHERE id = ?)", append(args, row[item])
	}
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

// allRows are the whole rows of a table in which a column is one of ids.
func allRows(ctx context.Context, tx *sql.Tx, table, column, ids string) (t tableRows, err error) {
	names, err := rowsWhere(ctx, tx, 1, "SELECT name FROM pragma_table_info(?) ORDER BY cid", table)
	if err != nil {
		return t, err
	}
	columns := make([]string, len(names))
	for i, n := range names {
		columns[i] = n[0].(string)
	}
	t = tableRows{table: table, columns: strings.Join(columns, ", "), item: slices.Index(columns, column)}
	// #nosec G202 -- names of tables and columns, as the database itself gives them
	t.rows, err = rowsWhere(ctx, tx, len(columns), "SELECT "+t.columns+" FROM "+table+" WHERE "+column+" IN (SELECT value FROM json_each(?)) ORDER BY 1", ids)
	return t, err
}
