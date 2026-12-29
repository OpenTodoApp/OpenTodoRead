package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Watchers that look on the whole web too (OpenSpec: watchers, "Watching the web"): what they find are articles of one
// source, which rules, mutes and the five treat as any other.

// WebSourceURL is the address of that source. It is made with the first article, and is never fetched.
const WebSourceURL = "web:"

// MostWebWatchers is how many watchers look on the web at most: with three searches a day each, they stay within what the
// engines give for free in a month.
const MostWebWatchers = 10

// ErrWebWords says that a watcher asks for what the web cannot be searched by, and ErrWebMost that enough look there.
var (
	ErrWebWords = errors.New("words for the web")
	ErrWebMost  = errors.New("too many watchers of the web")
)

// webAble says whether the web can be searched for q: it names something, and asks of a page nothing but words and the
// sites to leave out.
func webAble(q words.Query) bool {
	asks := false
	for _, t := range q {
		switch {
		case t.Filter != nil && !(t.Not && t.Filter.Field == "site"), t.Field == "source":
			return false
		case t.Filter == nil && !t.Not:
			asks = true
		}
	}
	return asks
}

// WebRoom says whether one more watcher, beside the one with this id, may look on the web.
func (s *Store) WebRoom(ctx context.Context, id string) error {
	var n int
	if err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM watchers WHERE web AND id != ?", id).Scan(&n); err != nil {
		return err
	}
	if n >= MostWebWatchers {
		return ErrWebMost
	}
	return nil
}

// WatchersOfWeb lists the watchers that look on the web and last did up to then.
func (s *Store) WatchersOfWeb(ctx context.Context, before time.Time) ([]Watcher, error) {
	return s.watchers(ctx, "WHERE web AND web_at <= ? ORDER BY web_at, created_at", before.Unix())
}

// LookedOnWeb says that a watcher looks on the web at now, and what went wrong if anything did.
func (s *Store) LookedOnWeb(ctx context.Context, id, problem string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE watchers SET web_at = ?, web_problem = ? WHERE id = ?", now.Unix(), problem, id)
	return err
}

// LookAgain has the watchers that could not look on the web try again: the engine changed.
func (s *Store) LookAgain(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE watchers SET web_at = 0 WHERE web AND web_problem != ''")
	return err
}

// webSum stands for an address among those a watcher was given: what an engine answers is not kept.
func webSum(address string) []byte {
	sum := sha256.Sum256([]byte(address))
	return sum[:]
}

// WebSeen says whether a watcher was given the page at address before.
func (s *Store) WebSeen(ctx context.Context, watcherID, address string) (bool, error) {
	var n int
	err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM web_seen WHERE watcher_id = ? AND sum = ?", watcherID, webSum(address)).Scan(&n)
	return n > 0, err
}

// SeeWeb notes that a watcher was given the page at an address, and the article it became, or 0.
func (s *Store) SeeWeb(ctx context.Context, watcherID, address string, itemID int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO web_seen (watcher_id, sum, item_id, seen_at) SELECT id, ?, ?, ? FROM watchers WHERE id = ?
		ON CONFLICT DO UPDATE SET item_id = max(item_id, excluded.item_id), seen_at = excluded.seen_at`, webSum(address), itemID, now.Unix(), watcherID)
	return err
}

// ForgetWebSeen forgets the pages seen before then: no engine gives them any more.
func (s *Store) ForgetWebSeen(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM web_seen WHERE seen_at < ? AND item_id NOT IN (SELECT id FROM items)", before.Unix())
	return err
}

// WebSource is the source of what is found on the web, followed; name is what a new one is called.
func (s *Store) WebSource(ctx context.Context, name string, now time.Time) (*Source, error) {
	return s.Subscribe(ctx, WebSourceURL, name, "", "", now)
}

// forgetFinds removes what a watcher found on the web, but for what still answers keep, another watcher found too or the
// person chose. What it turned down is looked at again.
func forgetFinds(ctx context.Context, tx *sql.Tx, watcherID string, keep *Query) error {
	where, args := "", []any{watcherID, watcherID, WebSourceURL}
	if keep != nil {
		from, more := keep.where()
		where, args = " AND id NOT IN (SELECT i.id "+from+")", append(args, more...)
	}
	// #nosec G202 -- fixed conditions of this package; values are parameters
	if _, err := tx.ExecContext(ctx, `DELETE FROM items WHERE id IN (SELECT item_id FROM web_seen WHERE watcher_id = ?)
		AND id NOT IN (SELECT item_id FROM web_seen WHERE watcher_id != ?)
		AND source_id IN (SELECT id FROM sources WHERE url = ?) AND id NOT IN (SELECT item_id FROM queue)
		AND NOT `+chosen("items.id")+where, args...); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM web_seen WHERE watcher_id = ? AND item_id NOT IN (SELECT id FROM items)", watcherID)
	return err
}

// closeWeb removes the source of what is found on the web once no watcher looks there and nothing is left in it.
func closeWeb(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM sources WHERE url = ? AND NOT EXISTS (SELECT 1 FROM watchers WHERE web)
		AND NOT EXISTS (SELECT 1 FROM items WHERE source_id = sources.id)`, WebSourceURL)
	return err
}

// WebFind is what a watcher found on the web, as its words and the page say: On says that q is about a page.
func WebFind(q words.Query, title, author, text, address string) bool {
	for _, t := range q {
		var has bool
		switch {
		case t.Filter != nil:
			for _, site := range t.Filter.Values {
				has = has || words.OnSite(address, site)
			}
		case t.Field == "title":
			has = words.Has(title, t.Phrase(), false)
		case t.Field == "author":
			has = words.Has(author, t.Phrase(), false)
		default:
			// Whole words, though a list also takes the start of one: "AI" is not "air" on the whole web.
			has = words.Has(strings.Join([]string{title, author, text}, "\n"), t.Phrase(), false)
		}
		if has == t.Not {
			return false
		}
	}
	return true
}
