package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// Translation is an article in another language, as far as the AI got: Parts by their place in the text
// (content.Split), the title at -1.
type Translation struct {
	TextHash, Model string
	Parts           map[int]string
}

// Translation reads what was translated of an item; an empty one when nothing was.
func (s *Store) Translation(ctx context.Context, item int64, lang string) (*Translation, error) {
	t := Translation{Parts: map[int]string{}}
	var parts string
	err := s.rd.QueryRowContext(ctx, "SELECT text_hash, parts, model FROM translations WHERE item_id = ? AND lang = ?", item, lang).
		Scan(&t.TextHash, &parts, &t.Model)
	if errors.Is(err, sql.ErrNoRows) {
		return &t, nil
	} else if err != nil {
		return nil, err
	}
	return &t, json.Unmarshal([]byte(parts), &t.Parts)
}

// SetTranslation keeps t in place of what was there.
func (s *Store) SetTranslation(ctx context.Context, item int64, lang string, t *Translation, now time.Time) error {
	parts, err := json.Marshal(t.Parts)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT OR REPLACE INTO translations (item_id, lang, text_hash, parts, model, made_at) VALUES (?, ?, ?, ?, ?, ?)",
		item, lang, t.TextHash, string(parts), t.Model, now.Unix())
	return err
}
