package server

import "testing"

func TestPasswordAndSourceNames(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	// A new password needs the old one, and works at once and ends the other sign-ins.
	b.must(401, "POST", "/api/v1/password", map[string]string{"old": "wrong one!", "new": "another long one"})
	elsewhere := &browser{t: t, s: s}
	elsewhere.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	b.must(204, "POST", "/api/v1/password", map[string]string{"old": "a long password", "new": "another long one"})
	elsewhere.must(401, "GET", "/api/v1/sources", nil)
	elsewhere.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "another long one"})

	// A source has the name and folder the person gives it.
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL})["source"].(map[string]any)
	b.must(204, "PATCH", "/api/v1/sources/"+src["id"].(string), map[string]string{"name": "Mine", "folder": "Tech"})
	got := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)
	if got["name"] != "Mine" || got["folder"] != "Tech" {
		t.Fatalf("renamed %v", got)
	}
	b.must(404, "PATCH", "/api/v1/sources/nope", map[string]string{"name": "x"})
}
