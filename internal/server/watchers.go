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
// tells that address of new matches, and one that notifies tells the person's devices (push.go), at most every tellEvery.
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
	errWatcher   = &failure{http.StatusBadRequest, "watcher", "A watcher needs words to look for or someone or something to follow."}
	errHook      = &failure{http.StatusBadRequest, "hook", "The address to tell must be http or https, on a network this server may reach."}
	errNoWatcher = &failure{http.StatusNotFound, "not_found", "This person has no such watcher; list_watchers names them."}
	errWebWords  = &failure{http.StatusBadRequest, "web_words", "The web is searched with words, \"exact words\", -word, title:, author: and -site: only, and at least one to look for."}
	errWebMost   = &failure{http.StatusConflict, "web_most", "At most " + strconv.Itoa(store.MostWebWatchers) + " watchers look on the web, to stay within the free searches of a month."}
	errNoHooks   = &failure{http.StatusForbidden, "demo", "The demo tells no address and no device."}
)

// watcherErr is what the store says of a watcher, as the API says it.
func watcherErr(err error) error {
	switch {
	case errors.Is(err, store.ErrWatcher):
		return errWatcher
	case errors.Is(err, store.ErrWebWords):
		return errWebWords
	case errors.Is(err, store.ErrWebMost):
		return errWebMost
	case errors.Is(err, store.ErrNotFound):
		return errNoWatcher
	}
	return err
}

func (s *Server) watchers(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Watchers(r.Context(), s.Now())
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.Watcher{}
	}
	for i := range list {
		_, now := s.webNow.Load(list[i].ID)
		list[i].WebNow = now || list[i].Web && list[i].WebAt.IsZero()
	}
	s.answer(w, http.StatusOK, map[string]any{"watchers": list})
	return nil
}

// checkWatcher refuses an address the server would not reach, the web without an engine or beyond what it is for, and on
// the demo telling anyone and the web. was says that it looked on the web already.
func (s *Server) checkWatcher(ctx context.Context, w *store.Watcher, was bool) error {
	if languageName[w.Lang] == "" {
		w.Lang = ""
	}
	if w.Web && !was {
		if s.Demo {
			return errDemo
		}
		if _, ok, err := s.engine(ctx); err != nil {
			return err
		} else if !ok {
			return errNoEngine
		}
		if err := s.Store.WebRoom(ctx, w.ID); err != nil {
			return watcherErr(err)
		}
	}
	if s.Demo && (w.Hook != "" || w.Notify) {
		return errNoHooks
	}
	if w.Hook == "" {
		return nil
	}
	u, err := url.Parse(w.Hook)
	if err != nil || s.Client.Check(u) != nil {
		return errHook
	}
	return nil
}

// newWatcher keeps a new watcher, and has it look on the web at once if it is to.
func (s *Server) newWatcher(ctx context.Context, w *store.Watcher) error {
	w.ID = ""
	if err := s.checkWatcher(ctx, w, false); err != nil {
		return err
	}
	if err := s.Store.AddWatcher(ctx, w, s.Now()); err != nil {
		return watcherErr(err)
	}
	if w.Web {
		s.wakeWeb()
	}
	return nil
}

// keepWatcher keeps what changed in a watcher; web says whether it looked on the web before.
func (s *Server) keepWatcher(ctx context.Context, w *store.Watcher, web bool) error {
	if err := s.checkWatcher(ctx, w, web); err != nil {
		return err
	}
	if err := s.Store.ChangeWatcher(ctx, w, s.Now()); err != nil {
		return watcherErr(err)
	}
	if w.Web {
		s.wakeWeb()
	}
	return nil
}

func (s *Server) addWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in store.Watcher
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.newWatcher(r.Context(), &in); err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"watcher": in})
	return nil
}

// changeWatcher changes what the request names; the rest stays as it is.
func (s *Server) changeWatcher(w http.ResponseWriter, r *http.Request, v *visitor) error {
	in, err := s.Store.Watcher(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	web := in.Web
	if err := read(r, in); err != nil {
		return err
	}
	in.ID = r.PathValue("id")
	if err := s.keepWatcher(r.Context(), in, web); err != nil {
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

// notifier tells the hooks and the devices of watchers what they found, until ctx ends.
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

// tellPass tells what watchers and sources have to tell.
func (s *Server) tellPass(ctx context.Context) error {
	if s.Demo {
		return nil
	}
	return errors.Join(s.tellWatchers(ctx), s.tellSources(ctx))
}

// tellWatchers tells each watcher's hook, and the person's devices when it notifies, of its matches fetched since it last
// told, at most every tellEvery. One that fails is not retried for what it missed: the next message names what is new
// then.
func (s *Server) tellWatchers(ctx context.Context) error {
	now := s.Now()
	list, err := s.Store.WatchersToTell(ctx, now.Add(-tellEvery))
	if err != nil {
		return err
	}
	for i := range list {
		w := &list[i]
		q := w.UntoldQuery(now)
		q.Limit = tellMost
		found, err := s.Store.Items(ctx, q)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			continue
		}
		var upTo int64
		for i := range found {
			upTo = max(upTo, found[i].ID)
		}
		if w.Hook != "" {
			if err := s.tellHook(ctx, w, found, upTo, now); err != nil {
				return err
			}
		}
		if w.Notify {
			if err := s.notify(ctx, w, found, now); err != nil {
				return err
			}
		}
		if err := s.Store.Told(ctx, w.ID, upTo, now); err != nil {
			return err
		}
	}
	return nil
}

// tellHook sends a watcher's address what it found.
func (s *Server) tellHook(ctx context.Context, w *store.Watcher, found []store.Item, upTo int64, now time.Time) error {
	msg := told{Watcher: w.Name, Message: w.Name + ": " + found[0].Title}
	for _, it := range found {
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
	return nil
}
