package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const keysSetting = "keys"

// ownKeys are the keyboard shortcuts the person changed: what one does, as the app names it, with the keys that do it, as
// they are read: "j", "Shift+↓", "g t" (one after the other). The app knows what there is to do; the server only keeps it.
type ownKeys map[string][]string

var (
	anAction = regexp.MustCompile(`^[a-zA-Z]{1,40}$`)
	errKeys  = &failure{http.StatusBadRequest, "keys", "keys is an object: what a shortcut does, by its name in the app, with a list of at most 6 keys, such as \"next\": [\"j\", \"↓\"]."}
)

func (k ownKeys) valid() bool {
	if len(k) > 100 {
		return false
	}
	for action, keys := range k {
		if !anAction.MatchString(action) || keys == nil || len(keys) > 6 {
			return false
		}
		for _, key := range keys {
			if key == "" || utf8.RuneCountInString(key) > 24 {
				return false
			}
		}
	}
	return true
}

func (s *Server) ownKeys(ctx context.Context) (ownKeys, error) {
	keys := ownKeys{}
	raw, err := s.Store.Setting(ctx, keysSetting)
	if errors.Is(err, store.ErrNotFound) {
		return keys, nil
	}
	if err != nil {
		return nil, err
	}
	return keys, json.Unmarshal(raw, &keys)
}
