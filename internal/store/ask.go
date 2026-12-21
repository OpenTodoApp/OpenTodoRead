package store

import (
	"context"
	"encoding/json"
)

// idList is ids as one JSON array, for `IN (SELECT value FROM json_each(?))`: one placeholder, however many.
func idList(ids []int64) string {
	raw, _ := json.Marshal(ids)
	return string(raw)
}

// MarksOf are the highlights in the kept things ids of a person, in their order in each text.
func (s *Store) MarksOf(ctx context.Context, userID string, ids []int64) ([]Mark, error) {
	if len(ids) == 0 {
		return []Mark{}, nil
	}
	return s.marks(ctx, "WHERE m.user_id = ? AND k.memory_id IN (SELECT value FROM json_each(?)) ORDER BY k.memory_id, k.at, k.id",
		userID, idList(ids))
}

// KeptPlain is the plain text of the kept things ids of a person, by id.
func (s *Store) KeptPlain(ctx context.Context, userID string, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id, text FROM memory WHERE user_id = ? AND id IN (SELECT value FROM json_each(?))",
		userID, idList(ids))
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
