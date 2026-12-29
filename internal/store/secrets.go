package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"
)

// The names of the AI's keys in their file.
const (
	AIKey         = "key"
	AIEmbedKey    = "embedKey"
	SoundWriteKey = "writeKey" // of the model that writes what is said in an episode
	SoundSpeakKey = "speakKey" // of the voice that says an article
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

// SoundKey reads the key of a sound service, by its name in the file.
func (s *Store) SoundKey(name string) (string, error) { return s.aiKeys.Get(name) }

// SetSoundKey replaces the key of a sound service; "" removes it.
func (s *Store) SetSoundKey(name, key string) error { return s.aiKeys.Set(name, key) }

// WebKey reads the key of the search engine that finds new sites.
func (s *Store) WebKey() (string, error) { return s.webKeys.Get("key") }

// SetWebKey replaces that key; "" removes it.
func (s *Store) SetWebKey(key string) error { return s.webKeys.Set("key", key) }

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

	// An OpenTodo token left in the database by an earlier version.
	var token string
	err = s.rd.QueryRowContext(ctx, "SELECT token FROM otd_link").Scan(&token)
	linked := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if token != "" {
		if err := s.otdTokens.Set(otdToken, token); err != nil {
			return err
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE otd_link SET token = ''"); err != nil {
			return err
		}
	}
	var mailbox bool
	if err := s.rd.QueryRowContext(ctx, "SELECT count(*) > 0 FROM mailbox").Scan(&mailbox); err != nil {
		return err
	}
	return errors.Join(s.ownSecret(ctx, s.otdTokens, otdToken, linked), s.ownSecret(ctx, s.mailPasswords, mailPassword, mailbox),
		s.sweepLogins(ctx))
}

// ownSecret leaves in f only the value under name, and that only while it is used. When Read had several people, the
// values were kept by the person's id: the owner's is taken over, the others' go.
func (s *Store) ownSecret(ctx context.Context, f *secrets.File, name string, used bool) error {
	have, err := f.Load()
	if err != nil {
		return err
	}
	if o, err := s.Owner(ctx); err == nil && have.Get(name) == "" && have.Get(o.ID) != "" {
		if err := f.Set(name, have.Get(o.ID)); err != nil {
			return err
		}
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	return f.Sweep(func(n string) bool { return used && n == name })
}
