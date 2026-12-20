package outbound

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestPublic(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.1.2.3", "192.168.1.1", "172.16.0.1", "169.254.169.254", "::1", "fd00::1",
		"0.0.0.0", "100.64.0.1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "fe80::1", "224.0.0.1"} {
		if Public(netip.MustParseAddr(s)) {
			t.Errorf("%s is public", s)
		}
	}
	for _, s := range []string{"1.1.1.1", "93.184.216.34", "2606:4700:4700::1111"} {
		if !Public(netip.MustParseAddr(s)) {
			t.Errorf("%s is not public", s)
		}
	}
}

func TestRefusesLocalAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("secret")) }))
	defer srv.Close()
	_, err := New("test", false).Get(t.Context(), Request{URL: srv.URL})
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("got %v", err)
	}
	for _, bad := range []string{"file:///etc/passwd", "ftp://x/y", "http://user:pw@example.com/"} {
		if _, err := New("test", false).Get(t.Context(), Request{URL: bad}); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", bad, err)
		}
	}
}

func TestLimitsAndConditionalRequests(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		if r.URL.Path == "/big" {
			_, _ = w.Write([]byte(strings.Repeat("x", 2000)))
			return
		}
		w.Header().Set("ETag", `"1"`)
		_, _ = w.Write([]byte("hello"))
	}))
	defer srv.Close()
	c := New("test", true)
	a, err := c.Get(t.Context(), Request{URL: srv.URL})
	if err != nil || string(a.Body) != "hello" || a.ETag != `"1"` {
		t.Fatalf("%+v %v", a, err)
	}
	a, err = c.Get(t.Context(), Request{URL: srv.URL, ETag: a.ETag})
	if err != nil || a.Status != 304 || a.Body != nil {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := c.Get(t.Context(), Request{URL: srv.URL + "/big", Limit: 100}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
}
