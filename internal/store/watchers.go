package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Watcher is a person's standing question over what arrives: the words to look for, as search finds them, and or an
// entity. New counts the matches fetched since the person last looked.
type Watcher struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Words    string `json:"words"`
	EntityID int64  `json:"entityId,omitempty"`
	Hook     string `json:"hook,omitempty"`
	Notify   bool   `json:"notify"` // tells the devices the person allowed (push.go)
	// Web says that it looks for articles on the whole web too (webwatch.go), and Lang the language to look in first.
	// WebAt is when it last did, and WebProblem why it could not, as a code of the API.
	Web        bool      `json:"web"`
	Lang       string    `json:"lang,omitempty"`
	WebAt      time.Time `json:"webAt,omitzero"`
	WebProblem string    `json:"webProblem,omitempty"`
	// WebNow says that it is looking there now; the server knows.
	WebNow bool      `json:"webNow,omitempty"`
	New    int       `json:"new"`
	SeenID int64     `json:"-"`
	ToldID int64     `json:"-"`
	ToldAt time.Time `json:"-"`
}

// ErrWatcher says that a watcher is not complete.
var ErrWatcher = errors.New("watcher")

// Check cleans a watcher and says whether it can be kept.
func (w *Watcher) Check() error {
	w.Name, w.Words, w.Hook = strings.TrimSpace(w.Name), strings.TrimSpace(w.Words), strings.TrimSpace(w.Hook)
	if w.Name == "" {
		w.Name = w.Words
	}
	switch {
	case !words.Parse(w.Words).Asks() && w.EntityID == 0: // only what to leave out would find everything else
		return ErrWatcher
	case len(w.Name) > 80, len(w.Words) > 200, len(w.Hook) > 500, w.EntityID < 0:
		return ErrWatcher
	}
	if w.Web && !webAble(words.Parse(w.Words)) {
		return ErrWebWords
	}
	return nil
}

// Query is what the watcher looks for at now.
func (w *Watcher) Query(now time.Time) Query {
	return Query{Search: w.Words, Entity: w.EntityID, Now: now}
}

const watcherColumns = "id, name, words, entity_id, hook, notify, seen_id, told_id, told_at, web, lang, web_at, web_problem"

func scanWatcher(row interface{ Scan(...any) error }) (*Watcher, error) {
	var w Watcher
	var told, web int64
	err := row.Scan(&w.ID, &w.Name, &w.Words, &w.EntityID, &w.Hook, &w.Notify, &w.SeenID, &w.ToldID, &told, &w.Web, &w.Lang, &web, &w.WebProblem)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	w.ToldAt = time.Unix(told, 0)
	if web > 0 {
		w.WebAt = time.Unix(web, 0)
	}
	return &w, err
}

// Watchers lists a person's watchers, oldest first, each with how many matches are new.
// One of filters alone, such as the unread under 10 minutes, is a view and looks for nothing: none is new there.
func (s *Store) Watchers(ctx context.Context, now time.Time) ([]Watcher, error) {
	all, err := s.WatcherNames(ctx)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].EntityID == 0 && !words.Parse(all[i].Words).Names() {
			continue
		}
		if all[i].New, err = s.CountItems(ctx, all[i].NewQuery(now)); err != nil {
			return nil, err
		}
	}
	return all, nil
}

// WatcherNames lists the watchers without looking for what they found: New is 0.
func (s *Store) WatcherNames(ctx context.Context) ([]Watcher, error) {
	return s.watchers(ctx, "ORDER BY created_at, rowid")
}

// NewQuery is what the watcher found since the person last looked.
func (w *Watcher) NewQuery(now time.Time) Query {
	q := w.Query(now)
	q.After = w.SeenID
	return q
}

// UntoldQuery is what the watcher found since it last told someone.
func (w *Watcher) UntoldQuery(now time.Time) Query {
	q := w.Query(now)
	q.After = w.ToldID
	return q
}

// newest is the id of the newest item stored: what comes after it is new.
func (s *Store) newest(ctx context.Context) (int64, error) {
	var id int64
	err := s.rd.QueryRowContext(ctx, "SELECT coalesce(max(id), 0) FROM items").Scan(&id)
	return id, err
}

func (s *Store) watchers(ctx context.Context, where string, args ...any) ([]Watcher, error) {
	// #nosec G202 -- where is a constant of this package; values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT "+watcherColumns+" FROM watchers "+where, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Watcher
	for rows.Next() {
		w, err := scanWatcher(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *w)
	}
	return all, rows.Err()
}

// Watcher reads one of a person's watchers.
func (s *Store) Watcher(ctx context.Context, id string) (*Watcher, error) {
	return scanWatcher(s.rd.QueryRowContext(ctx, "SELECT "+watcherColumns+" FROM watchers WHERE id = ?", id))
}

// AddWatcher keeps a new watcher. What is already there is not new: it starts from now.
func (s *Store) AddWatcher(ctx context.Context, w *Watcher, now time.Time) error {
	if err := w.Check(); err != nil {
		return err
	}
	w.WebAt, w.WebProblem = time.Time{}, ""
	newest, err := s.newest(ctx)
	if err != nil {
		return err
	}
	w.ID, w.SeenID, w.ToldID, w.ToldAt = NewID(), newest, newest, now
	_, err = s.db.ExecContext(ctx, `INSERT INTO watchers (id, name, words, entity_id, hook, notify, created_at, seen_id, told_id, told_at, web, lang)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, w.ID, w.Name, w.Words, w.EntityID, w.Hook, w.Notify, now.Unix(), newest, newest, now.Unix(), w.Web, w.Lang)
	return err
}

// ChangeWatcher keeps a watcher's new name, words, entity, hook, whether it notifies and whether it looks on the web. One
// that told nobody until now, or looks for something else, tells only what comes next. What it found on the web and does
// not look for any more goes, and it looks there again when it has something new to look for.
func (s *Store) ChangeWatcher(ctx context.Context, w *Watcher, now time.Time) error {
	if err := w.Check(); err != nil {
		return err
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := affected(tx.ExecContext(ctx, `UPDATE watchers SET
			told_id = iif((hook = '' AND NOT notify) OR words != ?1 OR entity_id != ?2, (SELECT coalesce(max(id), 0) FROM items), told_id),
			web_at = iif(words != ?1 OR web != ?7, 0, web_at), web_problem = iif(words != ?1 OR web != ?7, '', web_problem),
			words = ?1, entity_id = ?2, name = ?3, hook = ?4, notify = ?5, web = ?7, lang = ?8 WHERE id = ?6`,
			w.Words, w.EntityID, w.Name, w.Hook, w.Notify, w.ID, w.Web, w.Lang)); err != nil {
			return err
		}
		if !w.Web {
			return errors.Join(forgetFinds(ctx, tx, w.ID, nil), closeWeb(ctx, tx))
		}
		q := w.Query(now)
		return forgetFinds(ctx, tx, w.ID, &q)
	})
}

// RemoveWatcher forgets a watcher, and what it alone found on the web.
func (s *Store) RemoveWatcher(ctx context.Context, id string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := forgetFinds(ctx, tx, id, nil); err != nil {
			return err
		}
		if err := affected(tx.ExecContext(ctx, "DELETE FROM watchers WHERE id = ?", id)); err != nil {
			return err
		}
		return closeWeb(ctx, tx)
	})
}

// SeeWatcher says that the person looked at the watcher: its matches are no longer new.
func (s *Store) SeeWatcher(ctx context.Context, id string) error {
	return affected(s.db.ExecContext(ctx, "UPDATE watchers SET seen_id = (SELECT coalesce(max(id), 0) FROM items) WHERE id = ?", id))
}

// WatchersToTell lists the watchers with a hook, or that notify, which last told before then.
func (s *Store) WatchersToTell(ctx context.Context, before time.Time) ([]Watcher, error) {
	return s.watchers(ctx, "WHERE (hook != '' OR notify) AND told_at < ? ORDER BY told_at", before.Unix())
}

// Told says that a watcher told whom it tells, at now, of the items up to upTo.
func (s *Store) Told(ctx context.Context, id string, upTo int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE watchers SET told_id = max(told_id, ?), told_at = ? WHERE id = ?", upTo, now.Unix(), id)
	return err
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
