package server

import (
	"strings"
	"testing"
)

func TestPasswordPeopleAndSourceNames(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	// A new password needs the old one, and works at once.
	b.must(401, "POST", "/api/v1/password", map[string]string{"old": "wrong one!", "new": "another long one"})
	b.must(204, "POST", "/api/v1/password", map[string]string{"old": "a long password", "new": "another long one"})
	(&browser{t: t, s: s}).must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "another long one"})

	// The owner removes an invited person, who is signed out for good.
	other := &browser{t: t, s: s}
	link := b.must(201, "POST", "/api/v1/invites", nil)["link"].(string)
	other.must(200, "POST", "/api/v1/join", map[string]string{"invite": link[strings.LastIndex(link, "/")+1:], "email": "b@example.com", "name": "B", "password": "a long password"})
	var id string
	for _, p := range b.must(200, "GET", "/api/v1/people", nil)["people"].([]any) {
		if p.(map[string]any)["email"] == "b@example.com" {
			id = p.(map[string]any)["id"].(string)
		}
	}
	other.must(403, "DELETE", "/api/v1/people/"+id, nil)
	b.must(204, "DELETE", "/api/v1/people/"+id, nil)
	other.must(401, "GET", "/api/v1/sources", nil)
	b.must(404, "DELETE", "/api/v1/people/"+id, nil)

	// A source has the name and folder the person gives it.
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL})["source"].(map[string]any)
	b.must(204, "PATCH", "/api/v1/sources/"+src["id"].(string), map[string]string{"name": "Mine", "folder": "Tech"})
	got := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)
	if got["name"] != "Mine" || got["folder"] != "Tech" {
		t.Fatalf("renamed %v", got)
	}
	b.must(404, "PATCH", "/api/v1/sources/nope", map[string]string{"name": "x"})
}
