package outbound

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/idna"
)

// ErrProxy says that the owner's proxy does not answer, or refuses this server's name and password.
var ErrProxy = errors.New("the proxy in OTR_PROXY does not answer or refuses this server")

// ParseProxy reads a proxy's address: http, https, socks5 or socks5h, a host, and a name and password if it wants
// them. Its errors never repeat the address, which may hold a password.
func ParseProxy(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("must be the address of a proxy, such as http://proxy:3128 or socks5://name:password@proxy:1080")
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
		return u, nil
	}
	return nil, errors.New("must start with http://, https://, socks5:// or socks5h://")
}

// Through names the proxy of the requests that ask for it (Request.Proxy). Only Get can, which reads what sources
// publish (feeds, pages, images); Post, Send and Dial reach what the owner connected (OpenTodo, hooks, the mailbox).
func (c *Client) Through(proxy *url.URL) {
	direct := c.http.Transport.(*http.Transport)
	t := direct.Clone()
	t.Proxy = http.ProxyURL(proxy)
	// It only ever dials the proxy, which the owner chose and which is usually on the local network.
	t.DialContext = (&net.Dialer{Timeout: 10 * time.Second}).DialContext
	t.OnProxyConnectResponse = func(_ context.Context, _ *url.URL, _ *http.Request, resp *http.Response) error {
		switch resp.StatusCode {
		case http.StatusOK:
			return nil
		case http.StatusProxyAuthRequired:
			return ErrProxy
		}
		return fmt.Errorf("the proxy answered %d", resp.StatusCode)
	}
	h := *c.http
	h.Transport = &proxied{c: c, proxy: t, direct: direct}
	c.proxied = &h
}

// HasProxy says whether there is a proxy to ask through.
func (c *Client) HasProxy() bool { return c.proxied != nil }

// proxied sends each request, and each redirect, through the proxy. The dialer cannot check the address that a proxy
// reaches, so the name is resolved here first: one with a private address never gets to the proxy.
type proxied struct {
	c             *Client
	proxy, direct http.RoundTripper
}

func (p *proxied) RoundTrip(r *http.Request) (*http.Response, error) {
	public, err := p.public(r.Context(), r.URL.Hostname())
	switch {
	case err != nil:
		return nil, err
	case !public && p.c.allowPrivate: // the owner's own network, which a proxy elsewhere does not see
		return p.direct.RoundTrip(r)
	case !public:
		return nil, fmt.Errorf("%w: %s", ErrRefused, r.URL.Hostname())
	}
	resp, err := p.proxy.RoundTrip(r)
	if op := (*net.OpError)(nil); errors.As(err, &op) && op.Op == "proxyconnect" {
		return nil, fmt.Errorf("%w: %w", ErrProxy, err)
	}
	if err == nil && resp.StatusCode == http.StatusProxyAuthRequired {
		_ = resp.Body.Close()
		return nil, ErrProxy
	}
	return resp, err
}

// public says whether every address of host is an ordinary one on the internet.
func (p *proxied) public(ctx context.Context, host string) (bool, error) {
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		host = ascii
	}
	lookup := p.c.Lookup
	if lookup == nil {
		lookup = net.DefaultResolver.LookupNetIP
	}
	ips, err := lookup(ctx, "ip", host)
	if err != nil {
		return false, err
	}
	for _, ip := range ips {
		if !Public(ip) {
			return false, nil
		}
	}
	return len(ips) > 0, nil
}
