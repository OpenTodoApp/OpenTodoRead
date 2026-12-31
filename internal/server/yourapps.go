package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/opentodo"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The person's other apps of the family. OpenTodo keeps the list (its spec your-apps); a linked Read puts itself on it
// and keeps the last one it read, for the sidebar. None of this can make linking, unlinking or a pass fail.

const (
	appsSetting = "opentodo_apps"
	appsPut     = 24 * time.Hour  // how often Read says again where it is
	appsWait    = 5 * time.Second // how long leaving a list may take
	appsMost    = 20              // more than OpenTodo ever lists
)

// knownApps is what Read remembers of the list, for one link.
type knownApps struct {
	Base    string         `json:"base"`
	Account string         `json:"account"`
	Put     string         `json:"put"` // the address OpenTodo was last told
	PutAt   time.Time      `json:"putAt"`
	ReadAt  time.Time      `json:"readAt"`
	Apps    []opentodo.App `json:"apps"`
}

// The same rules as OpenTodo's internal/sync/apps.go.
var (
	appName = regexp.MustCompile(`^[a-z]{1,32}$`)
	appURL  = regexp.MustCompile(`^(?i:(https?)://([\p{L}\p{N}._-]+|\[[0-9a-f:.]+\])(:[0-9]{1,5})?)(/[^\p{C}\p{Z}?#\\]*)?$`)
)

// cleanAppURL is an address as the list has it, or "" when no app may have it, which keeps javascript: out of a link.
func cleanAppURL(u string) string {
	m := appURL.FindStringSubmatchIndex(u)
	if m == nil || utf8.RuneCountInString(u) > 500 {
		return ""
	}
	path := len(u)
	if m[8] >= 0 {
		path = m[8]
	}
	return strings.ToLower(u[:path]) + strings.TrimRight(u[path:], "/")
}

// ownAddress is where people open this Read, or "" while the server does not know.
func (s *Server) ownAddress(ctx context.Context) string {
	if s.PublicURL == nil {
		if _, err := s.Store.Setting(ctx, "address"); err != nil {
			return ""
		}
	}
	return cleanAppURL(s.address(ctx))
}

// knownAppsOf is what is remembered for this link; nothing, when it was for another one.
func (s *Server) knownAppsOf(ctx context.Context, l *store.OTDLink) knownApps {
	k := knownApps{}
	if raw, err := s.Store.Setting(ctx, appsSetting); err == nil {
		_ = json.Unmarshal(raw, &k) // a broken value is none
	}
	if k.Base != l.URL || k.Account != l.Account {
		return knownApps{Base: l.URL, Account: l.Account}
	}
	return k
}

// syncApps tells OpenTodo where Read is, when it is linked (now), when that changed and once a day, and reads the list.
func (s *Server) syncApps(ctx context.Context, now bool) {
	s.appsMu.Lock()
	defer s.appsMu.Unlock()
	l, c, err := s.otdClient(ctx)
	if err != nil {
		return // not linked, or an address this server may not reach: the pass says so
	}
	k := s.knownAppsOf(ctx, l)
	at := s.Now()
	if !now && at.Sub(k.ReadAt) < otdEvery/2 {
		return // woken by a change here, not by the clock
	}
	own := s.ownAddress(ctx)
	put := own != "" && (now || own != k.Put || at.Sub(k.PutAt) >= appsPut)
	var list []opentodo.App
	if put {
		list, err = c.PutApp(ctx, opentodo.App{App: "read", URL: own})
	}
	if !put || (err != nil && !errors.Is(err, opentodo.ErrNoApps)) {
		if err != nil {
			s.Log.Debug("saying where Read is to OpenTodo", "error", err)
		}
		list, err = c.Apps(ctx) // a full list, or a token that may not, still shows the others
	}
	switch {
	case errors.Is(err, opentodo.ErrNoApps):
		k.Put, k.PutAt, k.Apps = "", time.Time{}, nil // tried again at the next pass: it may be updated
	case err != nil:
		s.Log.Debug("reading the apps in OpenTodo", "error", err)
		return
	default:
		if put {
			k.Put, k.PutAt = own, at
		}
		k.Apps = list[:min(len(list), appsMost)]
	}
	k.ReadAt = at
	raw, err := json.Marshal(k)
	if err == nil {
		err = s.Store.SetSetting(ctx, appsSetting, raw)
	}
	if err != nil {
		s.Log.Warn("keeping the list of apps", "error", err)
	}
}

// leaveApps takes Read off the list and forgets it. An OpenTodo that does not answer keeps the entry: the person can
// remove it there.
func (s *Server) leaveApps(ctx context.Context) {
	s.appsMu.Lock()
	defer s.appsMu.Unlock()
	if _, c, err := s.otdClient(ctx); err == nil {
		short, cancel := context.WithTimeout(ctx, appsWait)
		defer cancel()
		if err := c.RemoveApp(short); err != nil {
			s.Log.Debug("leaving the list of apps in OpenTodo", "error", err)
		}
	}
	if err := s.Store.DeleteSetting(ctx, appsSetting); err != nil {
		s.Log.Warn("forgetting the list of apps", "error", err)
	}
}

// appOrder is the family's; another app comes after.
var appOrder = []string{"opentodo", "family", "read", "wall"}

func appPlace(app string) int {
	if i := slices.Index(appOrder, app); i >= 0 {
		return i
	}
	return len(appOrder)
}

// yourApps answers the other apps to show: none when Read is not linked, and OpenTodo at the link's address when the
// list does not say where it is.
func (s *Server) yourApps(w http.ResponseWriter, r *http.Request, v *visitor) error {
	out := []opentodo.App{}
	l, err := s.Store.OTDLink(r.Context())
	if errors.Is(err, store.ErrNotFound) {
		s.answer(w, http.StatusOK, map[string]any{"apps": out})
		return nil
	} else if err != nil {
		return err
	}
	k := s.knownAppsOf(r.Context(), l)
	own, home := s.ownAddress(r.Context()), false
	for _, a := range k.Apps {
		a.URL = cleanAppURL(a.URL)
		if a.URL == "" || !appName.MatchString(a.App) || (a.App == "read" && (a.URL == own || a.URL == k.Put)) {
			continue
		}
		home = home || a.App == "opentodo"
		out = append(out, a)
	}
	if u := cleanAppURL(l.URL); !home && u != "" {
		out = append(out, opentodo.App{App: "opentodo", URL: u})
	}
	slices.SortStableFunc(out, func(a, b opentodo.App) int {
		if d := appPlace(a.App) - appPlace(b.App); d != 0 {
			return d
		}
		return strings.Compare(a.App+" "+a.URL, b.App+" "+b.URL)
	})
	s.answer(w, http.StatusOK, map[string]any{"apps": out})
	return nil
}
