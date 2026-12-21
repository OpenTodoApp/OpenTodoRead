package store

import (
	"context"
	"encoding/json"
	"errors"
)

// The names of the AI's keys in their file.
const (
	AIKey      = "key"
	AIEmbedKey = "embedKey"
)

// AIKeys reads the keys of the AI the owner set up: AIKey and AIEmbedKey.
func (s *Store) AIKeys() (key, embedKey string, err error) {
	v, err := s.aiKeys.Load()
	return v.Get(AIKey), v.Get(AIEmbedKey), err
}

// SetAIKeys replaces the keys of the AI; "" removes one.
func (s *Store) SetAIKeys(key, embedKey string) error {
	return s.aiKeys.Update(map[string]*string{AIKey: &key, AIEmbedKey: &embedKey})
}

// SetAIKey replaces the key of the chat model alone; "" removes it.
func (s *Store) SetAIKey(key string) error {
	return s.aiKeys.Update(map[string]*string{AIKey: &key})
}

// SetEmbedKey replaces the key of the embedding model alone; "" removes it.
func (s *Store) SetEmbedKey(key string) error {
	return s.aiKeys.Update(map[string]*string{AIEmbedKey: &key})
}

// moveSecrets moves what earlier versions kept in the database into the secrets files: the AI's keys (in the "ai"
// setting), the OpenTodo tokens (otd_links.token) and the image key (the "image_key" setting). Each is written to
// its file before it is removed from the database, so a stop in between loses nothing; once moved, there is nothing
// left to move. It also forgets the tokens of links that no longer exist.
func (s *Store) moveSecrets(ctx context.Context) error {
	raw, err := s.Setting(ctx, "ai")
	switch {
	case errors.Is(err, ErrNotFound):
	case err != nil:
		return err
	default:
		var c map[string]any
		if err := json.Unmarshal(raw, &c); err != nil {
			return err
		}
		key, _ := c[AIKey].(string)
		embedKey, _ := c[AIEmbedKey].(string)
		if key != "" || embedKey != "" {
			// A key already in the file is newer than one left in the database.
			old, oldEmbed, err := s.AIKeys()
			if err != nil {
				return err
			}
			if old != "" {
				key = old
			}
			if oldEmbed != "" {
				embedKey = oldEmbed
			}
			if err := s.SetAIKeys(key, embedKey); err != nil {
				return err
			}
			delete(c, AIKey)
			delete(c, AIEmbedKey)
			if raw, err = json.Marshal(c); err != nil {
				return err
			}
			if err := s.SetSetting(ctx, "ai", raw); err != nil {
				return err
			}
		}
	}

	if key, err := s.Setting(ctx, "image_key"); err == nil {
		if have, err := s.serverKeys.Get("image_key"); err != nil {
			return err
		} else if have == "" {
			if err := s.serverKeys.Set("image_key", string(key)); err != nil {
				return err
			}
		}
		if err := s.DeleteSetting(ctx, "image_key"); err != nil {
			return err
		}
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}

	tokens := map[string]*string{}
	linked := map[string]bool{}
	rows, err := s.db.QueryContext(ctx, "SELECT user_id, token FROM otd_links")
	if err != nil {
		return err
	}
	for rows.Next() {
		var id, token string
		if err := rows.Scan(&id, &token); err != nil {
			return errors.Join(err, rows.Close())
		}
		linked[id] = true
		if token != "" {
			tokens[id] = ptr(token)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	if len(tokens) > 0 {
		if err := s.otdTokens.Update(tokens); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE otd_links SET token = '' WHERE token != ''"); err != nil {
			return err
		}
	}
	return s.otdTokens.Sweep(func(id string) bool { return linked[id] })
}

func ptr(s string) *string { return &s }
