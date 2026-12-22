package store

import (
	"context"
	"database/sql"
	"errors"
)

// savedVersion is the migration after which keepSaved runs.
const savedVersion = 27

// keepSaved copies the articles saved before 27, when saving and keeping were two things, into the memory, each with
// the day it was saved, and drops the column that said so. What was kept already stays as it is. The copies are not
// placed yet, wait for the person to order the memory (an AI would cost), and are not sent to OpenTodo. It is written
// for the tables as they are at 27: later migrations do not change it.
func keepSaved(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `SELECT st.item_id FROM item_states st WHERE st.saved_at > 0
		AND NOT EXISTS (SELECT 1 FROM memory m WHERE m.item_id = st.item_id AND m.item_id > 0) ORDER BY st.saved_at, st.item_id`)
	if err != nil {
		return err
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return errors.Join(err, rows.Close())
		}
		ids = append(ids, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range ids { // one at a time: their texts together may be large
		var html, summary string
		if err := tx.QueryRowContext(ctx, `SELECT coalesce(nullif(p.content, ''), i.content), i.summary FROM items i
			LEFT JOIN item_pages p ON p.item_id = i.id WHERE i.id = ?`, id).Scan(&html, &summary); err != nil {
			return err
		}
		text := keptText(html, summary)
		res, err := tx.ExecContext(ctx, `INSERT INTO memory (item_id, url, title, author, source, published, content, text,
			kept_at, ordered_at, from_saved) SELECT i.id, i.url, i.title, i.author, coalesce(nullif(sub.title, ''), s.title, ''),
			i.published, ?, ?, st.saved_at, st.saved_at, 1 FROM items i JOIN item_states st ON st.item_id = i.id
			JOIN sources s ON s.id = i.source_id LEFT JOIN subscriptions sub ON sub.source_id = i.source_id WHERE i.id = ?`,
			html, text, id)
		if err != nil {
			return err
		}
		kept, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO memory_fts (rowid, title, body, marks)
			SELECT id, title, text, '' FROM memory WHERE id = ?`, kept); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "DROP INDEX item_states_saved; ALTER TABLE item_states DROP COLUMN saved_at")
	return err
}
