package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Notice is something told to the person's devices: what a watcher found, an article of a source that notifies, or
// several of them. The browsers are sent it; the phone apps ask for those they have not had, so it is kept for a while.
type Notice struct {
	ID              int64
	Watcher, Source string
	Item            int64 // the newest article it tells of
	More            int   // how many others
	Title, Body     string
}

// AddNotice keeps a notice for the phone apps, and forgets those made before old.
func (s *Store) AddNotice(ctx context.Context, n *Notice, now, old time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM notices WHERE made_at < ?", old.Unix()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO notices (watcher, source, item, more, title, body, made_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			n.Watcher, n.Source, n.Item, n.More, n.Title, n.Body, now.Unix())
		return err
	})
}

// Notices lists the notices after one, the oldest first, and the number of the last made. It leaves out what the person has
// seen since, and all but the last of each watcher, which stands for those before it.
func (s *Store) Notices(ctx context.Context, after int64) (list []Notice, upTo int64, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT coalesce((SELECT seq FROM sqlite_sequence WHERE name = 'notices'), 0)").Scan(&upTo)
	if err != nil {
		return nil, 0, err
	}
	rows, err := s.rd.QueryContext(ctx, `SELECT n.id, n.watcher, n.source, n.item, n.more, n.title, n.body FROM notices n
		LEFT JOIN item_states st ON st.item_id = n.item
		WHERE n.id > ? AND n.id <= ? AND iif(n.watcher = '',
			coalesce(st.read_at, 0) = 0,
			EXISTS (SELECT 1 FROM watchers w WHERE w.id = n.watcher AND w.seen_id < n.item)
			AND NOT EXISTS (SELECT 1 FROM notices l WHERE l.watcher = n.watcher AND l.id > n.id))
		ORDER BY n.id`, after, upTo)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var n Notice
		if err := rows.Scan(&n.ID, &n.Watcher, &n.Source, &n.Item, &n.More, &n.Title, &n.Body); err != nil {
			return nil, 0, err
		}
		list = append(list, n)
	}
	return list, upTo, rows.Err()
}

// WidgetDevice is the id of the device of the phone app that holds this widget's key; ErrNotFound when the person did not
// allow it to be notified.
func (s *Store) WidgetDevice(ctx context.Context, key string) (string, error) {
	var id string
	err := s.rd.QueryRowContext(ctx, `SELECT d.id FROM push_devices d JOIN widget_keys k ON k.session = d.session
		WHERE k.hash = ? AND d.app`, hash(key)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// NotifySource sets whether each new article of a source is told to the person's devices, from now on. One not fetched
// yet starts after its first fetch, which brings what was there before.
func (s *Store) NotifySource(ctx context.Context, sourceID string, on bool) error {
	return affected(s.db.ExecContext(ctx, `UPDATE subscriptions SET notify = ?1, notify_from = CASE WHEN notify = ?1 THEN notify_from
		WHEN EXISTS (SELECT 1 FROM sources s WHERE s.id = ?2 AND s.url LIKE 'http%' AND s.last_fetch = 0) THEN -1
		ELSE (SELECT coalesce(max(id), 0) FROM items) END WHERE source_id = ?2`, on, sourceID))
}

// ToldSource is a source that notifies and has new articles: those after From, up to Newest. From is -1 when it was not
// fetched before.
type ToldSource struct {
	ID, Name     string
	From, Newest int64
}

// SourcesToTell lists the sources that notify and have articles nobody was told of.
func (s *Store) SourcesToTell(ctx context.Context) ([]ToldSource, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT * FROM (SELECT s.id, coalesce(nullif(sub.title, ''), s.title), sub.notify_from AS told,
			coalesce((SELECT max(i.id) FROM items i WHERE i.source_id = s.id), 0) AS newest
		FROM subscriptions sub JOIN sources s ON s.id = sub.source_id
		WHERE sub.notify AND (sub.notify_from >= 0 OR s.last_fetch > 0) AND s.url NOT IN (?, ?)) WHERE newest > told`, SavedSourceURL, WebSourceURL)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []ToldSource
	for rows.Next() {
		var t ToldSource
		if err := rows.Scan(&t.ID, &t.Name, &t.From, &t.Newest); err != nil {
			return nil, err
		}
		all = append(all, t)
	}
	return all, rows.Err()
}

// SourceTold says that the articles of a source up to upTo were told.
func (s *Store) SourceTold(ctx context.Context, sourceID string, upTo int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET notify_from = max(notify_from, ?) WHERE source_id = ?", upTo, sourceID)
	return err
}
