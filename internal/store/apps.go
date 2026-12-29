package store

import (
	"context"
	"time"
)

// What other RSS apps ask through the Google Reader API (internal/server/apps.go): long lists of ids, many articles at
// once, and changes to many articles in one go.

// ItemIDs lists the ids of what q finds, in the order the articles arrived: the last first, or the first when oldest
// is set. past, when not 0, is the last id of the page before.
func (s *Store) ItemIDs(ctx context.Context, q Query, oldest bool, past int64, limit int) ([]int64, error) {
	from, args := q.where()
	order, beyond := "DESC", " AND i.id < ?"
	if oldest {
		order, beyond = "ASC", " AND i.id > ?"
	}
	if past != 0 {
		from += beyond
		args = append(args, past)
	}
	// #nosec G202 -- fixed SQL and the filter of Query.where, whose values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT i.id "+from+" ORDER BY i.id "+order+" LIMIT ?", append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// WholeItems reads articles with their text, those the person may see, by id. The caller keeps ids few: each comes whole.
func (s *Store) WholeItems(ctx context.Context, ids []int64) (map[int64]*Item, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+itemColumns+" FROM items i "+itemJoins+
		" WHERE i.id IN (SELECT value FROM json_each(?)) AND "+visible, idList(ids))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := make(map[int64]*Item, len(ids))
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		all[it.ID] = it
	}
	return all, rows.Err()
}

// Home is where a source belongs: its site, and the folder the person put it in.
type Home struct{ Site, Folder string }

// Homes are those of every source, by id, without counting anything.
func (s *Store) Homes(ctx context.Context) (map[string]Home, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT s.id, s.site_url, coalesce(sub.folder, '') FROM sources s
		LEFT JOIN subscriptions sub ON sub.source_id = s.id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[string]Home{}
	for rows.Next() {
		var id string
		var h Home
		if err := rows.Scan(&id, &h.Site, &h.Folder); err != nil {
			return nil, err
		}
		all[id] = h
	}
	return all, rows.Err()
}

// MarkItems marks articles read or unread, and says how many changed. One marked unread is among the unread again, so
// it is not put off any more either.
func (s *Store) MarkItems(ctx context.Context, ids []int64, read bool, now time.Time) (int64, error) {
	q := `INSERT INTO item_states (item_id, read_at) SELECT i.id, 0 FROM items i ` + itemJoins + `
		WHERE i.id IN (SELECT value FROM json_each(?)) AND (st.read_at > 0 OR st.later_at > 0) AND ` + visible + `
		ON CONFLICT DO UPDATE SET read_at = 0, later_at = 0, later_until = 0`
	args := []any{idList(ids)}
	if read {
		q = `INSERT INTO item_states (item_id, read_at) SELECT i.id, ? FROM items i ` + itemJoins + `
			WHERE i.id IN (SELECT value FROM json_each(?)) AND coalesce(st.read_at, 0) = 0 AND ` + visible + `
			ON CONFLICT DO UPDATE SET read_at = excluded.read_at`
		args = []any{now.Unix(), idList(ids)}
	}
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// MarkFound marks read everything unread that q finds, and says how many.
func (s *Store) MarkFound(ctx context.Context, q Query, now time.Time) (int64, error) {
	q.Unread, q.Now = true, now
	from, args := q.where()
	// #nosec G202 -- the filter of Query.where, whose values are parameters
	res, err := s.db.ExecContext(ctx, "INSERT INTO item_states (item_id, read_at) SELECT i.id, ? "+from+
		" ON CONFLICT DO UPDATE SET read_at = excluded.read_at", append([]any{now.Unix()}, args...)...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ForgetBare takes articles out of the memory, but only those the person did nothing with there: one with a note or a
// highlight, or in a place they chose stays, because taking it out would lose what they made.
func (s *Store) ForgetBare(ctx context.Context, ids []int64) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM memory WHERE item_id > 0 AND item_id IN (SELECT value FROM json_each(?))
		AND note = '' AND (category = '' OR placed_by != '')
		AND NOT EXISTS (SELECT 1 FROM marks k WHERE k.memory_id = memory.id)`, idList(ids))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RenameFolder moves every source of a folder to another, or out of any when to is empty. ErrNotFound when no source is
// in it.
func (s *Store) RenameFolder(ctx context.Context, from, to string) error {
	if err := affected(s.db.ExecContext(ctx, "UPDATE subscriptions SET folder = ? WHERE folder = ? AND folder != ''", to, from)); err != nil {
		return err
	}
	// Its place and what it shows go with it, unless it joins one that has its own.
	_, err := s.db.ExecContext(ctx, "UPDATE OR IGNORE folder_ways SET folder = ? WHERE folder = ? AND ? != ''", to, from, to)
	return err
}
