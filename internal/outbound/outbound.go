// Package outbound is the only way OpenTodo Read reaches another server. It refuses private, local and special
// addresses (unless the owner allows the local network), limits time and size, and checks every redirect.
package outbound

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ErrRefused says that the address is one this server may not reach.
var ErrRefused = errors.New("this address is not allowed")

// ErrTooLarge says that the answer is longer than the limit.
var ErrTooLarge = errors.New("the answer is too large")

// Client fetches with the rules above. The zero value is not usable: use New.
type Client struct {
	http *http.Client
	// proxied is http through the owner's proxy (Through); nil without one.
	proxied   *http.Client
	userAgent string
	// Lookup resolves the names asked for through the proxy; nil is the system's resolver.
	Lookup func(ctx context.Context, network, host string) ([]netip.Addr, error)
	// AllowPrivate lets requests reach the local network and this machine, for sources at home.
	allowPrivate bool
}

// New makes a client. userAgent names the app to the servers it asks.
func New(userAgent string, allowPrivate bool) *Client {
	c := &Client{userAgent: userAgent, allowPrivate: allowPrivate}
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: c.control}
	transport := &http.Transport{
		Proxy:                 nil, // never the environment's: a proxy hides the address actually reached (see Through)
		DialContext:           dialer.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          32,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
	}
	c.http = &http.Client{
		Transport:     transport,
		Timeout:       45 * time.Second,
		CheckRedirect: checkRedirect,
	}
	return c
}

func checkRedirect(r *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return errors.New("too many redirects")
	}
	if stay, _ := r.Context().Value(stayKey{}).(bool); stay && !(&Login{Site: SiteOf(via[0].URL)}).For(r.URL) {
		return http.ErrUseLastResponse
	}
	signIn(r)
	return CheckURL(r.URL)
}

// stayKey marks a request that follows a redirect only within the site first asked (Login.For): one that carries a key,
// a token or a text the owner sends to one service never goes on to another. Elsewhere, the redirect itself is the
// answer. Go drops only Authorization, not a header such as x-api-key or the body, and keeps it for subdomains and for http.
type stayKey struct{}

// onItsSite is checkRedirect for a client whose every request stays on its site.
func onItsSite(r *http.Request, via []*http.Request) error {
	return checkRedirect(r.WithContext(context.WithValue(r.Context(), stayKey{}, true)), via)
}

// Dial connects to address (host:port) with the same rules as a request: not to private, local or special
// addresses unless the owner allows the local network. The mail reader uses it for IMAP.
func (c *Client) Dial(ctx context.Context, network, address string) (net.Conn, error) {
	d := net.Dialer{Timeout: 30 * time.Second, Control: c.control}
	return d.DialContext(ctx, network, address)
}

// control runs after the name is resolved, just before connecting: the address checked is the one used.
func (c *Client) control(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return ErrRefused
	}
	if !c.allowPrivate && !Public(ip) {
		return fmt.Errorf("%w: %s", ErrRefused, ip)
	}
	return nil
}

// Public says whether ip is an ordinary address on the internet.
func Public(ip netip.Addr) bool {
	ip = ip.Unmap()
	switch {
	case !ip.IsValid(), ip.IsLoopback(), ip.IsPrivate(), ip.IsLinkLocalUnicast(), ip.IsLinkLocalMulticast(),
		ip.IsInterfaceLocalMulticast(), ip.IsMulticast(), ip.IsUnspecified():
		return false
	}
	for _, p := range special {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

var special = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // shared address space (carrier NAT)
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64 can reach any IPv4 address
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("::/96"),     // IPv4-compatible, deprecated
	netip.MustParsePrefix("2001::/32"), // Teredo embeds an IPv4 address
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), // 6to4 embeds an IPv4 address
	netip.MustParsePrefix("fc00::/7"),
}

// CheckURL refuses what is not http or https, or carries a user name.
func CheckURL(u *url.URL) error {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return fmt.Errorf("%w: only http and https addresses", ErrRefused)
	}
	return nil
}

// Check refuses an address this client could not reach: not http or https, a user name, or (unless the local
// network is allowed) a private or local address written as such. A name is checked again when it is resolved.
func (c *Client) Check(u *url.URL) error {
	if err := CheckURL(u); err != nil {
		return err
	}
	if c.allowPrivate {
		return nil
	}
	host := u.Hostname()
	if ip, err := netip.ParseAddr(host); (err == nil && !Public(ip)) || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("%w: %s", ErrRefused, host)
	}
	return nil
}

// Post sends body to address, with the same rules as Get, and returns the status. The answer is read and dropped.
func (c *Client) Post(ctx context.Context, address, contentType string, body []byte) (int, error) {
	u, err := url.Parse(address)
	if err != nil {
		return 0, fmt.Errorf("not an address: %w", err)
	}
	if err := CheckURL(u); err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	return resp.StatusCode, nil
}

// Send sends a request to address with the same rules as Get: header (such as a bearer token the person gave for
// that address) and body, if any, which a redirect takes nowhere but to the same site. It reads at most limit bytes of
// the answer (0 means 8 MB), whatever the status.
func (c *Client) Send(ctx context.Context, method, address string, header http.Header, body []byte, limit int64) (*Answer, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("not an address: %w", err)
	}
	if err := CheckURL(u); err != nil {
		return nil, err
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.WithValue(ctx, stayKey{}, true), method, u.String(), rd)
	if err != nil {
		return nil, err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if limit <= 0 {
		limit = 8 << 20
	}
	a := &Answer{Status: resp.StatusCode, URL: resp.Request.URL, ContentType: resp.Header.Get("Content-Type"), ETag: resp.Header.Get("ETag")}
	a.Body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(a.Body)) > limit {
		return nil, ErrTooLarge
	}
	return a, nil
}

// Request is what to fetch.
type Request struct {
	URL string
	// ETag and LastModified make the request conditional.
	ETag, LastModified string
	Accept             string
	// Range and IfRange ask for a part of a file (Open only).
	Range, IfRange string
	// Proxy asks through the owner's proxy, when there is one.
	Proxy bool
	// Login is sent to its own site only, also after redirects; nil for none.
	Login *Login
	// Stay follows a redirect only within the site asked: the address is a service of the owner's, and may hold its key.
	Stay bool
	// Limit is the most bytes read; 0 means 8 MB.
	Limit int64
}

// Answer is what came back.
type Answer struct {
	Status int
	URL    *url.URL // after redirects
	// Moved says that the request was redirected and every redirect was permanent (301 or 308): URL is the new
	// address for good.
	Moved              bool
	ContentType        string
	ETag, LastModified string
	// RetryAfter is the Retry-After header as sent: read it with the function of the same name.
	RetryAfter string
	// Challenge says how a site that answered 401 wants to be told who asks (WWW-Authenticate).
	Challenge []string
	// Next is where the next part of a list is, when the site says (Link, rel="next").
	Next string
	Body []byte
}

// WantsLogin says whether the site asks for a name and a password, in the one way Read can give them (Basic).
func (a *Answer) WantsLogin() bool {
	if a.Status != http.StatusUnauthorized {
		return false
	}
	for _, c := range a.Challenge {
		if strings.Contains(strings.ToLower(c), "basic") {
			return true
		}
	}
	return len(a.Challenge) == 0
}

// moved says whether the request that got resp was redirected, permanently at every step.
func moved(resp *http.Response) bool {
	hops := 0
	for r := resp.Request; r != nil && r.Response != nil; r = r.Response.Request {
		if s := r.Response.StatusCode; s != http.StatusMovedPermanently && s != http.StatusPermanentRedirect {
			return false
		}
		hops++
	}
	return hops > 0
}

var nextLink = regexp.MustCompile(`<([^<>]+)>\s*;\s*rel="?next"?`)

func nextOf(resp *http.Response) string {
	for _, l := range resp.Header.Values("Link") {
		if m := nextLink.FindStringSubmatch(l); m != nil {
			if u, err := resp.Request.URL.Parse(m[1]); err == nil {
				return u.String()
			}
		}
	}
	return ""
}

// RetryAfter reads a Retry-After header: seconds, or a date after now. Zero when there is none.
func RetryAfter(h string, now time.Time) time.Duration {
	h = strings.TrimSpace(h)
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil {
		return time.Duration(max(secs, 0)) * time.Second
	}
	if at, err := http.ParseTime(h); err == nil && at.After(now) {
		return at.Sub(now)
	}
	return 0
}

// ask makes the request for r and says which client sends it.
func (c *Client) ask(ctx context.Context, r Request) (*http.Request, *http.Client, error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return nil, nil, fmt.Errorf("not an address: %w", err)
	}
	if err := CheckURL(u); err != nil {
		return nil, nil, err
	}
	if r.Stay {
		ctx = context.WithValue(ctx, stayKey{}, true)
	}
	req, err := http.NewRequestWithContext(withLogin(ctx, r.Login), http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, nil, err
	}
	signIn(req)
	req.Header.Set("User-Agent", c.userAgent)
	if r.Accept != "" {
		req.Header.Set("Accept", r.Accept)
	}
	if r.ETag != "" {
		req.Header.Set("If-None-Match", r.ETag)
	}
	if r.LastModified != "" {
		req.Header.Set("If-Modified-Since", r.LastModified)
	}
	if r.Proxy && c.proxied != nil {
		return req, c.proxied, nil
	}
	return req, c.http, nil
}

// Open starts reading r.URL with the rules of Get, and gives the answer to read as it comes: a podcast's episode,
// listened to for hours, has no limit of size or time but ctx. The caller closes the body.
func (c *Client) Open(ctx context.Context, r Request) (*http.Response, error) {
	req, client, err := c.ask(ctx, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", "identity") // a range is of the file, not of its compression
	if r.Range != "" {
		req.Header.Set("Range", r.Range)
	}
	if r.IfRange != "" {
		req.Header.Set("If-Range", r.IfRange)
	}
	slow := *client
	slow.Timeout = 0
	return slow.Do(req)
}

// Get fetches r.URL. A 304 has no body. An answer whose compression is broken is asked for once more, without any.
func (c *Client) Get(ctx context.Context, r Request) (*Answer, error) {
	a, err := c.get(ctx, r, "gzip")
	if errors.Is(err, ErrCompression) {
		if plain, again := c.get(ctx, r, "identity"); again == nil {
			return plain, nil
		}
	}
	return a, err
}

func (c *Client) get(ctx context.Context, r Request, encoding string) (*Answer, error) {
	req, client, err := c.ask(ctx, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", encoding)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	limit := r.Limit
	if limit <= 0 {
		limit = 8 << 20
	}
	a := &Answer{Status: resp.StatusCode, URL: resp.Request.URL, Moved: moved(resp), ContentType: resp.Header.Get("Content-Type"),
		ETag: resp.Header.Get("ETag"), LastModified: resp.Header.Get("Last-Modified"),
		RetryAfter: resp.Header.Get("Retry-After"), Challenge: resp.Header.Values("WWW-Authenticate"), Next: nextOf(resp)}
	if resp.StatusCode == http.StatusNotModified {
		return a, nil
	}
	if resp.ContentLength > limit {
		return nil, ErrTooLarge
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, ErrTooLarge
	}
	a.Body, err = unzipped(resp, raw, limit)
	if err != nil && resp.StatusCode >= 400 {
		return a, nil // the status says what is wrong
	}
	if err != nil {
		return nil, err
	}
	if int64(len(a.Body)) > limit {
		return nil, ErrTooLarge
	}
	return a, nil
}

// ForModel is the client for the AI provider the owner configured. The owner chose the address, so it may be on
// the local network (Ollama at home); answers can take as long as the person waits (at most an hour: internal/server/aiwait.go), which each request's
// context says; this limit is a last resort. The key and the text stay on that site (onItsSite).
func ForModel(userAgent string) *http.Client { return forModel(userAgent, 65*time.Minute) }

// ForSound is ForModel for the services that listen and speak: on a computer at home they take as long as the sound lasts.
func ForSound(userAgent string) *http.Client { return forModel(userAgent, 30*time.Minute) }

// ForStorage is ForModel for the storage of originals the owner named (OTR_S3_URL): a file of 50 MB over a slow line.
func ForStorage(userAgent string) *http.Client { return forModel(userAgent, 10*time.Minute) }

func forModel(userAgent string, wait time.Duration) *http.Client {
	c := New(userAgent, true)
	h := *c.http
	h.Timeout = wait
	h.CheckRedirect = onItsSite
	t := h.Transport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = wait
	h.Transport = agent{t, userAgent}
	return &h
}

// ForSignIn is the client for the OpenID Connect provider the owner named, which may be on their own network. It follows
// no redirect: a client secret goes where the provider said, or nowhere.
func ForSignIn(userAgent string) *http.Client {
	h := *New(userAgent, true).http
	h.Timeout = 10 * time.Second
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	h.Transport = agent{h.Transport, userAgent}
	return &h
}

// ForCollector is the client for the trace collector the owner named, which is usually on the same machine.
func ForCollector(userAgent string) *http.Client {
	h := *New(userAgent, true).http
	h.CheckRedirect = onItsSite
	h.Transport = agent{h.Transport, userAgent}
	return &h
}

type agent struct {
	next      http.RoundTripper
	userAgent string
}

func (a agent) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("User-Agent", a.userAgent)
	return a.next.RoundTrip(r)
}
