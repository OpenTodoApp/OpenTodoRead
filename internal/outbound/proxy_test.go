package outbound

import (
	"context"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// names answers for the resolver: example.com is public, home.test is on the local network, mixed.test is both.
func names(_ context.Context, _, host string) ([]netip.Addr, error) {
	switch host {
	case "example.com", "xn--caff-8oa.example":
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	case "home.test":
		return []netip.Addr{netip.MustParseAddr("192.168.1.9")}, nil
	case "mixed.test":
		return []netip.Addr{netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("127.0.0.1")}, nil
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{ip}, nil
	}
	return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
}

func through(t *testing.T, proxy string, allowPrivate bool) *Client {
	t.Helper()
	u, err := ParseProxy(proxy)
	if err != nil {
		t.Fatal(err)
	}
	c := New("test", allowPrivate)
	c.Through(u)
	c.Lookup = names
	return c
}

// asked is what a test proxy was asked to reach.
type asked struct {
	mu    sync.Mutex
	hosts []string
}

func (a *asked) add(host string) { a.mu.Lock(); a.hosts = append(a.hosts, host); a.mu.Unlock() }
func (a *asked) list() string    { a.mu.Lock(); defer a.mu.Unlock(); return strings.Join(a.hosts, " ") }

// join passes bytes both ways between a and b until one ends.
func join(a, b net.Conn) {
	go func() { _, _ = io.Copy(a, b); _ = a.Close() }()
	_, _ = io.Copy(b, a)
	_ = b.Close()
}

// httpProxy is an HTTP proxy that wants me:pw and answers every address with site.
func httpProxy(t *testing.T, site string) (string, *asked) {
	t.Helper()
	seen := &asked{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Proxy-Authorization") != "Basic bWU6cHc=" {
			w.WriteHeader(http.StatusProxyAuthRequired)
			return
		}
		seen.add(r.Host)
		if r.Method != http.MethodConnect {
			if r.URL.Path == "/home" {
				http.Redirect(w, r, "http://home.test/", http.StatusFound)
				return
			}
			_, _ = w.Write([]byte("by proxy " + r.URL.String()))
			return
		}
		if site == "" {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		to, err := net.Dial("tcp", site)
		if err != nil {
			t.Error(err)
			return
		}
		w.WriteHeader(http.StatusOK)
		conn, early, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		// What the client said right after the 200 may already be read.
		_, _ = io.CopyN(to, early, int64(early.Reader.Buffered()))
		join(conn, to)
	}))
	t.Cleanup(srv.Close)
	return strings.TrimPrefix(srv.URL, "http://"), seen
}

// socksProxy is a SOCKS5 proxy without a password that answers every name with site.
func socksProxy(t *testing.T, site string) (string, *asked) {
	t.Helper()
	seen := &asked{}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	serve := func(conn net.Conn) {
		head := make([]byte, 2)
		_, _ = io.ReadFull(conn, head)
		_, _ = io.ReadFull(conn, make([]byte, head[1])) // the ways to sign in
		_, _ = conn.Write([]byte{5, 0})
		ask := make([]byte, 5) // version, connect, 0, a name, its length
		_, _ = io.ReadFull(conn, ask)
		if ask[3] != 3 {
			t.Errorf("address type %d, want a name", ask[3])
			_ = conn.Close()
			return
		}
		name := make([]byte, int(ask[4])+2)
		_, _ = io.ReadFull(conn, name)
		seen.add(string(name[:ask[4]]))
		if port := binary.BigEndian.Uint16(name[ask[4]:]); port != 443 {
			t.Errorf("port %d", port)
		}
		to, err := net.Dial("tcp", site)
		if err != nil {
			t.Error(err)
			_ = conn.Close()
			return
		}
		_, _ = conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
		join(conn, to)
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()
	return l.Addr().String(), seen
}

// site is an https server whose certificate is for example.com, and what trusts it.
func site(t *testing.T) (string, *x509.CertPool) {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("a feed")) }))
	t.Cleanup(srv.Close)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	return srv.Listener.Addr().String(), roots
}

func trust(c *Client, roots *x509.CertPool) {
	t := c.proxied.Transport.(*proxied).proxy.(*http.Transport)
	t.TLSClientConfig.RootCAs = roots
}

func TestSourcesGoThroughTheProxy(t *testing.T) {
	addr, roots := site(t)
	proxy, seen := httpProxy(t, addr)
	socks, socksSeen := socksProxy(t, addr)

	c := through(t, "http://me:pw@"+proxy, false)
	trust(c, roots)
	for address, want := range map[string]string{"https://example.com/feed": "a feed", "http://example.com/feed": "by proxy http://example.com/feed"} {
		if a, err := c.Get(t.Context(), Request{URL: address, Proxy: true}); err != nil || string(a.Body) != want {
			t.Errorf("%s: %+v %v", address, a, err)
		}
	}
	if a, err := c.Get(t.Context(), Request{URL: "http://caffè.example/", Proxy: true}); err != nil || a.Status != http.StatusOK {
		t.Errorf("a name with an accent: %v", err)
	}
	if n := len(strings.Fields(seen.list())); n != 3 {
		t.Errorf("the proxy saw %q", seen.list())
	}
	for _, scheme := range []string{"socks5", "socks5h"} {
		c := through(t, scheme+"://"+socks, false)
		trust(c, roots)
		if a, err := c.Get(t.Context(), Request{URL: "https://example.com/feed", Proxy: true}); err != nil || string(a.Body) != "a feed" {
			t.Errorf("%s: %+v %v", scheme, a, err)
		}
	}
	if socksSeen.list() != "example.com example.com" {
		t.Errorf("the SOCKS proxy saw %q", socksSeen.list())
	}
}

func TestTheProxyIsNeverAskedForAPrivateAddress(t *testing.T) {
	proxy, seen := httpProxy(t, "")
	c := through(t, "http://me:pw@"+proxy, false)
	for _, address := range []string{"http://home.test/", "https://home.test/", "http://mixed.test/", "http://127.0.0.1/", "http://169.254.169.254/", "http://[::1]/"} {
		if _, err := c.Get(t.Context(), Request{URL: address, Proxy: true}); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", address, err)
		}
	}
	// A name this server cannot resolve may be one inside the proxy's network.
	if _, err := c.Get(t.Context(), Request{URL: "http://redis/", Proxy: true}); err == nil {
		t.Error("an unknown name was asked for")
	}
	if seen.list() != "" {
		t.Fatalf("the proxy was asked for %q", seen.list())
	}
	if _, err := c.Get(t.Context(), Request{URL: "http://example.com/home", Proxy: true}); !errors.Is(err, ErrRefused) || seen.list() != "example.com" {
		t.Errorf("a redirect home: %v, the proxy saw %q", err, seen.list())
	}
}

func TestTheOwnersNetworkAndConnectionsDoNotUseTheProxy(t *testing.T) {
	home := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("home")) }))
	defer home.Close()
	proxy, seen := httpProxy(t, "")
	c := through(t, "http://me:pw@"+proxy, true)
	if a, err := c.Get(t.Context(), Request{URL: home.URL, Proxy: true}); err != nil || string(a.Body) != "home" {
		t.Errorf("a feed at home: %v", err)
	}
	if a, err := c.Send(t.Context(), http.MethodPost, home.URL, nil, nil, 0); err != nil || string(a.Body) != "home" {
		t.Errorf("send: %v", err)
	}
	if c.http.Transport.(*http.Transport).Proxy != nil {
		t.Error("the owner's connections use the proxy")
	}
	// Without a proxy named, a request that asks for one goes directly; with one, only those that ask for it use it.
	if a, err := New("test", true).Get(t.Context(), Request{URL: home.URL, Proxy: true}); err != nil || string(a.Body) != "home" {
		t.Errorf("no proxy: %v", err)
	}
	if _, err := through(t, "http://me:pw@"+proxy, false).Get(t.Context(), Request{URL: home.URL}); !errors.Is(err, ErrRefused) {
		t.Errorf("a direct request: %v", err)
	}
	if seen.list() != "" {
		t.Errorf("the proxy saw %q", seen.list())
	}
}

func TestAProxyThatDoesNotWorkIsNamed(t *testing.T) {
	proxy, _ := httpProxy(t, "")
	gone := httptest.NewServer(nil)
	gone.Close()
	for _, address := range []string{"http://me:s3cret@" + proxy, gone.URL, "socks5://" + strings.TrimPrefix(gone.URL, "http://")} {
		for _, feed := range []string{"http://example.com/", "https://example.com/"} {
			_, err := through(t, address, false).Get(t.Context(), Request{URL: feed, Proxy: true})
			if !errors.Is(err, ErrProxy) || strings.Contains(err.Error(), "s3cret") {
				t.Errorf("%s through %s: %v", feed, address, err)
			}
		}
	}
	// The proxy works and the site does not: the site's fault.
	_, err := through(t, "http://me:pw@"+proxy, false).Get(t.Context(), Request{URL: "https://example.com/", Proxy: true})
	if err == nil || errors.Is(err, ErrProxy) || !strings.Contains(err.Error(), "502") {
		t.Errorf("a site the proxy cannot reach: %v", err)
	}
}

func TestParseProxyKeepsThePasswordToItself(t *testing.T) {
	for _, bad := range []string{"", "proxy:3128", "ftp://me:s3cret@proxy", "http://me:s3cret@proxy/x", "http://me:s3cret@pro xy", "http://me:s3cret@"} {
		if u, err := ParseProxy(bad); err == nil || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("%q: %v %v", bad, u, err)
		}
	}
	want := &url.URL{Scheme: "socks5", User: url.UserPassword("me", "pw"), Host: "proxy:1080"}
	if u, err := ParseProxy("socks5://me:pw@proxy:1080"); err != nil || u.String() != want.String() {
		t.Errorf("%v %v", u, err)
	}
}
