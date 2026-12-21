package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// anywhere is a server with no public address set, as a home server runs it.
func anywhere(t *testing.T) *Server {
	s := newServer(t, "http://localhost:8080", false)
	s.PublicURL = nil
	return s
}

func post(s *Server, host, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://"+host+path, strings.NewReader(body))
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	if from := headers["From-Address"]; from != "" {
		r.RemoteAddr = from
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestWithoutAPublicAddressTheOneInUseCounts(t *testing.T) {
	s := anywhere(t)
	for _, c := range []struct {
		host, origin string
		want         int
	}{
		{"192.168.1.5:8080", "http://192.168.1.5:8080", http.StatusUnauthorized},
		{"read.example.com", "https://read.example.com", http.StatusUnauthorized},
		{"192.168.1.5:8080", "https://evil.example", http.StatusForbidden},
		{"192.168.1.5:8080", "http://192.168.1.5:9090", http.StatusForbidden},
		{"192.168.1.5:8080", "null", http.StatusForbidden},
		{"192.168.1.5:8080", "", http.StatusForbidden},
	} {
		if w := post(s, c.host, "/api/v1/sources", "{}", map[string]string{"Origin": c.origin}); w.Code != c.want {
			t.Errorf("%s from %q: %d, want %d", c.host, c.origin, w.Code, c.want)
		}
	}
}

func TestWithoutAPublicAddressSigningIn(t *testing.T) {
	const setup = `{"code":"ABCD-EFGH-JKMN","email":"ada@example.com","name":"Ada","password":"correct horse"}`
	for _, c := range []struct {
		name, host, origin, from, cookie string
	}{
		{"at home", "192.168.1.5:8080", "http://192.168.1.5:8080", "192.168.1.9:4000", "read"},
		{"behind a proxy with https", "read.example.com", "https://read.example.com", "172.18.0.2:4000", "__Host-read"},
		{"https claimed from the internet", "read.example.com", "https://read.example.com", "8.8.8.8:4000", "read"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := anywhere(t)
			h := map[string]string{"Origin": c.origin, "From-Address": c.from}
			if strings.HasPrefix(c.origin, "https") {
				h["X-Forwarded-Proto"] = "https"
			}
			w := post(s, c.host, "/api/v1/setup", setup, h)
			if w.Code != http.StatusOK {
				t.Fatalf("setup: %d %s", w.Code, w.Body)
			}
			cookies := w.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Name != c.cookie || cookies[0].Secure != (c.cookie != "read") {
				t.Fatalf("cookie: %+v", cookies)
			}
			// Links from OpenTodo come back to where the owner opens Read.
			link := s.otdLinkOf(t.Context(), otdChoices{Link: "reader"}, store.OTDArticle{ItemID: 7})
			if link != c.origin+"/?item=7" {
				t.Errorf("link: %s", link)
			}
		})
	}
}
