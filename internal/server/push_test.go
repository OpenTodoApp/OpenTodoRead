package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/push/pushtest"
)

// pushService is a push service that keeps what it is sent, and answers status.
type pushService struct {
	*httptest.Server
	mu      sync.Mutex
	status  int
	bodies  [][]byte
	headers []http.Header
}

func newPushService(t *testing.T) *pushService {
	p := &pushService{status: http.StatusCreated}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.bodies, p.headers = append(p.bodies, body), append(p.headers, r.Header.Clone())
		w.WriteHeader(p.status)
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *pushService) answer(status int) { p.mu.Lock(); p.status = status; p.mu.Unlock() }

// taken opens what was sent since the last call.
func (p *pushService) taken(t *testing.T, there *pushtest.Browser) (all []pushed, headers []http.Header) {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, body := range p.bodies {
		plain, err := there.Open(body)
		if err != nil {
			t.Fatal(err)
		}
		var m pushed
		if err := json.Unmarshal(plain, &m); err != nil {
			t.Fatal(err)
		}
		all = append(all, m)
	}
	headers = p.headers
	p.bodies, p.headers = nil, nil
	return all, headers
}

// allow allows the browser b, then points it at the push service of the test, which has no https.
func allow(t *testing.T, s *Server, b *browser, p *pushService) *pushtest.Browser {
	t.Helper()
	there := pushtest.New()
	p256dh, auth := there.Keys()
	d := b.must(200, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/send/1", "p256dh": p256dh, "auth": auth})["device"].(map[string]any)
	if d["here"] != true || d["endpoint"] != nil || d["auth"] != nil {
		t.Fatalf("device %v", d)
	}
	list, err := s.Store.Devices(t.Context())
	if err != nil || len(list) == 0 {
		t.Fatal(list, err)
	}
	last := list[len(list)-1]
	last.Endpoint = p.URL + "/send/1"
	if err := s.Store.AllowDevice(t.Context(), &last, s.Now()); err != nil {
		t.Fatal(err)
	}
	return there
}

func TestWatchersNotifyDevices(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	service := newPushService(t)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/push", nil)
	b.must(401, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/1"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)["id"].(string)
	b.must(404, "POST", "/api/v1/push/test", nil)
	there := allow(t, s, b, service)

	clock := time.Now()
	s.Now = func() time.Time { return clock }
	arrive := func(count int32) {
		t.Helper()
		n.Store(count)
		b.must(200, "POST", "/api/v1/sources/"+src+"/refresh", nil)
	}
	pass := func() ([]pushed, []http.Header) {
		t.Helper()
		clock = clock.Add(tellEvery + time.Minute)
		if err := s.tellPass(t.Context()); err != nil {
			t.Fatal(err)
		}
		return service.taken(t, there)
	}

	// Off until turned on, and then not for what it found before.
	id := b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "funding", "name": "Money"})["watcher"].(map[string]any)["id"].(string)
	arrive(8)
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("it does not notify: %v", got)
	}
	b.must(204, "PATCH", "/api/v1/watchers/"+id, map[string]any{"notify": true})
	if w := b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)[0].(map[string]any); w["name"] != "Money" || w["words"] != "funding" || w["notify"] != true {
		t.Fatalf("the rest stays: %v", w)
	}
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("found before: %v", got)
	}

	// Several finds are one notification, which only this browser opens and this server signed.
	b.must(204, "POST", "/api/v1/watchers/"+id+"/seen", nil)
	arrive(11)
	got, headers := pass()
	if len(got) != 1 || got[0].Watcher != id || got[0].Title != "Money" || got[0].Body != "Startup 10 raises funding round (+2)" {
		t.Fatalf("notified %+v", got)
	}
	key := b.must(200, "GET", "/api/v1/push", nil)["key"].(string)
	if claims, err := pushtest.Claims(headers[0].Get("Authorization"), key); err != nil || claims["aud"] != service.URL {
		t.Fatalf("claims %v, %v", claims, err)
	}
	if headers[0].Get("Topic") != id || headers[0].Get("TTL") != "86400" || headers[0].Get("Content-Encoding") != "aes128gcm" {
		t.Fatalf("headers %v", headers[0])
	}
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("told twice: %v", got)
	}

	// Not what the person already looked at.
	arrive(12)
	b.must(204, "POST", "/api/v1/watchers/"+id+"/seen", nil)
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("already seen: %v", got)
	}

	// Looking for something else starts from now.
	b.must(204, "PATCH", "/api/v1/watchers/"+id, map[string]any{"words": "startup"})
	if got, _ := pass(); len(got) != 0 {
		t.Fatalf("other words, old articles: %v", got)
	}

	// The service refuses one: the device says so, and stays. It says the browser is gone: the device goes.
	service.answer(http.StatusTooManyRequests)
	b.must(502, "POST", "/api/v1/push/test", nil)
	service.taken(t, there)
	if d := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)[0].(map[string]any); d["problem"] != "429" || d["here"] != true || d["sentAt"] == nil {
		t.Fatalf("device %v", d)
	}
	service.answer(http.StatusCreated)
	b.must(204, "POST", "/api/v1/push/test", nil)
	if got, _ := service.taken(t, there); len(got) != 1 || got[0] != (pushed{}) {
		t.Fatalf("test %v", got)
	}
	if d := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)[0].(map[string]any); d["problem"] != nil {
		t.Fatalf("it went through: %v", d)
	}
	service.answer(http.StatusGone)
	arrive(13)
	if got, _ := pass(); len(got) != 1 {
		t.Fatalf("notified %v", got)
	}
	if d := b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any); len(d) != 0 {
		t.Fatalf("gone: %v", d)
	}
}

func TestDevicesAreAllowedByThePerson(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	service := newPushService(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	p256dh, auth := pushtest.New().Keys()
	s.Client = outbound.New("test", false)
	for _, bad := range []map[string]string{
		{"endpoint": "http://push.example.net/1", "p256dh": p256dh, "auth": auth},
		{"endpoint": "https://127.0.0.1/1", "p256dh": p256dh, "auth": auth},
		{"endpoint": "https://push.example.net/1", "p256dh": auth, "auth": auth},
		{"endpoint": "https://push.example.net/1", "p256dh": p256dh},
	} {
		b.must(400, "PUT", "/api/v1/push/device", bad)
	}
	allow(t, s, b, service)

	// A second sign-in is a second device; the first sees it and can remove it.
	phone := &browser{t: t, s: s}
	phone.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	allow(t, s, phone, &pushService{Server: &httptest.Server{URL: "https://push.example.net/2"}})
	devices := func() []any {
		t.Helper()
		return b.must(200, "GET", "/api/v1/push", nil)["devices"].([]any)
	}
	list := devices()
	if len(list) != 2 || list[0].(map[string]any)["here"] != true || list[1].(map[string]any)["here"] != nil {
		t.Fatalf("devices %v", list)
	}

	// A token sees them, turns a watcher on, and allows or removes none.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	agent.must(403, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/3", "p256dh": p256dh, "auth": auth})
	agent.must(403, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	agent.must(403, "POST", "/api/v1/push/test", nil)
	agent.must(200, "GET", "/api/v1/push", nil)
	w, _ := tool(t, agent, "watch", map[string]any{"words": "funding"})
	id := w["watcher"].(map[string]any)["id"].(string)
	if out, bad := tool(t, agent, "change_watcher", map[string]any{"id": id, "notify": true}); bad || out["watcher"].(map[string]any)["notify"] != true || out["watcher"].(map[string]any)["words"] != "funding" {
		t.Fatalf("changed %v", out)
	}
	for _, bad := range []map[string]any{{"id": "nope", "notify": true}, {"id": id, "words": "-funding"}} {
		if out, failed := tool(t, agent, "change_watcher", bad); !failed {
			t.Fatalf("changed %v", out)
		}
	}
	if out, _ := tool(t, agent, "list_watchers", nil); len(out["devices"].([]any)) != 2 {
		t.Fatalf("devices %v", out)
	}

	b.must(204, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	b.must(404, "DELETE", "/api/v1/push/devices/"+list[1].(map[string]any)["id"].(string), nil)
	// Signing out ends the device's notifications.
	allow(t, s, phone, &pushService{Server: &httptest.Server{URL: "https://push.example.net/2"}})
	if len(devices()) != 2 {
		t.Fatal("allowed again")
	}
	phone.must(204, "POST", "/api/v1/signout", nil)
	if list := devices(); len(list) != 1 || list[0].(map[string]any)["here"] != true {
		t.Fatalf("signed out: %v", list)
	}
}

func TestTheDemoNotifiesNoOne(t *testing.T) {
	s := newServer(t, "http://localhost:8080", true)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/demo", nil)
	p256dh, auth := pushtest.New().Keys()
	b.must(403, "GET", "/api/v1/push", nil)
	b.must(403, "PUT", "/api/v1/push/device", map[string]string{"endpoint": "https://push.example.net/1", "p256dh": p256dh, "auth": auth})
	b.must(403, "POST", "/api/v1/watchers", map[string]any{"words": "x", "notify": true})
	id := b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "x"})["watcher"].(map[string]any)["id"].(string)
	b.must(403, "PATCH", "/api/v1/watchers/"+id, map[string]any{"notify": true})
	src := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["id"]
	b.must(403, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []any{src}, "notify": true})
	b.must(403, "POST", "/api/v1/sources/bulk", map[string]any{"ids": []any{src}, "archive": true})
	b.must(403, "PUT", "/api/v1/push/device", map[string]any{"app": true})
}
