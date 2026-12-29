package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/push"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Notifications on the devices the person allowed (OpenSpec: watchers, "Notifications on the person's devices"), with
// the browsers' own Web Push: only a watcher or a source set to notify sends one, or the person who tries it. The phone apps
// ask for theirs (notices.go).
const (
	// pushKeyName is the name of the key that signs them among the server's keys. Browsers are bound to it.
	pushKeyName = "push_key"
	// pushKept is how long a push service keeps one for a device that is off.
	pushKept    = 24 * time.Hour
	pushTimeout = 15 * time.Second
	// pushTitle is the most letters of an article's title in one: a phone shows fewer.
	pushTitle = 200
)

func (s *Server) pushRoutes() {
	s.handle("GET /api/v1/push", signedIn.demoDenied(), s.pushDevices)
	// A browser allows itself, by the session it is signed in with, when the person says yes to it.
	s.handle("PUT /api/v1/push/device", signedIn.demoDenied().humansOnly(), s.allowDevice)
	s.handle("DELETE /api/v1/push/devices/{id}", signedIn.demoDenied().humansOnly(), s.removeDevice)
	s.handle("POST /api/v1/push/test", signedIn.demoDenied().humansOnly(), s.testDevice)
}

var (
	errDevice    = &failure{http.StatusBadRequest, "device", "This is not a browser that can be notified: its address must be https, on a network this server may reach, with its keys."}
	errNoDevice  = &failure{http.StatusNotFound, "no_device", "Notifications are not on for this browser."}
	errNotPushed = &failure{http.StatusBadGateway, "not_sent", "The browser's push service did not take the notification."}
)

func (s *Server) pushKey(ctx context.Context) (*push.Key, error) {
	secret, err := s.Store.Key(ctx, pushKeyName)
	if err != nil {
		return nil, err
	}
	return push.NewKey(string(secret))
}

func (s *Server) pushDevices(w http.ResponseWriter, r *http.Request, v *visitor) error {
	key, err := s.pushKey(r.Context())
	if err != nil {
		return err
	}
	list, err := s.Store.Devices(r.Context())
	if err != nil {
		return err
	}
	for i := range list {
		list[i].Here = !v.token && string(list[i].Session) == string(v.session)
	}
	s.answer(w, http.StatusOK, map[string]any{"key": key.Public(), "devices": list})
	return nil
}

func (s *Server) allowDevice(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Endpoint string `json:"endpoint"`
		P256DH   string `json:"p256dh"`
		Auth     string `json:"auth"`
		App      bool   `json:"app"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if in.App { // it has no address: it asks, with the key of its widget
		return s.allow(w, r, &store.Device{Session: v.session, Name: device(r), App: true})
	}
	b := push.Browser{Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth}
	u, err := url.Parse(in.Endpoint)
	if err != nil || len(in.Endpoint) > 2048 || u.Scheme != "https" || s.Client.Check(u) != nil || b.Check() != nil {
		return errDevice
	}
	return s.allow(w, r, &store.Device{Session: v.session, Name: device(r), Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth})
}

func (s *Server) allow(w http.ResponseWriter, r *http.Request, d *store.Device) error {
	if err := s.Store.AllowDevice(r.Context(), d, s.Now()); err != nil {
		return err
	}
	d.Here = true
	s.answer(w, http.StatusOK, map[string]any{"device": d})
	return nil
}

func (s *Server) removeDevice(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RemoveDevice(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) testDevice(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	d, err := s.Store.DeviceOf(r.Context(), v.session)
	if errors.Is(err, store.ErrNotFound) || err == nil && d.App { // an app tries itself
		return errNoDevice
	} else if err != nil {
		return err
	}
	// The service worker has the words, in the device's language.
	if sent, err := s.push(r.Context(), d, pushed{}, "test", s.Now()); err != nil {
		return err
	} else if !sent {
		return errNotPushed
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// pushed is what a device receives: the service worker (web/public/sw.js) shows it. It opens a watcher, an article or a
// source; with none of them it is a test.
type pushed struct {
	Watcher string `json:"watcher,omitempty"`
	Item    int64  `json:"item,omitempty"`
	Source  string `json:"source,omitempty"`
	Title   string `json:"title,omitempty"`
	Body    string `json:"body,omitempty"`
}

// notify tells the person's devices what a watcher found that they have not looked at yet: the newest find, and how many
// more are new. It takes the place of the watcher's previous notification.
func (s *Server) notify(ctx context.Context, w *store.Watcher, found []store.Item, now time.Time) error {
	var first *store.Item
	for i := range found {
		if found[i].ID > w.SeenID {
			first = &found[i]
			break
		}
	}
	if first == nil {
		return nil
	}
	fresh, err := s.Store.CountItems(ctx, w.NewQuery(now))
	if err != nil {
		return err
	}
	return s.tellDevices(ctx, &store.Notice{Watcher: w.ID, Item: first.ID, More: max(0, fresh-1), Title: w.Name, Body: first.Title}, now)
}

// sourceMost is how many articles of a source that arrive together are told one by one; more are told as one.
const sourceMost = 3

// tellSources tells the person's devices of the new articles of the sources that notify: each, or the newest and how many
// more when many came together. What is not among the unread, by a rule or a mute, is not told.
func (s *Server) tellSources(ctx context.Context) error {
	now := s.Now()
	list, err := s.Store.SourcesToTell(ctx)
	if err != nil {
		return err
	}
	for _, src := range list {
		// Told first: one that fails is not sent again, as with a watcher.
		if err := s.Store.SourceTold(ctx, src.ID, src.Newest); err != nil {
			return err
		}
		if src.From < 0 { // its first fetch: nothing in it is new
			continue
		}
		q := store.Query{SourceID: src.ID, Unread: true, After: src.From, Now: now, Limit: sourceMost + 1}
		found, err := s.Store.Items(ctx, q)
		if err != nil {
			return err
		}
		// What arrived since the list was made is for the next pass.
		found = slices.DeleteFunc(found, func(it store.Item) bool { return it.ID > src.Newest })
		if len(found) > sourceMost {
			n, err := s.Store.CountItems(ctx, q)
			if err != nil {
				return err
			}
			if err := s.tellDevices(ctx, &store.Notice{Source: src.ID, Item: found[0].ID, More: n - 1, Title: src.Name, Body: found[0].Title}, now); err != nil {
				return err
			}
			continue
		}
		for _, it := range slices.Backward(found) { // the newest last, so it is on top
			if err := s.tellDevices(ctx, &store.Notice{Source: src.ID, Item: it.ID, Title: src.Name, Body: it.Title}, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// tellDevices sends one notification to each browser allowed, and leaves it for the phone apps, which ask.
func (s *Server) tellDevices(ctx context.Context, n *store.Notice, now time.Time) error {
	devices, err := s.Store.Devices(ctx)
	if err != nil {
		return err
	}
	if title := []rune(n.Body); len(title) > pushTitle {
		n.Body = string(title[:pushTitle]) + "…"
	}
	if n.More > 0 {
		n.Body += " (+" + strconv.Itoa(n.More) + ")"
	}
	if slices.ContainsFunc(devices, func(d store.Device) bool { return d.App }) {
		if err := s.Store.AddNotice(ctx, n, now, now.Add(-pushKept)); err != nil {
			return err
		}
	}
	m, topic := messageOf(n)
	for i := range devices {
		if devices[i].App {
			continue
		}
		if _, err := s.push(ctx, &devices[i], m, topic, now); err != nil {
			return err
		}
	}
	return nil
}

// messageOf is a notice as a device receives it, and the name under which a newer one takes its place.
func messageOf(n *store.Notice) (m pushed, topic string) {
	m = pushed{Title: n.Title, Body: n.Body}
	switch {
	case n.Watcher != "":
		m.Watcher, topic = n.Watcher, n.Watcher
	case n.More > 0:
		m.Source, topic = n.Source, n.Source
	default:
		m.Item, topic = n.Item, "item-"+strconv.FormatInt(n.Item, 10)
	}
	return m, topic
}

// push sends one device a message and says whether its push service took it. A device its service no longer knows is
// forgotten; any other failure is noted on it, for the settings to show. The error is this server's own.
func (s *Server) push(ctx context.Context, d *store.Device, m pushed, topic string, now time.Time) (bool, error) {
	key, err := s.pushKey(ctx)
	if err != nil {
		return false, err
	}
	body, err := json.Marshal(m)
	if err != nil {
		return false, err
	}
	msg, err := key.Write(&push.Browser{Endpoint: d.Endpoint, P256DH: d.P256DH, Auth: d.Auth}, body, topic, pushKept, now)
	if err != nil {
		return false, err
	}
	sending, cancel := context.WithTimeout(ctx, pushTimeout)
	defer cancel()
	a, err := s.Client.Send(sending, http.MethodPost, d.Endpoint, msg.Header, msg.Body, 64<<10)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	problem := ""
	switch {
	case err != nil:
		problem = "unreachable"
	case a.Status == http.StatusNotFound || a.Status == http.StatusGone:
		s.Log.Info("a device no longer takes notifications", "device", d.ID)
		if err := s.Store.RemoveDevice(ctx, d.ID); err != nil && !errors.Is(err, store.ErrNotFound) {
			return false, err
		}
		return false, nil
	case a.Status >= 300:
		problem = strconv.Itoa(a.Status)
	}
	if problem != "" {
		// Not the error: it names the device's address, which only the device and this server should know.
		s.Log.Warn("notifying a device", "device", d.ID, "problem", problem)
	}
	return problem == "", s.Store.DeviceSent(ctx, d.ID, problem, now)
}
