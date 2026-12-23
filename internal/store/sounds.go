package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// ItemSound is the sound of an article, made once by a service of the owner's. File is its name in the folder of the
// sounds.
type ItemSound struct {
	File, TextHash, Model, Voice string
	Seconds                      float64
	Marks                        []SoundMark
}

// SoundMark says at which second a paragraph starts, and where in the plain text: a character counted as browsers do
// (UTF-16), as the app counts places.
type SoundMark struct {
	Place int     `json:"place"`
	At    float64 `json:"at"`
}

// Sound is the sound made of an article; ErrNotFound when there is none.
func (s *Store) Sound(ctx context.Context, item int64) (*ItemSound, error) {
	var a ItemSound
	var marks string
	err := s.rd.QueryRowContext(ctx, "SELECT file, text_hash, model, voice, seconds, marks FROM item_sounds WHERE item_id = ?", item).
		Scan(&a.File, &a.TextHash, &a.Model, &a.Voice, &a.Seconds, &marks)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	return &a, json.Unmarshal([]byte(marks), &a.Marks)
}

// SetSound keeps the sound made of an article, in the place of one before; nil forgets it.
func (s *Store) SetSound(ctx context.Context, item int64, a *ItemSound, now time.Time) error {
	if a == nil {
		_, err := s.db.ExecContext(ctx, "DELETE FROM item_sounds WHERE item_id = ?", item)
		return err
	}
	marks, err := json.Marshal(a.Marks)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `INSERT OR REPLACE INTO item_sounds (item_id, file, text_hash, model, voice, seconds, marks, made_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, item, a.File, a.TextHash, a.Model, a.Voice, a.Seconds, string(marks), now.Unix())
	return err
}

// SoundFiles are the files of the sounds kept: any other in their folder is of an article gone since.
func (s *Store) SoundFiles(ctx context.Context) (map[string]bool, error) {
	rows, err := s.rd.QueryContext(ctx, "SELECT file FROM item_sounds")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	files := map[string]bool{}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			return nil, err
		}
		files[f] = true
	}
	return files, rows.Err()
}
