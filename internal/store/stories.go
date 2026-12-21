package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// JoinStory puts item in the story of other, an article of another source on the same news: other's story, or item's, or
// a new one. An item already in a story stays in it.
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

// StoryItems lists the articles of a story a person can read, newest first.
func (s *Store) StoryItems(ctx context.Context, userID string, story int64) ([]Item, error) {
	// #nosec G202 -- fixed columns and conditions; values are parameters
	rows, err := s.rd.QueryContext(ctx, "SELECT "+strings.Replace(itemColumns, "i.content", "''", 1)+`
		FROM story_items si JOIN items i ON i.id = si.item_id JOIN sources s ON s.id = i.source_id
		LEFT JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ?
		LEFT JOIN item_states st ON st.item_id = i.id AND st.user_id = ?
		WHERE si.story_id = ? AND `+visible+`
		ORDER BY i.published DESC, i.id DESC`, userID, userID, userID, story)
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
func (s *Store) EditionAt(ctx context.Context, userID string) (time.Time, error) {
	var at int64
	err := s.rd.QueryRowContext(ctx, "SELECT edition_at FROM users WHERE id = ?", userID).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, ErrNotFound
	}
	if err != nil || at == 0 {
		return time.Time{}, err
	}
	return time.Unix(at, 0), nil
}

// FinishEdition marks read the articles of an edition a person finished, and remembers when.
func (s *Store) FinishEdition(ctx context.Context, userID string, ids []int64, now time.Time) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx, `INSERT INTO item_states (user_id, item_id, read_at) SELECT ?, ?, ?
				WHERE EXISTS (SELECT 1 FROM items i JOIN subscriptions sub ON sub.source_id = i.source_id AND sub.user_id = ? WHERE i.id = ?)
				ON CONFLICT DO UPDATE SET read_at = excluded.read_at WHERE read_at = 0`, userID, id, now.Unix(), userID, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE users SET edition_at = ? WHERE id = ?", now.Unix(), userID)
		return err
	})
}
