package store

import (
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"

	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// Feeds often give only the first lines of an article. Its whole text, read from its own page, is kept beside the
// feed's (item_pages), so that the person can go back to the feed's and an edit of the feed does not undo the page.

// When the articles of a source are read whole from their pages.
const (
	PagesOpened = ""       // when the person opens, keeps or puts off one, or it is among their five
	PagesAlways = "always" // as soon as it arrives
	PagesNever  = "never"  // only when the person asks for one
)

// WholeDays is how far back a source wanted whole at once is read, and kept on a device to read without a network.
const WholeDays = 30

func wholeSince(now time.Time) int64 { return now.AddDate(0, 0, -WholeDays).Unix() }

// PageState is what is known of reading an article's page.
type PageState struct {
	// When is the choice of the person for the article's source; Refused says they went back to the feed's text.
	When    string
	Refused bool
	// Said says that the text kept is what is said in the episode.
	Said bool
	// SaidBy is the model that wrote it down from the sound; empty when the podcast published it. Of an article it is
	// ByService when its text is from the person's own service, and empty when it is from its page.
	SaidBy string
	// Service is the address of that service for its source, with ServiceURL where the article's goes; empty for none.
	Service string
	Tries   int
	TriedAt time.Time
	// Proxy says that its source is read through the owner's proxy.
	Proxy bool
}

const (
	// ServiceURL stands for the address of the article in that of a service.
	ServiceURL = "{url}"
	// ByService in PageState.SaidBy says that the text is from the person's own service.
	ByService = "service"
)

// PageTries is how many times a page is tried on its own. A try that settles it (there is no page, or it says no more
// than the feed) counts as all of them.
const PageTries = 3

// Due says whether the page may be tried on its own at now: never read, or an hour after the first failure and four
// after the second.
func (p PageState) Due(now time.Time) bool {
	if p.Refused || p.Tries >= PageTries {
		return false
	}
	return p.Tries == 0 || !now.Before(p.TriedAt.Add(time.Hour<<(2*(p.Tries-1))))
}

// WaitingPages lists articles whose page may be worth reading before the person opens them, most wanted first: the
// five of today and those of the front pages, those put off to read later, those kept, and those of the last WholeDays by the
// sources the person wants whole at once.
func (s *Store) WaitingPages(ctx context.Context, now time.Time, limit int) ([]int64, error) {
	rows, err := s.rd.QueryContext(ctx, `SELECT w.id FROM (
		  SELECT item_id AS id, 0 AS rank FROM picks
		  UNION ALL SELECT item_id, 0 FROM front_picks
		  UNION ALL SELECT item_id, 1 FROM item_states WHERE later_at > 0 AND read_at = 0
		  UNION ALL SELECT item_id, 2 FROM memory WHERE item_id > 0
		  UNION ALL SELECT i.id, 3 FROM subscriptions sub JOIN items i ON i.source_id = sub.source_id
		    WHERE sub.pages = 'always' AND i.published >= ?) w
		JOIN items i ON i.id = w.id LEFT JOIN subscriptions sub ON sub.source_id = i.source_id `+itemPage+`
		WHERE (i.url LIKE 'http%' OR i.transcript_url != '') AND coalesce(sub.pages, '') != 'never' AND coalesce(p.content, '') = ''
		AND NOT EXISTS (SELECT 1 FROM sources o WHERE o.id = i.source_id AND o.watch != '') -- a change of a page is not cut
		AND coalesce(p.refused, 0) = 0 AND coalesce(p.tries, 0) < ?
		AND (coalesce(p.tries, 0) = 0 OR p.tried_at + (3600 << (2 * (p.tries - 1))) <= ?)
		GROUP BY w.id ORDER BY min(w.rank), i.published DESC, w.id DESC LIMIT ?`, wholeSince(now), PageTries, now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		all = append(all, id)
	}
	return all, rows.Err()
}

// PageTried notes that an article's page gave nothing to use; settled says that trying again would not change it.
func (s *Store) PageTried(ctx context.Context, id int64, settled bool, now time.Time) error {
	tries := 1
	if settled {
		tries = PageTries
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO item_pages (item_id, tries, tried_at) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET tries = tries + excluded.tries, tried_at = excluded.tried_at`, id, tries, now.Unix())
	return err
}

// pictureOf is the picture that stands for a text, where its feed gave none.
var pictureOf = content.Picture

// SetPage keeps the whole text of an article, read from its page: what is read, searched and compared from now on. said
// says that it is the transcript of an episode, and by the model that wrote it when the podcast did not, or ByService.
func (s *Store) SetPage(ctx context.Context, id int64, content, text string, said bool, by string, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_pages (item_id, content, text, said, said_by, tries, tried_at) VALUES (?, ?, ?, ?, ?, 1, ?)
			ON CONFLICT DO UPDATE SET content = excluded.content, text = excluded.text, said = excluded.said, said_by = excluded.said_by, tries = tries + 1,
			tried_at = excluded.tried_at, refused = 0, look_at = 0`, id, content, text, said, by, now.Unix()); err != nil {
			return err
		}
		if err := otherText(ctx, tx, id, content, text); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE items SET picture = ? WHERE id = ? AND picture = ''", pictureOf(content), id); err != nil {
			return err
		}
		// The page may name a muted subject that the feed did not. One among today's five or on a front page was shown already, and stays.
		var picked bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM picks WHERE item_id = ?1) OR EXISTS (SELECT 1 FROM front_picks WHERE item_id = ?1)", id).Scan(&picked); err != nil || picked {
			return err
		}
		return applyMutes(ctx, tx, id, id, now)
	})
}

// FeedContent is the safe HTML the feed gave of an article, whether or not its page was read.
func (s *Store) FeedContent(ctx context.Context, id int64) (content string, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT content FROM items WHERE id = ?", id).Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return content, err
}

// RefusePage goes back to the text the feed gave of an article, with its plain text, and leaves its page alone from
// now on.
func (s *Store) RefusePage(ctx context.Context, id int64, text string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO item_pages (item_id, refused) VALUES (?, 1)
			ON CONFLICT DO UPDATE SET content = '', text = '', said = 0, said_by = '', refused = 1`, id); err != nil {
			return err
		}
		var content string
		if err := tx.QueryRowContext(ctx, "SELECT content FROM items WHERE id = ?", id).Scan(&content); err != nil {
			return err
		}
		return otherText(ctx, tx, id, content, text)
	})
}

// otherText is textChanged for a text that is not the one before with some edits: a place in that is none in this.
func otherText(ctx context.Context, tx *sql.Tx, id int64, content, text string) error {
	if _, err := tx.ExecContext(ctx, "UPDATE item_states SET place = 0 WHERE item_id = ? AND place > 0", id); err != nil {
		return err
	}
	return textChanged(ctx, tx, id, content, text)
}

// textChanged makes what is derived from an article's text follow it: search finds the new words, its vectors are made
// again, and the kept copy has it too.
func textChanged(ctx context.Context, tx *sql.Tx, id int64, content, text string) error {
	for _, q := range []string{"DELETE FROM items_fts WHERE rowid = ?", "DELETE FROM vectors WHERE item_id = ?"} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO items_fts (rowid, title, body)
		SELECT id, title, author || ' ' || ? FROM items WHERE id = ?`, text, id); err != nil {
		return err
	}
	var kept int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM memory WHERE item_id = ? AND item_id > 0", id).Scan(&kept)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	return retextKept(ctx, tx, kept, content, text)
}

// retextKept gives a kept thing another text, unless one of its highlights is not in it: then the copy stays as the
// person marked it.
func retextKept(ctx context.Context, tx *sql.Tx, id int64, content, text string) error {
	text = strings.Join(strings.Fields(text), " ")
	rows, err := tx.QueryContext(ctx, "SELECT id, quote, at FROM marks WHERE memory_id = ?", id)
	if err != nil {
		return err
	}
	at := map[int64]int{}
	for rows.Next() {
		var mark int64
		var quote string
		var was int
		if err := rows.Scan(&mark, &quote, &was); err != nil {
			return errors.Join(err, rows.Close())
		}
		if at[mark] = nearest(text, quote, was); at[mark] < 0 {
			return rows.Close()
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for mark, pos := range at {
		if _, err := tx.ExecContext(ctx, "UPDATE marks SET at = ? WHERE id = ?", pos, mark); err != nil {
			return err
		}
	}
	// Its vector is of the old text; with more to go by, it may find its place now.
	if _, err := tx.ExecContext(ctx, `UPDATE memory SET content = ?, text = ?, vec = NULL, vec_model = '', passages = NULL,
		ordered_at = CASE WHEN category = '' AND from_saved = 0 THEN 0 ELSE ordered_at END WHERE id = ?`, content, text, id); err != nil {
		return err
	}
	return reindexKept(ctx, tx, id)
}

// ChoosePages sets when the articles of a source are read whole: PagesOpened, PagesAlways or PagesNever.
func (s *Store) ChoosePages(ctx context.Context, sourceID, when string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE subscriptions SET pages = ? WHERE source_id = ?", when, sourceID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ChooseTextService sets the address of the person's own service that gives the whole text of a source's articles, or
// none. With one, the articles whose page gave nothing are tried again.
func (s *Store) ChooseTextService(ctx context.Context, sourceID, address string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE subscriptions SET text_service = ? WHERE source_id = ?", address, sourceID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		if address == "" {
			return nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE item_pages SET tries = 0, tried_at = 0
			WHERE content = '' AND refused = 0 AND item_id IN (SELECT id FROM items WHERE source_id = ?)`, sourceID)
		return err
	})
}

// NewestPage is the address of the newest article of a source that has a page; empty when none has.
func (s *Store) NewestPage(ctx context.Context, sourceID string) (address string, err error) {
	err = s.rd.QueryRowContext(ctx, `SELECT url FROM items WHERE source_id = ? AND url LIKE 'http%' AND enclosure_type NOT LIKE 'audio/%'
		ORDER BY published DESC, id DESC LIMIT 1`, sourceID).Scan(&address)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return address, err
}
