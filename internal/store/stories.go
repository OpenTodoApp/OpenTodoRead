package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// StorySpan is how long after its first article a story takes new ones.
const StorySpan = 72 * time.Hour

// JoinStory puts item in the story of other, an article of another source on the same news: other's story, or item's, or
// a new one. An item already in a story stays in it, and a story takes no article published so that its articles
// are more than StorySpan apart.
func (s *Store) JoinStory(ctx context.Context, item, other int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		storyOf := func(id int64) (int64, error) {
			var story int64
			err := tx.QueryRowContext(ctx, "SELECT story_id FROM story_items WHERE item_id = ?", id).Scan(&story)
			if errors.Is(err, sql.ErrNoRows) {
				return 0, nil
			}
			return story, err
		}
		mine, err := storyOf(item)
		if err != nil || mine != 0 {
			return err
		}
		story, err := storyOf(other)
		if err != nil {
			return err
		}
		if story != 0 {
			// A story is news of a few days: one that kept growing, an article near the last, would end up a whole
			// topic of the year, and every list counts its sources (2,204 articles in one, in plan full).
			var spread int64
			if err := tx.QueryRowContext(ctx, `SELECT max(abs(p.at - min(i.published)), abs(p.at - max(i.published)))
				FROM story_items si JOIN items i ON i.id = si.item_id, (SELECT published AS at FROM items WHERE id = ?) p
				WHERE si.story_id = ?`, item, story).Scan(&spread); err != nil {
				return err
			}
			if spread > int64(StorySpan/time.Second) {
				return nil
			}
		}
		if story == 0 {
			res, err := tx.ExecContext(ctx, "INSERT INTO stories (created_at) VALUES (?)", now.Unix())
			if err != nil {
				return err
			}
			if story, err = res.LastInsertId(); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO story_items (item_id, story_id) VALUES (?, ?)", other, story); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO story_items (item_id, story_id) VALUES (?, ?)", item, story)
		return err
	})
}

// Tale is the story an article is in (0: none) and how many articles that has.
type Tale struct {
	Story int64
	Of    int
}

// Tales reads it for each of ids.
func (s *Store) Tales(ctx context.Context, ids []int64) (map[int64]Tale, error) {
	out := make(map[int64]Tale, len(ids))
	err := s.each(ctx, func(scan func(...any) error) error {
		var id int64
		var t Tale
		if err := scan(&id, &t.Story, &t.Of); err != nil {
			return err
		}
		out[id] = t
		return nil
	}, `SELECT i.id, coalesce(a.story_id, 0), (SELECT count(*) FROM story_items b WHERE b.story_id = a.story_id)
		FROM items i LEFT JOIN story_items a ON a.item_id = i.id WHERE i.id IN (SELECT value FROM json_each(?))`, idList(ids))
	return out, err
}

// Titles reads the title of each of ids.
func (s *Store) Titles(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	err := s.each(ctx, func(scan func(...any) error) error {
		var id int64
		var title string
		if err := scan(&id, &title); err != nil {
			return err
		}
		out[id] = title
		return nil
	}, "SELECT id, title FROM items WHERE id IN (SELECT value FROM json_each(?))", idList(ids))
	return out, err
}

// Stories says which story each of ids is in; an item in none is left out.
func (s *Store) Stories(ctx context.Context, ids []int64) (map[int64]int64, error) {
	out := map[int64]int64{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	// #nosec G202 -- only placeholders are added, one per id
	rows, err := s.rd.QueryContext(ctx, "SELECT item_id, story_id FROM story_items WHERE item_id IN (?"+strings.Repeat(", ?", len(ids)-1)+")", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var item, story int64
		if err := rows.Scan(&item, &story); err != nil {
			return nil, err
		}
		out[item] = story
	}
	return out, rows.Err()
}

// StoryItems lists the articles of a story the person can read, newest first.
func (s *Store) StoryItems(ctx context.Context, story int64) ([]Item, error) {
	// #nosec G202 -- fixed columns and conditions; values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT "+listColumns+`
		FROM story_items si JOIN items i ON i.id = si.item_id `+itemJoins+`
		WHERE si.story_id = ? AND `+visible+`
		ORDER BY i.published DESC, i.id DESC`, story)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var all []Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, *it)
	}
	return all, rows.Err()
}

// ForgetStories removes the stories with fewer than two articles left.
func (s *Store) ForgetStories(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM stories WHERE id NOT IN
		(SELECT story_id FROM story_items GROUP BY story_id HAVING count(*) > 1)`)
	return err
}

// EditionAt is when a person last finished an edition; zero if never.
func (s *Store) EditionAt(ctx context.Context) (time.Time, error) {
	var at int64
	err := s.rd.QueryRowContext(ctx, "SELECT edition_at FROM owner").Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, ErrNotFound
	}
	if err != nil || at == 0 {
		return time.Time{}, err
	}
	return time.Unix(at, 0), nil
}

// FinishEdition marks read the articles of an edition a person finished, and remembers when.
func (s *Store) FinishEdition(ctx context.Context, ids []int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, `INSERT INTO item_states (item_id, read_at) SELECT ?, ?
				WHERE EXISTS (SELECT 1 FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id WHERE i.id = ?)
				ON CONFLICT DO UPDATE SET read_at = excluded.read_at WHERE read_at = 0`, id, now.Unix(), id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE owner SET edition_at = ?", now.Unix())
		return err
	})
}
