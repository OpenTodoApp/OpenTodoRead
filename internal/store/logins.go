package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// keptLogin is a source's name and password in their secrets file, under the source's id.
type keptLogin struct {
	Site     string `json:"site"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// SourceLogin is the name and password a source is read with, or nil.
func (s *Store) SourceLogin(sourceID string) (*outbound.Login, error) {
	raw, err := s.sourceLogins.Get(sourceID)
	if err != nil || raw == "" {
		return nil, err
	}
	var k keptLogin
	if json.Unmarshal([]byte(raw), &k) != nil {
		return nil, fmt.Errorf("the name and password of source %s cannot be read", sourceID) // never what is there
	}
	return &outbound.Login{Site: k.Site, Name: k.Name, Password: k.Password}, nil
}

// SetSourceLogin keeps the name and password a followed source is read with; nil forgets them. The source is fetched
// whole at the next look: what it answers may depend on who asks.
func (s *Store) SetSourceLogin(ctx context.Context, sourceID string, login *outbound.Login, now time.Time) error {
	if ok, err := s.Follows(ctx, sourceID); err != nil {
		return err
	} else if !ok {
		return ErrNotFound
	}
	raw := ""
	if login != nil {
		b, err := json.Marshal(keptLogin(*login)) // #nosec G117 -- goes only to the secrets file (0600), the one place a login is kept
		if err != nil {
			return err
		}
		raw = string(b)
	}
	if err := s.sourceLogins.Set(sourceID, raw); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, "UPDATE sources SET etag = '', last_modified = '', next_fetch = ? WHERE id = ?", now.Unix(), sourceID)
	return err
}

// sweepLogins forgets the names and passwords of sources no longer followed.
func (s *Store) sweepLogins(ctx context.Context) error {
	kept, err := s.sourceLogins.Load()
	if err != nil || len(kept) == 0 {
		return err
	}
	for id := range kept {
		if ok, err := s.Follows(ctx, id); err != nil {
			return err
		} else if !ok {
			if err := s.sourceLogins.Delete(id); err != nil {
				return err
			}
		}
	}
	return nil
}
