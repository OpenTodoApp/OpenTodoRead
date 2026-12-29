package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
)

// SetChapters keeps the contents a book gives of itself, beside its file.
func (s *Store) SetChapters(ctx context.Context, item int64, chapters []content.Chapter) error {
	if len(chapters) == 0 {
		return nil
	}
	list, err := json.Marshal(chapters)
	if err == nil {
		_, err = s.db.ExecContext(ctx, "UPDATE item_files SET chapters = ? WHERE item_id = ?", string(list), item)
	}
	return err
}

// Chapters is the contents a book gives of itself; none when it gives none, or is no book.
func (s *Store) Chapters(ctx context.Context, item int64) ([]content.Chapter, error) {
	var list string
	err := s.rd.QueryRowContext(ctx, "SELECT chapters FROM item_files WHERE item_id = ?", item).Scan(&list)
	if errors.Is(err, sql.ErrNoRows) || err == nil && list == "" {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var all []content.Chapter
	return all, json.Unmarshal([]byte(list), &all)
}
