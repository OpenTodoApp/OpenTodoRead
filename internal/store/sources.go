package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Source is a feed, or a page without one.
type Source struct {
	ID, URL, Title, SiteURL string
	ETag, LastModified      string
	Every                   time.Duration
	NextFetch, LastFetch    time.Time
	Failures                int
	LastError               string
	// Proxy says that it is read through the owner's proxy, when the server has one.
	Proxy bool
	// List is the path of the links followed on a page without a feed; empty for a feed.
	List string
	// Watch is the part of a page followed for what changes in it, as feed.CheckWatch takes it; empty for the others.
	Watch string
}

// Way is how a page is followed when it is not as a feed: by the links that List selects, or for what changes in the part
// that Watch names. Never both.
type Way struct{ List, Watch string }

// Subscription is a source as the person follows it.
type Subscription struct {
	Source
	// Name is the person's own name for it, or the source's title.
	Name, Folder string
	// Unread is how many of its items are unread, and Episodes how many of those are episodes to listen to.
	Unread, Episodes int
	// Podcast says that most of its last items are episodes. Picture is where the app asks for its cover, and About what
	// it says of itself.
	Podcast        bool
	Picture, About string
	// Chosen is how often the person wants this source fetched; 0 follows their default.
	Chosen time.Duration
	// Since is when the person followed it.
	Since time.Time
	// Pages is when its articles are read whole from their pages: PagesOpened, PagesAlways or PagesNever.
	Pages string
	// TextService is the address of the person's own service that gives their whole text; empty for none.
	TextService string
	// Login says that a name and a password are kept for it.
	Login bool
	// Shows is what the person chose for its list: unread, all or read; empty when they did not.
	Shows string
	// Notify says that each new article is told to the devices the person allowed.
	Notify bool
	// Says is how the watched part of a page begins, as it is now.
	Says string
}

// DefaultEvery is how often a source is fetched when the person did not choose otherwise.
const DefaultEvery = 30 * time.Minute

// Everies are the choices a person has for how often sources are fetched.
var Everies = []time.Duration{15 * time.Minute, 30 * time.Minute, time.Hour, 3 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour}

// ValidEvery says whether d is one of Everies, or 0 for the default.
func ValidEvery(d time.Duration) bool {
	return d == 0 || slices.Contains(Everies, d)
}

// PageEvery is how often a page without a feed is fetched at most, unless the person chose for it: it is longer than a
// feed, made for people, and often cannot say that nothing changed.
const PageEvery = 3 * time.Hour

// wanted is, for a subscription sub, how many seconds the person wants between fetches.
const wanted = `coalesce(nullif(sub.every, 0), max(coalesce(nullif((SELECT fetch_every FROM owner), 0), %d),
	(SELECT CASE WHEN l.list = '' AND l.watch = '' THEN 0 ELSE %d END FROM sources l WHERE l.id = sub.source_id)))`

func wantedSQL() string {
	return fmt.Sprintf(wanted, int64(DefaultEvery/time.Second), int64(PageEvery/time.Second))
}

const sourceColumns = `s.id, s.url, s.title, s.site_url, s.etag, s.last_modified, s.every, s.next_fetch, s.last_fetch, s.failures, s.last_error, s.list, s.watch,
	coalesce((SELECT p.proxy FROM subscriptions p WHERE p.source_id = s.id), 0)`

func scanSource(row interface{ Scan(...any) error }, extra ...any) (*Source, error) {
	var src Source
	var every, next, last int64
	err := row.Scan(append([]any{&src.ID, &src.URL, &src.Title, &src.SiteURL, &src.ETag, &src.LastModified, &every, &next, &last, &src.Failures, &src.LastError, &src.List, &src.Watch, &src.Proxy}, extra...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	src.Every = time.Duration(every) * time.Second
	src.NextFetch = time.Unix(next, 0)
	if last > 0 {
		src.LastFetch = time.Unix(last, 0)
	}
	return &src, nil
}

// SourceByURL finds the source with this feed address.
func (s *Store) SourceByURL(ctx context.Context, url string) (*Source, error) {
	return scanSource(s.rd.QueryRowContext(ctx, "SELECT "+sourceColumns+" FROM sources s WHERE s.url = ?", url))
}

// Source finds a source by id.
func (s *Store) Source(ctx context.Context, id string) (*Source, error) {
	return scanSource(s.rd.QueryRowContext(ctx, "SELECT "+sourceColumns+" FROM sources s WHERE s.id = ?", id))
}

// MaxSources is how many sources one server follows at most: ten times what Read is made for, and a bound on what a
// list imported by mistake (an OPML file of 20,000 feeds) can make the server fetch.
const MaxSources = 2000

// ErrTooManySources says that the server follows MaxSources already.
var ErrTooManySources = errors.New("too many sources")

// Following is how many sources the server follows.
func (s *Store) Following(ctx context.Context) (int, error) {
	var n int
	err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM subscriptions").Scan(&n)
	return n, err
}

// Subscribe follows the feed at url, adding the source if it is new. It is fetched at once.
func (s *Store) Subscribe(ctx context.Context, url, title, siteURL, folder string, now time.Time) (*Source, error) {
	return s.SubscribePage(ctx, url, title, siteURL, folder, Way{}, now)
}

// SubscribePage follows the page at url in a way of its own (none for a feed). A page followed in another way starts again
// with this one.
func (s *Store) SubscribePage(ctx context.Context, url, title, siteURL, folder string, way Way, now time.Time) (*Source, error) {
	var src *Source
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		var followed, all int
		err := tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM subscriptions sub JOIN sources s ON s.id = sub.source_id WHERE s.url = ?),
			(SELECT count(*) FROM subscriptions)`, url).Scan(&followed, &all)
		if err != nil {
			return err
		}
		if followed == 0 && all >= MaxSources {
			return ErrTooManySources
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (url) DO NOTHING`, NewID(), url, title, siteURL, int64(DefaultEvery/time.Second), now.Unix(), now.Unix())
		if err != nil {
			return err
		}
		if src, err = scanSource(tx.QueryRowContext(ctx, "SELECT "+sourceColumns+" FROM sources s WHERE s.url = ?", url)); err != nil {
			return err
		}
		if way != (Way{}) && way != (Way{src.List, src.Watch}) || way.Watch != "" && followed == 0 {
			// The answers it was asked with before say nothing of the other part.
			if _, err := tx.ExecContext(ctx, "UPDATE sources SET list = ?, watch = ?, etag = '', last_modified = '' WHERE id = ?", way.List, way.Watch, src.ID); err != nil {
				return err
			}
			for _, q := range []string{"DELETE FROM page_links WHERE source_id = ?", "DELETE FROM watched_pages WHERE source_id = ?"} {
				if _, err := tx.ExecContext(ctx, q, src.ID); err != nil {
					return err
				}
			}
			src.List, src.Watch, src.ETag, src.LastModified = way.List, way.Watch, "", ""
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO subscriptions (source_id, folder, created_at) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET folder = CASE WHEN excluded.folder != '' THEN excluded.folder ELSE folder END`, src.ID, strings.TrimSpace(folder), now.Unix())
		return err
	})
	return src, err
}

// PageLinks are the addresses already seen in the list followed on a page.
func (s *Store) PageLinks(ctx context.Context, sourceID string) (map[string]bool, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT url FROM page_links WHERE source_id = ?", sourceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	seen := map[string]bool{}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		seen[u] = true
	}
	return seen, rows.Err()
}

// SeePageLinks notes the addresses found in the list followed on a page.
func (s *Store) SeePageLinks(ctx context.Context, sourceID string, urls []string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, u := range urls {
			if _, err := tx.ExecContext(ctx, "INSERT INTO page_links (source_id, url) VALUES (?, ?) ON CONFLICT DO NOTHING", sourceID, u); err != nil {
				return err
			}
		}
		return nil
	})
}

// WatchedText is what a watched part of a page said at the last look. Doubt says that the look after found so much
// changed that it is told only if the next one finds it too.
type WatchedText struct {
	Text  string
	Doubt bool
}

// Watched is what the page of a source said; ErrNotFound before its first look.
func (s *Store) Watched(ctx context.Context, sourceID string) (w WatchedText, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT text, doubt FROM watched_pages WHERE source_id = ?", sourceID).Scan(&w.Text, &w.Doubt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return w, err
}

// KeepWatched keeps what the page of a source says at now.
func (s *Store) KeepWatched(ctx context.Context, sourceID string, w WatchedText, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO watched_pages (source_id, text, doubt, looked_at) VALUES (?, ?, ?, ?)
		ON CONFLICT DO UPDATE SET text = excluded.text, doubt = excluded.doubt, looked_at = excluded.looked_at`, sourceID, w.Text, w.Doubt, now.Unix())
	return err
}

// MoveWatch says where the piece watched on a page is now.
func (s *Store) MoveWatch(ctx context.Context, sourceID, watch string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sources SET watch = ? WHERE id = ?", watch, sourceID)
	return err
}

// SetFace keeps what a source shows of itself: where the app asks for its picture, and its description.
func (s *Store) SetFace(ctx context.Context, sourceID, picture, about string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sources SET picture = ?1, about = ?2 WHERE id = ?3 AND (picture != ?1 OR about != ?2)", picture, about, sourceID)
	return err
}

// MoveList says where the list followed on a page is now. What was seen in it stays seen.
func (s *Store) MoveList(ctx context.Context, sourceID, list string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sources SET list = ? WHERE id = ?", list, sourceID)
	return err
}

// Unsubscribe stops following a source. Items saved from it stay readable until the source is removed,
// at the next clean-up. Its name and password are forgotten at once.
func (s *Store) Unsubscribe(ctx context.Context, sourceID string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE source_id = ?", sourceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// Without the source of what is found on the web, no watcher looks there.
	if _, err := s.db.ExecContext(ctx, "UPDATE watchers SET web = 0 WHERE (SELECT url FROM sources WHERE id = ?) = ?", sourceID, WebSourceURL); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM archives WHERE source_id = ?", sourceID); err != nil {
		return err
	}
	// A sender of newsletters is refused, or its next letter would bring it back where all are followed.
	if _, err := s.db.ExecContext(ctx, "UPDATE mail_senders SET dismissed_at = max(last_at, 1) WHERE source_id = ?", sourceID); err != nil {
		return err
	}
	return s.sourceLogins.Delete(sourceID)
}

// RenameSubscription sets the person's own name and folder for a source.
func (s *Store) RenameSubscription(ctx context.Context, sourceID, name, folder string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET title = ?, folder = ? WHERE source_id = ?",
		strings.TrimSpace(name), strings.TrimSpace(folder), sourceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// WantedEvery is how often a source should be fetched: the person's choice for it, or for all of them.
func (s *Store) WantedEvery(ctx context.Context, sourceID string) (time.Duration, error) {
	var n sql.NullInt64
	err := s.rd.QueryRowContext(ctx, "SELECT "+wantedSQL()+` FROM subscriptions sub
		WHERE sub.source_id = ?`, sourceID).Scan(&n)
	if err != nil || !n.Valid {
		return DefaultEvery, err
	}
	return time.Duration(n.Int64) * time.Second, nil
}

// FetchEvery is how often the person wants sources fetched; 0 is DefaultEvery.
func (s *Store) FetchEvery(ctx context.Context) (time.Duration, error) {
	var n int64
	err := s.rd.QueryRowContext(ctx, "SELECT fetch_every FROM owner").Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return time.Duration(n) * time.Second, err
}

// SetFetchEvery sets how often the person wants sources fetched, and brings forward the sources now due by it.
func (s *Store) SetFetchEvery(ctx context.Context, every time.Duration) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE owner SET fetch_every = ?", int64(every/time.Second)); err != nil {
			return err
		}
		return bringForward(ctx, tx, "1")
	})
}

// ChooseEvery sets how often the person wants sourceID fetched (0 follows their default).
func (s *Store) ChooseEvery(ctx context.Context, sourceID string, every time.Duration) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE subscriptions SET every = ? WHERE source_id = ?",
			int64(every/time.Second), sourceID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return bringForward(ctx, tx, "sub.source_id = ?", sourceID)
	})
}

// bringForward makes the sources of the subscriptions in where due no later than their last fetch and what
// the person now wants. A source fetched less often is left to its turn: its next fetch reschedules it.
func bringForward(ctx context.Context, tx *sql.Tx, where string, args ...any) error {
	// #nosec G202 -- where is a constant of this package; values are parameters
	_, err := tx.ExecContext(ctx, `UPDATE sources SET next_fetch = min(next_fetch, last_fetch + (SELECT `+wantedSQL()+`
		FROM subscriptions sub WHERE sub.source_id = sources.id))
		WHERE last_fetch > 0 AND id IN (SELECT sub.source_id FROM subscriptions sub WHERE `+where+`)`, args...)
	return err
}

// FetchAllNow asks for every source followed to be fetched at the next look, but not those fetched in the last
// minute.
func (s *Store) FetchAllNow(ctx context.Context, now time.Time) (int, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE sources SET next_fetch = ? WHERE last_fetch < ? AND next_fetch > ?
		AND id IN (SELECT source_id FROM subscriptions)`, now.Unix(), now.Add(-time.Minute).Unix(), now.Unix())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// Subscriptions lists the sources followed, by folder and name, with how many items are among the
// unread at now (what is put off until later is not).
func (s *Store) Subscriptions(ctx context.Context, now time.Time) ([]Subscription, error) {
	return s.subscriptions(ctx, now, listedNow)
}

// SubscriptionsOnce is Subscriptions counting what Query.Once lists: not another article on news the person knows.
func (s *Store) SubscriptionsOnce(ctx context.Context, now time.Time) ([]Subscription, error) {
	return s.subscriptions(ctx, now, listedNow+" AND NOT "+known)
}

func (s *Store) subscriptions(ctx context.Context, now time.Time, listed string) ([]Subscription, error) {
	logins, err := s.sourceLogins.Load()
	if err != nil {
		return nil, err
	}
	var chosen, since int64
	// #nosec G202 -- fixed conditions of this package; values are parameters
	rows, err := s.rd.QueryContext(ctx, `WITH counts AS MATERIALIZED (SELECT i.source_id, count(*) AS listed, sum(`+isAudio+`) AS episodes
		FROM items i LEFT JOIN item_states st ON st.item_id = i.id WHERE `+listed+` GROUP BY i.source_id)
		SELECT `+sourceColumns+`, sub.title, sub.folder, sub.every, sub.pages, sub.created_at,
		coalesce(c.listed, 0), coalesce(c.episodes, 0),
		coalesce((SELECT avg(audio) >= 0.5 FROM (SELECT `+isAudio+` AS audio FROM items i
		 WHERE i.source_id = s.id ORDER BY i.published DESC LIMIT 10)), 0), s.picture, s.about, sub.shows, sub.notify, sub.text_service,
		coalesce((SELECT substr(w.text, 1, 300) FROM watched_pages w WHERE w.source_id = s.id), '')
		FROM subscriptions sub JOIN sources s ON s.id = sub.source_id LEFT JOIN folder_ways w ON w.folder = sub.folder
		LEFT JOIN counts c ON c.source_id = s.id ORDER BY `+arranged, now.Unix())
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Subscription
	for rows.Next() {
		var sub Subscription
		src, err := scanSource(rows, &sub.Name, &sub.Folder, &chosen, &sub.Pages, &since, &sub.Unread, &sub.Episodes, &sub.Podcast, &sub.Picture, &sub.About, &sub.Shows, &sub.Notify, &sub.TextService, &sub.Says)
		if err != nil {
			return nil, err
		}
		sub.Source, sub.Chosen, sub.Since = *src, time.Duration(chosen)*time.Second, time.Unix(since, 0)
		sub.Login = logins.Get(sub.ID) != ""
		if sub.Name == "" {
			sub.Name = src.Title
		}
		all = append(all, sub)
	}
	return all, rows.Err()
}

// Follows says whether the person follows sourceID.
func (s *Store) Follows(ctx context.Context, sourceID string) (bool, error) {
	var n int
	err := s.rd.QueryRowContext(ctx, "SELECT count(*) FROM subscriptions WHERE source_id = ?", sourceID).Scan(&n)
	return n > 0, err
}

// DueSources lists the sources whose time to be fetched has come, the most overdue first. Newsletters (mail:) come
// with their mailbox instead, and saved pages (saved:) one by one.
func (s *Store) DueSources(ctx context.Context, now time.Time, limit int) ([]Source, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT "+sourceColumns+` FROM sources s WHERE s.next_fetch <= ? AND s.url LIKE 'http%'
		AND EXISTS (SELECT 1 FROM subscriptions sub WHERE sub.source_id = s.id) ORDER BY s.next_fetch LIMIT ?`, now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Source
	for rows.Next() {
		src, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *src)
	}
	return all, rows.Err()
}

// ChooseProxy sets whether a source is read through the proxy. One that was failing is tried again at the next look.
func (s *Store) ChooseProxy(ctx context.Context, sourceID string, proxy bool, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE subscriptions SET proxy = ? WHERE source_id = ?", proxy, sourceID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, "UPDATE sources SET next_fetch = ? WHERE id = ? AND failures > 0", now.Unix(), sourceID)
		return err
	})
}

// FetchNow asks for a source to be fetched at the next look.
func (s *Store) FetchNow(ctx context.Context, sourceID string, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sources SET next_fetch = ? WHERE id = ?", now.Unix(), sourceID)
	return err
}

// Fetched records the result of a fetch: what the server said to keep, when to ask again, and the error if any.
func (s *Store) Fetched(ctx context.Context, src *Source) error {
	// A new address (the feed moved for good) is taken unless another source already has it.
	result := "ok"
	if src.Failures > 0 {
		result = "failed"
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if err := note(ctx, tx, src.LastFetch, ActFetch, result, 1, 0); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE sources SET title = ?, site_url = ?, etag = ?, last_modified = ?, every = ?, next_fetch = ?,
		last_fetch = ?, failures = ?, last_error = ?,
		url = CASE WHEN NOT EXISTS (SELECT 1 FROM sources o WHERE o.url = ?) THEN ? ELSE url END
		WHERE id = ?`, src.Title, src.SiteURL, src.ETag, src.LastModified,
			int64(src.Every/time.Second), src.NextFetch.Unix(), src.LastFetch.Unix(), src.Failures, src.LastError, src.URL, src.URL, src.ID)
		return err
	})
}

// MoveSubscription puts a followed source in a folder, empty for none.
func (s *Store) MoveSubscription(ctx context.Context, sourceID, folder string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET folder = ? WHERE source_id = ?",
		strings.TrimSpace(folder), sourceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
