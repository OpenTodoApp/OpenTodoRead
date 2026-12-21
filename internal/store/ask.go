package store

import (
	"context"
	"strings"
)

// MarksOf are the highlights in the kept things ids of a person, in their order in each text.
func (s *Store) MarksOf(ctx context.Context, userID string, ids []int64) ([]Mark, error) {
	if len(ids) == 0 {
		return []Mark{}, nil
	}
	args := []any{userID}
	for _, id := range ids {
		args = append(args, id)
	}
	return s.marks(ctx, "WHERE m.user_id = ? AND k.memory_id IN (?"+strings.Repeat(", ?", len(ids)-1)+") ORDER BY k.memory_id, k.at, k.id", args...)
}

// KeptPlain is the plain text of the kept things ids of a person, by id.
func (s *Store) KeptPlain(ctx context.Context, userID string, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(ids) == 0 {
		return out, nil
	}
	args := []any{userID}
	for _, id := range ids {
		args = append(args, id)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id, text FROM memory WHERE user_id = ? AND id IN (?"+
		strings.Repeat(", ?", len(ids)-1)+")", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id int64
		var text string
		if err := rows.Scan(&id, &text); err != nil {
			return nil, err
		}
		out[id] = text
	}
	return out, rows.Err()
}
