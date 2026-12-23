package outbound

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

// Login is the name and password a person gave for one site (HTTP basic authentication). It goes to that site only,
// whatever address a request starts from or is redirected to. It never prints its name or password.
type Login struct {
	// Site is where it may be sent: a scheme and a host, as SiteOf gives it.
	Site           string
	Name, Password string
}

// SiteOf is the site of an address, as Login.Site holds it.
func SiteOf(u *url.URL) string { return u.Scheme + "://" + strings.ToLower(u.Host) }

// For says whether the login may be sent to u: the same host and port, and never over http when its site is https. A site
// that moved from http to https on its usual ports is the same one.
func (l *Login) For(u *url.URL) bool {
	if l == nil || u == nil {
		return false
	}
	site, err := url.Parse(l.Site)
	if err != nil || site.Hostname() == "" || !strings.EqualFold(site.Hostname(), u.Hostname()) {
		return false
	}
	if site.Scheme == u.Scheme {
		return portOf(site) == portOf(u)
	}
	return site.Scheme == "http" && u.Scheme == "https" && portOf(site) == "80" && portOf(u) == "443"
}

func portOf(u *url.URL) string {
	switch {
	case u.Port() != "":
		return u.Port()
	case u.Scheme == "https":
		return "443"
	}
	return "80"
}

// String names the site alone.
func (l Login) String() string { return "login(" + l.Site + ")" }

// GoString keeps %#v redacted too.
func (l Login) GoString() string { return l.String() }

// LogValue keeps it out of structured logs.
func (l Login) LogValue() slog.Value { return slog.StringValue(l.String()) }

// MarshalJSON keeps it out of answers.
func (l Login) MarshalJSON() ([]byte, error) { return []byte(`"redacted"`), nil }

type loginKey struct{}

func withLogin(ctx context.Context, l *Login) context.Context {
	if l == nil {
		return ctx
	}
	return context.WithValue(ctx, loginKey{}, l)
}

// signIn puts on r the login of its request, or takes it off when r is not for the login's site. It runs for the first
// request and for each redirect: Go's own rule would also send it to a site's subdomains, and from https to http.
func signIn(r *http.Request) {
	l, _ := r.Context().Value(loginKey{}).(*Login)
	if l == nil {
		return // a header the caller set (Send) stays on its site by onItsSite
	}
	r.Header.Del("Authorization")
	if l.For(r.URL) {
		r.SetBasicAuth(l.Name, l.Password)
	}
}
