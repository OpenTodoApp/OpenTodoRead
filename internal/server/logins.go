package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Sources that want a name and a password (OpenSpec: sources, "Sources that want a name and a password"). They are kept
// with the other secrets, sent to the source's own site only, and never answered again: a source says only whether it
// has them, wants them, or has some that the site refuses.

func (s *Server) loginRoutes() {
	s.handle("PUT /api/v1/sources/{id}/login", signedIn.demoDenied(), s.setLogin)
	s.handle("DELETE /api/v1/sources/{id}/login", signedIn.demoDenied(), s.forgetLogin)
}

// login is a name and a password as a person gives them.
type login struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

var errLogin = &failure{http.StatusBadRequest, "login", "Give a name, a password or both: at most 500 characters each, on one line, and no colon in the name."}

// at is the login for the site of address, once checked.
func (l *login) at(address *url.URL) (*outbound.Login, error) {
	odd := func(v string) bool { return len(v) > 500 || strings.ContainsFunc(v, unicode.IsControl) }
	if l.Name == "" && l.Password == "" || odd(l.Name) || odd(l.Password) || strings.Contains(l.Name, ":") {
		return nil, errLogin
	}
	return &outbound.Login{Site: outbound.SiteOf(address), Name: l.Name, Password: l.Password}, nil
}

// loginFor is the login to look at address with: the one given, or written in the address (https://name:password@…), or
// the one kept for the source followed there. It answers with the address without them. An address that cannot be read is
// left for the fetcher to refuse.
func (s *Server) loginFor(ctx context.Context, address string, given *login) (string, *outbound.Login, error) {
	address = feed.InHand(address)
	if page, _ := feed.Account(address); page != "" {
		return address, nil, nil // @name@server: what is before the server is not a name to sign in with
	}
	full := address
	if !strings.Contains(full, "://") {
		full = "https://" + full
	}
	u, err := url.Parse(full)
	if err != nil || u.Host == "" {
		return address, nil, nil //nolint:nilerr // see above
	}
	if u.User != nil {
		if given == nil {
			password, _ := u.User.Password()
			given = &login{Name: u.User.Username(), Password: password}
		}
		u.User = nil
		address = u.String()
	}
	if given != nil {
		if s.Demo {
			return "", nil, errDemo
		}
		l, err := given.at(u)
		return address, l, err
	}
	known, err := s.Store.SourceByURL(ctx, address)
	if errors.Is(err, store.ErrNotFound) {
		return address, nil, nil
	} else if err != nil {
		return "", nil, err
	}
	l, err := s.Store.SourceLogin(known.ID)
	return address, l, err
}

// withoutLogin is an address as it may be given back: without the name and password written in it.
func withoutLogin(address string) string {
	before, rest, ok := strings.Cut(address, "://")
	if !ok {
		before, rest = "", address
	} else {
		before += "://"
	}
	host, path := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		host, path = rest[:i], rest[i:]
	}
	return before + host[strings.LastIndex(host, "@")+1:] + path
}

// loginFailure tells which address asks for a name and a password: after a redirect it may not be the one written, and
// they would go to another site.
func loginFailure(e *fetch.LoginError) error {
	if e.Refused {
		return &failureAt{&failure{http.StatusUnprocessableEntity, "login_refused", "The site does not accept this name and password."}, e.URL, ""}
	}
	return &failureAt{&failure{http.StatusUnprocessableEntity, "login_wanted", e.URL + " asks for a name and a password. Give them with that address."}, e.URL, ""}
}

// loginState is what a source's view says of its name and password.
func loginState(sub store.Subscription) string {
	switch {
	case sub.Failures > 0 && sub.LastError == fetch.LoginWanted:
		return "wanted"
	case sub.Failures > 0 && sub.LastError == fetch.LoginRefused:
		return "refused"
	case sub.Login:
		return "kept"
	}
	return ""
}

func (s *Server) setLogin(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in login
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	if err := s.changeLogin(r.Context(), r.PathValue("id"), &in); err != nil {
		return err
	}
	return s.sources(w, r, v)
}

func (s *Server) forgetLogin(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.changeLogin(r.Context(), r.PathValue("id"), nil); err != nil {
		return err
	}
	return s.sources(w, r, v)
}

// changeLogin gives a source its name and password, after trying them, or forgets them when in is nil.
func (s *Server) changeLogin(ctx context.Context, id string, in *login) error {
	if s.Demo {
		return errDemo
	}
	src, err := s.Store.Source(ctx, id)
	if errors.Is(err, store.ErrNotFound) || err == nil && !strings.HasPrefix(src.URL, "http") {
		return errNotFound
	} else if err != nil {
		return err
	}
	var l *outbound.Login
	if in != nil {
		u, err := url.Parse(src.URL)
		if err != nil {
			return err
		}
		if l, err = in.at(u); err != nil {
			return err
		}
		if err := s.Fetcher.Try(ctx, *src, l); err != nil {
			return findError(err)
		}
	}
	if err := s.Store.SetSourceLogin(ctx, id, l, s.Now()); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	if l == nil {
		s.Fetcher.Wake()
		return nil
	}
	if src, err = s.Store.Source(ctx, id); err != nil {
		return err
	}
	// They work: what goes wrong from here on is the source's, which says so itself.
	if err := s.Fetcher.One(ctx, *src); err != nil {
		s.Log.Info("fetch failed", "source", src.URL, "error", err)
	}
	return nil
}
