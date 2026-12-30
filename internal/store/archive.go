package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// The whole archive of a source (OpenSpec: sources, "The whole archive of a source"): a person asks for it, and the
// fetcher goes back through the older pages of its feed. What it finds was not written for the person's today: it comes
// in as read, and marks items.archive, so that nothing that looks for what is new finds it.

// ArchiveItems is how many items are kept of a source whose whole archive is wanted, instead of KeepItems.
const ArchiveItems = 20_000

// The states of an archive.
const (
	ArchiveReading = "reading" // there may be more
	ArchiveDone    = "done"    // the last page was read
	ArchiveFull    = "full"    // ArchiveItems are kept, or as many pages as are asked for were read
	ArchiveStopped = "stopped" // it failed too many times: Error says why
)

// Archive is how far the archive of a source was read.
type Archive struct {
	SourceID, State string
	// Next is the address of the page to read next; empty for the feed itself. Way is how the fetcher finds older ones: 0
	// by the address each page names, the others are its own.
	Next string
	Way  int
	// Last is a sum of what the last page read had, to know a site that gives the same page again.
	Last string
	// Pages is how many pages were read, and Added how many articles they brought.
	Pages, Added int
	Failures     int
	Error        string
	// Delay is the time the site wants between two pages, when it says.
	Delay  time.Duration
	NextAt time.Time
}

const archiveColumns = "source_id, state, next, way, last, pages, added, failures, error, delay, next_at"

func scanArchive(row interface{ Scan(...any) error }) (*Archive, error) {
	var a Archive
	var delay, next int64
	err := row.Scan(&a.SourceID, &a.State, &a.Next, &a.Way, &a.Last, &a.Pages, &a.Added, &a.Failures, &a.Error, &delay, &next)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	a.Delay, a.NextAt = time.Duration(delay)*time.Second, time.Unix(next, 0)
	return &a, err
}

// WantArchive sets whether the person wants the whole archive of a source they follow. Wanting again one that stopped
// tries again where it was. Without it, the source is back to KeepItems at its next articles.
func (s *Store) WantArchive(ctx context.Context, sourceID string, on bool, now time.Time) error {
	if ok, err := s.Follows(ctx, sourceID); err != nil {
		return err
	} else if !ok {
		return ErrNotFound
	}
	if !on {
		_, err := s.db.ExecContext(ctx, "DELETE FROM archives WHERE source_id = ?", sourceID)
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO archives (source_id, next_at) VALUES (?, ?)
		ON CONFLICT DO UPDATE SET state = 'reading', failures = 0, error = '', next_at = excluded.next_at WHERE state = 'stopped'`,
		sourceID, now.Unix())
	return err
}

// NextArchive is the archive to read a page of next, whether or not its time has come; ErrNotFound when all are read.
func (s *Store) NextArchive(ctx context.Context) (*Archive, error) {
	return scanArchive(s.rd.QueryRowContext(ctx, "SELECT "+archiveColumns+` FROM archives
		WHERE state = 'reading' ORDER BY next_at, source_id LIMIT 1`))
}

// SetArchive notes how far an archive was read, unless the person turned it off meanwhile.
func (s *Store) SetArchive(ctx context.Context, a *Archive) error {
	_, err := s.db.ExecContext(ctx, `UPDATE archives SET state = ?, next = ?, way = ?, last = ?, pages = ?, added = ?, failures = ?, error = ?, delay = ?, next_at = ?
		WHERE source_id = ?`, a.State, a.Next, a.Way, a.Last, a.Pages, a.Added, a.Failures, a.Error, int64(a.Delay/time.Second), a.NextAt.Unix(), a.SourceID)
	return err
}

// ArchivePage is an article that a map of the site names, still to read. Place is its turn, Tries how often it failed.
type ArchivePage struct {
	Place int64
	URL   string
	Tries int
}

// ItemAddresses are the addresses of the items of a source, the newest first.
func (s *Store) ItemAddresses(ctx context.Context, sourceID string) ([]string, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT url FROM items WHERE source_id = ? AND url != '' ORDER BY published DESC, id DESC", sourceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		all = append(all, u)
	}
	return all, rows.Err()
}

// HasAddress says whether a source has an item at this address.
func (s *Store) HasAddress(ctx context.Context, sourceID, address string) (yes bool, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM items WHERE url = ? AND source_id = ?)", address, sourceID).Scan(&yes)
	return yes, err
}

// SetArchivePages sets the articles of an archive to read one by one, in this order.
func (s *Store) SetArchivePages(ctx context.Context, sourceID string, urls []string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM archive_pages WHERE source_id = ?", sourceID); err != nil {
			return err
		}
		for i, u := range urls {
			if _, err := tx.ExecContext(ctx, `INSERT INTO archive_pages (source_id, place, url)
				SELECT source_id, ?, ? FROM archives WHERE source_id = ?`, i, u, sourceID); err != nil {
				return err
			}
		}
		return nil
	})
}

// NextArchivePage is the article of an archive to read next; ErrNotFound when none is left.
func (s *Store) NextArchivePage(ctx context.Context, sourceID string) (*ArchivePage, error) {
	var p ArchivePage
	err := s.rd.QueryRowContext(ctx, "SELECT place, url, tries FROM archive_pages WHERE source_id = ? ORDER BY place LIMIT 1", sourceID).Scan(&p.Place, &p.URL, &p.Tries)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

// ArchivePageRead takes an article off those to read. One to try again goes after the others.
func (s *Store) ArchivePageRead(ctx context.Context, sourceID string, p *ArchivePage, again bool) error {
	if again {
		_, err := s.db.ExecContext(ctx, `UPDATE archive_pages SET tries = tries + 1,
			place = (SELECT max(place) + 1 FROM archive_pages WHERE source_id = ?1) WHERE source_id = ?1 AND place = ?2`, sourceID, p.Place)
		return err
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM archive_pages WHERE source_id = ? AND place = ?", sourceID, p.Place)
	return err
}

// ArchiveView is what a person sees of an archive: how many articles of the source there are, since when, and how many
// are known to be left to read.
type ArchiveView struct {
	State, Error   string
	Articles, Left int
	Oldest         time.Time
}

// Archives are the archives wanted, by source.
func (s *Store) Archives(ctx context.Context) (map[string]ArchiveView, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT a.source_id, a.state, a.error, (SELECT count(*) FROM items i WHERE i.source_id = a.source_id),
		coalesce((SELECT min(i.published) FROM items i WHERE i.source_id = a.source_id), 0),
		(SELECT count(*) FROM archive_pages p WHERE p.source_id = a.source_id) FROM archives a`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	all := map[string]ArchiveView{}
	for rows.Next() {
		var id string
		var v ArchiveView
		var oldest int64
		if err := rows.Scan(&id, &v.State, &v.Error, &v.Articles, &oldest, &v.Left); err != nil {
			return nil, err
		}
		if oldest > 0 {
			v.Oldest = time.Unix(oldest, 0)
		}
		all[id] = v
	}
	return all, rows.Err()
}

// AddArchive stores, as read, the older items of a source that it does not have: not those without a date, nor those
// newer than all it has, which the next fetch brings as new. It returns how many it stored and whether there is room for
// more. Nothing is stored when the person does not want the archive any more.
func (s *Store) AddArchive(ctx context.Context, sourceID string, items []NewItem, now time.Time) (added int, room bool, err error) {
	err = s.inTx(ctx, func(tx *sql.Tx) error {
		var wanted bool
		var have int
		var newest int64
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM archives WHERE source_id = ?1),
			(SELECT count(*) FROM items WHERE source_id = ?1),
			coalesce((SELECT max(published) FROM items WHERE source_id = ?1), 0)`, sourceID).Scan(&wanted, &have, &newest); err != nil {
			return err
		}
		for _, it := range items {
			if !wanted || have+added >= ArchiveItems {
				break
			}
			at := it.Published.Unix()
			if it.Published.IsZero() || it.Published.After(now) || at > newest {
				continue
			}
			var id int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM items WHERE source_id = ? AND guid = ?", sourceID, it.GUID).Scan(&id)
			if err == nil {
				continue
			} else if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if id, err = insertItem(ctx, tx, sourceID, it, it.Published, now); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE items SET archive = 1 WHERE id = ?", id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO item_states (item_id, read_at) VALUES (?, ?)", id, now.Unix()); err != nil {
				return err
			}
			added++
		}
		room = wanted && have+added < ArchiveItems
		return nil
	})
	return added, room, err
}

// insertItem stores a new item and its words.
func insertItem(ctx context.Context, tx *sql.Tx, sourceID string, it NewItem, published, now time.Time) (int64, error) {
	res, err := tx.ExecContext(ctx, `INSERT INTO items (source_id, guid, url, title, author, content, summary, published, fetched_at, enclosure_url, enclosure_type, enclosure_seconds, transcript_url, picture)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sourceID, it.GUID, it.URL, it.Title, it.Author, it.Content, it.Summary, published.Unix(), now.Unix(), it.EnclosureURL, it.EnclosureType, it.Seconds, it.TranscriptURL, it.Picture)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO items_fts (rowid, title, body) VALUES (?, ?, ?)", id, it.Title, it.Author+" "+it.Text)
	return id, err
}
