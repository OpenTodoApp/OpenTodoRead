package server

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
)

func photo(t *testing.T, side int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, side, side)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// The person changes their name and the address they sign in with, and cannot lock themselves out doing it.
func TestNameAndEmail(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "PATCH", "/api/v1/me", map[string]string{"name": "B"})
	b.must(401, "PUT", "/api/v1/me/email", map[string]string{"email": "b@example.com", "password": "a long password"})
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	b.must(400, "PATCH", "/api/v1/me", map[string]string{"name": "  "})
	if me := b.must(200, "PATCH", "/api/v1/me", map[string]string{"name": " Ada "})["me"].(map[string]any); me["name"] != "Ada" || me["email"] != "a@example.com" {
		t.Fatalf("renamed %v", me)
	}

	elsewhere := &browser{t: t, s: s}
	elsewhere.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	b.must(403, "PUT", "/api/v1/me/email", map[string]string{"email": "b@example.com", "password": "not my password"})
	for _, bad := range []string{"", "ada", "Ada <b@example.com>"} {
		b.must(400, "PUT", "/api/v1/me/email", map[string]string{"email": bad, "password": "a long password"})
	}
	// Nothing refused changed the sign-in.
	(&browser{t: t, s: s}).must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})

	if me := b.must(200, "PUT", "/api/v1/me/email", map[string]string{"email": " b@example.com ", "password": "a long password"})["me"].(map[string]any); me["email"] != "b@example.com" {
		t.Fatalf("changed %v", me)
	}
	// Whoever is signed in stays so; the new address signs in with the same password, the old one does not.
	elsewhere.must(200, "GET", "/api/v1/sources", nil)
	next := &browser{t: t, s: s}
	next.must(401, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": "a long password"})
	next.must(200, "POST", "/api/v1/signin", map[string]string{"email": "B@example.com", "password": "a long password"})

	// Trying passwords here is as slow as signing in.
	slow := 0
	for range 12 {
		if w, _ := b.call("PUT", "/api/v1/me/email", map[string]string{"email": "c@example.com", "password": "a guess of mine"}); w.Code == 429 {
			slow++
		}
	}
	if slow == 0 {
		t.Error("passwords can be tried without a limit")
	}
}

func TestFace(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "PUT", "/api/v1/me/face", map[string]string{"kind": "sun", "hue": "teal"})
	b.must(401, "PUT", "/api/v1/me/picture", "x")
	b.must(401, "GET", "/api/v1/me/picture", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	face := func() map[string]any {
		t.Helper()
		f, _ := b.must(200, "GET", "/api/v1/status", nil)["me"].(map[string]any)["face"].(map[string]any)
		return f
	}
	if f := face(); f != nil {
		t.Fatalf("a face nobody chose: %v", f)
	}
	b.must(400, "PUT", "/api/v1/me/face", map[string]string{"kind": "photo", "hue": "teal"})
	b.must(400, "PUT", "/api/v1/me/face", map[string]string{"kind": "sun", "hue": "#fff"})
	b.must(200, "PUT", "/api/v1/me/face", map[string]string{"kind": "sun", "hue": "teal"})
	if f := face(); f["kind"] != "sun" || f["hue"] != "teal" {
		t.Fatalf("face %v", f)
	}

	b.must(404, "GET", "/api/v1/me/picture", nil)
	b.must(400, "PUT", "/api/v1/me/picture", "<svg onload=alert(1)>")
	b.must(400, "PUT", "/api/v1/me/picture", string(photo(t, 300)))
	b.must(413, "PUT", "/api/v1/me/picture", string(make([]byte, maxPicture+1)))
	if f := face(); f["kind"] != "sun" {
		t.Fatalf("a refused photo changed the face: %v", f)
	}
	// What the file says beside its pixels, such as where it was taken, is not kept.
	sent := photo(t, pictureSide)
	secret := []byte("taken at home")
	sent = append(append([]byte{0xff, 0xd8, 0xff, 0xfe, 0, byte(len(secret) + 2)}, secret...), sent[2:]...)
	b.must(200, "PUT", "/api/v1/me/picture", string(sent))
	if f := face(); f["kind"] != "photo" || f["version"] == "" {
		t.Fatalf("face %v", f)
	}
	w, _ := b.call("GET", "/api/v1/me/picture", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" || bytes.Contains(w.Body.Bytes(), secret) {
		t.Fatalf("photo: %d %v", w.Code, w.Header())
	}

	// Another face forgets the photo.
	b.must(200, "PUT", "/api/v1/me/face", map[string]string{"kind": "initials", "hue": "blue"})
	b.must(404, "GET", "/api/v1/me/picture", nil)

	// A token changes nothing of the person.
	token := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "cli"})["secret"].(string)
	cli := &browser{t: t, s: s, token: token}
	cli.must(403, "PATCH", "/api/v1/me", map[string]string{"name": "B"})
	cli.must(403, "PUT", "/api/v1/me/email", map[string]string{"email": "b@example.com", "password": "a long password"})
	cli.must(403, "PUT", "/api/v1/me/face", map[string]string{"kind": "sun", "hue": "teal"})
	cli.must(403, "PUT", "/api/v1/me/picture", string(photo(t, pictureSide)))
}

func TestDemoKeepsItsFace(t *testing.T) {
	b := &browser{t: t, s: newServer(t, "http://localhost:8080", true)}
	b.must(200, "POST", "/api/v1/demo", nil)
	b.must(403, "PATCH", "/api/v1/me", map[string]string{"name": "B"})
	b.must(403, "PUT", "/api/v1/me/email", map[string]string{"email": "b@example.com", "password": "x"})
	b.must(403, "PUT", "/api/v1/me/face", map[string]string{"kind": "sun", "hue": "teal"})
	b.must(403, "PUT", "/api/v1/me/picture", "x")
}
