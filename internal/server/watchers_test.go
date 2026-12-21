package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

func TestWatchers(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/watchers", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)

	// A hook that keeps what it is told.
	var mu sync.Mutex
	var got []told
	var headers []http.Header
	var bodies [][]byte
	hook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var m told
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &m)
		mu.Lock()
		got, headers, bodies = append(got, m), append(headers, r.Header.Clone()), append(bodies, body)
		mu.Unlock()
	}))
	t.Cleanup(hook.Close)

	b.must(400, "POST", "/api/v1/watchers", map[string]any{"name": "Nothing"})
	b.must(400, "POST", "/api/v1/watchers", map[string]any{"words": "funding", "hook": "ftp://example.com/x"})
	w := b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "funding", "hook": hook.URL})["watcher"].(map[string]any)
	if w["name"] != "funding" {
		t.Fatalf("a watcher is named by its words: %v", w)
	}
	id := w["id"].(string)
	// What was already there is not new.
	list := b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["new"].(float64) != 0 {
		t.Fatalf("watchers %v", list)
	}

	n.Store(8)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	if w := b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)[0].(map[string]any); w["new"].(float64) != 2 {
		t.Fatalf("2 new funding rounds: %v", w)
	}
	if items := b.must(200, "GET", "/api/v1/items?show=all&watcher="+id, nil)["items"].([]any); len(items) != 8 {
		t.Fatalf("the watcher finds every funding round: %d", len(items))
	}
	b.must(404, "GET", "/api/v1/items?watcher=nope", nil)

	// The hook is told once, of the two, when its time comes; then not again for the same.
	later := time.Now().Add(tellEvery + time.Minute)
	s.Now = func() time.Time { return later }
	for range 2 {
		if err := s.tellPass(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	if len(got) != 1 || got[0].Watcher != "funding" || len(got[0].Articles) != 2 {
		t.Fatalf("told %+v", got)
	}
	// Signed as Standard Webhooks sign: a receiver checks it with the key the app shows.
	secret := b.must(200, "GET", "/api/v1/watchers/key", nil)["key"].(string)
	key, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, "whsec_"))
	if err != nil || !strings.HasPrefix(secret, "whsec_") {
		t.Fatalf("key %q: %v", secret, err)
	}
	h := headers[0]
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(h.Get("Webhook-Id") + "." + h.Get("Webhook-Timestamp") + "."))
	mac.Write(bodies[0])
	if want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)); h.Get("Webhook-Signature") != want || h.Get("Webhook-Id") == "" {
		t.Fatalf("signature %q, want %q (id %q)", h.Get("Webhook-Signature"), want, h.Get("Webhook-Id"))
	}
	mu.Unlock()
	if renewed := b.must(200, "POST", "/api/v1/watchers/key", nil)["key"].(string); renewed == secret {
		t.Fatal("the key was not renewed")
	}
	tok := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "script"})["secret"].(string)}
	tok.must(403, "GET", "/api/v1/watchers/key", nil)

	// Looking at it: nothing new.
	b.must(204, "POST", "/api/v1/watchers/"+id+"/seen", nil)
	if w := b.must(200, "GET", "/api/v1/watchers", nil)["watchers"].([]any)[0].(map[string]any); w["new"].(float64) != 0 {
		t.Fatalf("seen: %v", w)
	}
	b.must(204, "PATCH", "/api/v1/watchers/"+id, map[string]any{"name": "Money", "words": "funding round"})
	b.must(404, "PATCH", "/api/v1/watchers/nope", map[string]any{"words": "x"})
	b.must(204, "DELETE", "/api/v1/watchers/"+id, nil)
	b.must(404, "DELETE", "/api/v1/watchers/"+id, nil)
}

func TestWatcherHooksArePublic(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.Client = outbound.New("test", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	for _, hook := range []string{"http://127.0.0.1/hook", "http://localhost:9/x", "http://[::1]/x", "https://user@example.com/x"} {
		b.must(400, "POST", "/api/v1/watchers", map[string]any{"words": "x", "hook": hook})
	}
	b.must(201, "POST", "/api/v1/watchers", map[string]any{"words": "x", "hook": "https://ntfy.sh/read"})
}

func TestWatchersForAgents(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, n := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}

	if out, bad := tool(t, agent, "watch", map[string]any{"words": "  "}); !bad {
		t.Fatalf("nothing to watch: %v", out)
	}
	if out, bad := tool(t, agent, "watch", map[string]any{"words": "funding", "hook": "https://example.com"}); !bad {
		t.Fatalf("an agent sets no address: %v", out)
	}
	out, _ := tool(t, agent, "watch", map[string]any{"words": "funding"})
	id := out["watcher"].(map[string]any)["id"].(string)
	n.Store(7)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	list, _ := tool(t, agent, "list_watchers", nil)
	if w := list["watchers"].([]any)[0].(map[string]any); w["new"].(float64) != 1 {
		t.Fatalf("watchers %v", list)
	}
	news, _ := tool(t, agent, "watcher_news", map[string]any{"id": id})
	if len(news["articles"].([]any)) != 1 {
		t.Fatalf("news %v", news)
	}
	all, _ := tool(t, agent, "watcher_news", map[string]any{"id": id, "all": true})
	if len(all["articles"].([]any)) != 7 {
		t.Fatalf("all %v", all)
	}
}
