package outbound

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPublic(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.1.2.3", "192.168.1.1", "172.16.0.1", "169.254.169.254", "::1", "fd00::1",
		"0.0.0.0", "100.64.0.1", "::ffff:127.0.0.1", "64:ff9b::7f00:1", "fe80::1", "224.0.0.1",
		"2001:0:4136:e378:8000:63bf:3fff:fdd2", "::7f00:1"} {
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

// A redirect is checked like the first address: no other scheme (the dialer checks the address it reaches).
func TestRedirectIsChecked(t *testing.T) {
	c := New("test", true)
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "ftp://example.com/x", http.StatusFound)
	}))
	defer first.Close()
	if _, err := c.Get(t.Context(), Request{URL: first.URL}); !errors.Is(err, ErrRefused) {
		t.Fatalf("redirect to ftp: %v", err)
	}
}

func TestMovedAndRetryAfter(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/b", http.StatusPermanentRedirect) })
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/c", http.StatusMovedPermanently) })
	mux.HandleFunc("/t", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/c", http.StatusTemporaryRedirect) })
	mux.HandleFunc("/m", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/t", http.StatusMovedPermanently) })
	mux.HandleFunc("/c", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := New("test", true)
	for path, want := range map[string]bool{"/a": true, "/t": false, "/m": false, "/c": false} {
		a, err := c.Get(t.Context(), Request{URL: srv.URL + path})
		if err != nil || a.Moved != want || a.URL.Path != "/c" {
			t.Errorf("%s: moved %v at %v (%v), want moved %v", path, a.Moved, a.URL, err, want)
		}
		if got := RetryAfter(a.RetryAfter, time.Now()); got != 2*time.Minute {
			t.Errorf("%s: retry after %v", path, got)
		}
	}
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	for h, want := range map[string]time.Duration{"": 0, "x": 0, "-5": 0, "30": 30 * time.Second,
		"Fri, 01 Jan 2027 13:00:00 GMT": time.Hour, "Fri, 01 Jan 2027 11:00:00 GMT": 0} {
		if got := RetryAfter(h, now); got != want {
			t.Errorf("Retry-After %q: %v, want %v", h, got, want)
		}
	}
}

func TestRedirectsEndAndDialIsChecked(t *testing.T) {
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
	}))
	defer loop.Close()
	if _, err := New("test", true).Get(t.Context(), Request{URL: loop.URL + "/"}); err == nil || !strings.Contains(err.Error(), "too many redirects") {
		t.Fatalf("a redirect loop: %v", err)
	}
	// The mail reader's connections follow the same rule as requests.
	host := strings.TrimPrefix(loop.URL, "http://")
	if _, err := New("test", false).Dial(t.Context(), "tcp", host); !errors.Is(err, ErrRefused) {
		t.Fatalf("dial %s: %v", host, err)
	}
	conn, err := New("test", true).Dial(t.Context(), "tcp", host)
	if err != nil {
		t.Fatalf("dial allowed: %v", err)
	}
	_ = conn.Close()
}

// The provider's client secret and codes go where the provider said, never on to where that sends them.
func TestSignInFollowsNoRedirect(t *testing.T) {
	asked := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked++ }))
	defer other.Close()
	srv := httptest.NewServer(http.RedirectHandler(other.URL, http.StatusTemporaryRedirect))
	defer srv.Close()
	r, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, srv.URL, strings.NewReader("client_secret=x"))
	resp, err := ForSignIn("test").Do(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusTemporaryRedirect || asked != 0 {
		t.Fatalf("status %d, asked %d times", resp.StatusCode, asked)
	}
}
