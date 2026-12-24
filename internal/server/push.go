package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/push"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Notifications on the devices the person allowed (OpenSpec: watchers, "Notifications on the person's devices"), with
// the browsers' own Web Push: only a watcher set to notify sends one, or the person who tries it.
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
	}
	if err := read(r, &in); err != nil {
		return err
	}
	b := push.Browser{Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth}
	u, err := url.Parse(in.Endpoint)
	if err != nil || len(in.Endpoint) > 2048 || u.Scheme != "https" || s.Client.Check(u) != nil || b.Check() != nil {
		return errDevice
	}
	d := store.Device{Session: v.session, Name: device(r), Endpoint: in.Endpoint, P256DH: in.P256DH, Auth: in.Auth}
	if err := s.Store.AllowDevice(r.Context(), &d, s.Now()); err != nil {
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
	if errors.Is(err, store.ErrNotFound) {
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

// pushed is what a device receives: the service worker (web/public/sw.js) shows it. Without a watcher it is a test.
type pushed struct {
	Watcher string `json:"watcher,omitempty"`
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
	devices, err := s.Store.Devices(ctx)
	if err != nil || len(devices) == 0 {
		return err
	}
	fresh, err := s.Store.CountItems(ctx, w.NewQuery(now))
	if err != nil {
		return err
	}
	title := []rune(first.Title)
	if len(title) > pushTitle {
		title = append(title[:pushTitle], '…')
	}
	m := pushed{Watcher: w.ID, Title: w.Name, Body: string(title)}
	if fresh > 1 {
		m.Body += " (+" + strconv.Itoa(fresh-1) + ")"
	}
	for i := range devices {
		if _, err := s.push(ctx, &devices[i], m, w.ID, now); err != nil {
			return err
		}
	}
	return nil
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
