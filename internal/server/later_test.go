package server

import (
	"fmt"
	"testing"
	"time"
)

func TestLater(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	list := func(show string) []any { return b.must(200, "GET", "/api/v1/items?show="+show, nil)["items"].([]any) }
	unread := list("unread")
	all := len(unread)
	count := func() int {
		return int(b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["unread"].(float64))
	}
	if all < 3 {
		t.Fatalf("unread: %d", all)
	}
	first, second := unread[0].(map[string]any), unread[1].(map[string]any)
	id := func(it map[string]any) string { return fmt.Sprintf("/api/v1/items/%v", it["id"]) }

	// When there is time: out of the unread, in later, until read.
	b.must(204, "PATCH", id(first), map[string]any{"later": "someday"})
	// Until tonight: the same, until then.
	tonight := time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339)
	b.must(204, "PATCH", id(second), map[string]any{"later": tonight})
	if u, l := list("unread"), list("later"); len(u) != all-2 || len(l) != 2 {
		t.Fatalf("2 fewer unread, 2 later: %d %d", len(u), len(l))
	}
	// The source's count is what the list to read holds: it does not promise what was put off.
	if n := count(); n != all-2 {
		t.Fatalf("the source counts %d unread, the list has %d", n, all-2)
	}
	if l := list("later"); l[0].(map[string]any)["later"] != "someday" && l[1].(map[string]any)["later"] != "someday" {
		t.Fatalf("someday: %v", l)
	}
	b.must(400, "PATCH", id(first), map[string]any{"later": "2020-01-01T00:00:00Z"})
	b.must(400, "PATCH", id(first), map[string]any{"later": "tomorrow"})
	b.must(404, "PATCH", "/api/v1/items/999999", map[string]any{"later": "someday"})

	// Marking all read leaves what was put off.
	b.must(200, "POST", "/api/v1/items/read", map[string]any{"upTo": 1 << 40})
	if l := list("later"); len(l) != 2 {
		t.Fatalf("still later: %d", len(l))
	}
	// After tonight it is back among the unread, and still under later.
	s.Now = func() time.Time { return time.Now().Add(4 * time.Hour) }
	if u := list("unread"); len(u) != 1 || u[0].(map[string]any)["id"] != second["id"] {
		t.Fatalf("back tonight: %v", u)
	}
	if n := count(); n != 1 {
		t.Fatalf("back in the count: %d", n)
	}
	// Read: gone from later. Taken back: gone too.
	b.must(204, "PATCH", id(second), map[string]any{"read": true})
	b.must(204, "PATCH", id(first), map[string]any{"later": ""})
	if l := list("later"); len(l) != 0 {
		t.Fatalf("nothing later: %v", l)
	}

	// Opened, so read, and then put off: it is still to read, and Later has it. With read said too, it is read.
	b.must(204, "PATCH", id(first), map[string]any{"read": true})
	b.must(204, "PATCH", id(first), map[string]any{"later": "someday"})
	if l := list("later"); len(l) != 1 || l[0].(map[string]any)["read"] != false {
		t.Fatalf("put off after opening: %v", l)
	}
	if n := b.must(200, "GET", "/api/v1/sources", nil)["later"]; n != float64(1) {
		t.Fatalf("counted under later: %v", n)
	}
	b.must(204, "PATCH", id(first), map[string]any{"later": "someday", "read": true})
	if l := list("later"); len(l) != 0 {
		t.Fatalf("read has the last word: %v", l)
	}
}
