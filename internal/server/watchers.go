package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Watchers are a person's standing questions over what arrives (OpenSpec change watchers). A watcher with a hook
// tells that address of new matches, at most every tellEvery.
const (
	tellEvery = 5 * time.Minute
	tellPass  = time.Minute
	tellMost  = 20 // articles named in one message
)

func (s *Server) watcherRoutes() {
	s.handle("GET /api/v1/watchers", signedIn, s.watchers)
	s.handle("POST /api/v1/watchers", signedIn, s.addWatcher)
	s.handle("PATCH /api/v1/watchers/{id}", signedIn, s.changeWatcher)
	s.handle("DELETE /api/v1/watchers/{id}", signedIn, s.removeWatcher)
	s.handle("POST /api/v1/watchers/{id}/seen", signedIn, s.seeWatcher)
	// The key that signs what hooks receive is a secret: shown and renewed in the app only.
	s.handle("GET /api/v1/watchers/key", signedIn.demoDenied().humansOnly(), s.hookKey)
	s.handle("POST /api/v1/watchers/key", signedIn.demoDenied().humansOnly(), s.renewHookKey)
}

// hookKeyName is the name of the key that signs hooks among the server's keys (<data>/secrets/server.json).
const hookKeyName = "hook_key"

// Hooks are signed as Standard Webhooks (https://www.standardwebhooks.com) sign them, so a receiver can check them with
// any of its libraries: webhook-id, webhook-timestamp, and webhook-signature "v1,<base64 HMAC-SHA256 of
// id.timestamp.body>", the key given to people as "whsec_<base64>".
func hookSecret(key []byte) string { return "whsec_" + base64.StdEncoding.EncodeToString(key) }

func signHook(key []byte, id string, at time.Time, body []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(id + "." + strconv.FormatInt(at.Unix(), 10) + "."))
	m.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(m.Sum(nil))
}

func (s *Server) hookKey(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	key, err := s.Store.Key(r.Context(), hookKeyName)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"key": hookSecret(key)})
	return nil
}

func (s *Server) renewHookKey(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	key, err := s.Store.RenewKey(r.Context(), hookKeyName)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]string{"key": hookSecret(key)})
	return nil
}

var (
	errWatcher = &failure{http.StatusBadRequest, "watcher", "A watcher needs words to look for or someone or something to follow."}
	errHook    = &failure{http.StatusBadRequest, "hook", "The address to tell must be http or https, on a network this server may reach."}
	errNoHooks = &failure{http.StatusForbidden, "demo", "The demo tells no address."}
)

func (s *Server) watchers(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Watchers(r.Context())
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.Watcher{}
	}
	s.answer(w, http.StatusOK, map[string]any{"watchers": list})
	return nil
}

// checkHook refuses an address the server would not reach, and any address on the demo.
func (s *Server) checkHook(hook string) error {
	if hook == "" {
		return nil
	}
	if s.Demo {
		return errNoHooks
	}
	u, err := url.Parse(hook)
	if err != nil || s.Client.Check(u) != nil {
		return errHook
	}
	return nil
}

func (s *Server) addWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in store.Watcher
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.checkHook(in.Hook); err != nil {
		return err
	}
	if err := s.Store.AddWatcher(r.Context(), &in, s.Now()); errors.Is(err, store.ErrWatcher) {
		return errWatcher
	} else if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"watcher": in})
	return nil
}

func (s *Server) changeWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in store.Watcher
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.checkHook(in.Hook); err != nil {
		return err
	}
	in.ID = r.PathValue("id")
	switch err := s.Store.ChangeWatcher(r.Context(), &in); {
	case errors.Is(err, store.ErrWatcher):
		return errWatcher
	case errors.Is(err, store.ErrNotFound):
		return errNotFound
	case err != nil:
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.RemoveWatcher(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) seeWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.SeeWatcher(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// notifier tells the hooks of watchers what they found, until ctx ends.
func (s *Server) notifier(ctx context.Context) {
	tick := time.NewTicker(tellPass)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if err := s.Observe.Run(ctx, jobWatchers, s.tellPass); err != nil && ctx.Err() == nil {
			s.Log.Warn("telling watchers", "error", err)
		}
	}
}

// told is what a hook receives: plain JSON that ntfy, chat bots and scripts can read.
type told struct {
	Watcher  string        `json:"watcher"`
	Message  string        `json:"message"`
	Articles []toldArticle `json:"articles"`
}

type toldArticle struct {
	Title  string `json:"title"`
	URL    string `json:"url"`
	Source string `json:"source"`
}

// tellPass tells each watcher's hook of its matches fetched since it was last told, at most every tellEvery. A hook
// that fails is not retried for what it missed: the next message names what is new then.
func (s *Server) tellPass(ctx context.Context) error {
	now := s.Now()
	list, err := s.Store.WatchersToTell(ctx, now.Add(-tellEvery))
	if err != nil || s.Demo {
		return err
	}
	for i := range list {
		w := &list[i]
		q := w.UntoldQuery()
		q.Limit = tellMost
		found, err := s.Store.Items(ctx, q)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			continue
		}
		msg := told{Watcher: w.Name, Message: w.Name + ": " + found[0].Title}
		var upTo int64
		for _, it := range found {
			upTo = max(upTo, it.ID)
			msg.Articles = append(msg.Articles, toldArticle{Title: it.Title, URL: it.URL, Source: it.SourceName})
		}
		if len(found) > 1 {
			msg.Message += " (+" + strconv.Itoa(len(found)-1) + ")"
		}
		body, _ := json.Marshal(msg)
		key, err := s.Store.Key(ctx, hookKeyName)
		if err != nil {
			return err
		}
		id := "msg_" + w.ID + "_" + strconv.FormatInt(upTo, 10)
		header := http.Header{"Content-Type": {"application/json"}, "Webhook-Id": {id},
			"Webhook-Timestamp": {strconv.FormatInt(now.Unix(), 10)}, "Webhook-Signature": {signHook(key, id, now, body)}}
		a, err := s.Client.Send(ctx, http.MethodPost, w.Hook, header, body, 64<<10)
		if err != nil || a.Status >= 300 {
			status := 0
			if a != nil {
				status = a.Status
			}
			s.Log.Warn("telling a watcher's address", "watcher", w.ID, "status", status, "error", err)
		}
		if err := s.Store.Told(ctx, w.ID, upTo, now); err != nil {
			return err
		}
	}
	return nil
}
