package server

import (
	"compress/gzip"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestOpenAPIServed(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	s.Version = "9.8.7"
	b := &browser{t: t, s: s}

	// Anyone may read it, from any site; the version is the API's until someone signs in.
	doc := b.must(200, "GET", "/api/v1/openapi.json", nil)
	if doc["openapi"] != "3.1.0" || doc["info"].(map[string]any)["version"] != "1" || len(doc["paths"].(map[string]any)) < 50 {
		t.Fatalf("description %v", doc["info"])
	}
	r := httptest.NewRequest("GET", "/api/v1/openapi.json", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("headers %v", w.Header())
	}
	zr, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewDecoder(zr).Decode(&map[string]any{}); err != nil {
		t.Fatal(err)
	}
	r = httptest.NewRequest("GET", "/api/v1/openapi.json", nil)
	r.Header.Set("If-None-Match", w.Header().Get("ETag"))
	w = httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 304 {
		t.Fatalf("etag: %d", w.Code)
	}

	// Signed in, it says the server's version.
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	if v := b.must(200, "GET", "/api/v1/openapi.json", nil)["info"].(map[string]any)["version"]; v != "9.8.7" {
		t.Fatalf("version %v", v)
	}
}
