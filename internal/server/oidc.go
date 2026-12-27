package server

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Signing in with a provider of the owner's (OpenSpec: accounts, "Signing in with a provider"). The server has one
// person, so nobody becomes them by signing in first or by having their email address: the owner, signed in and with
// their password, connects the one identity that may come in.

const oidcCallback = "/api/v1/oidc/callback"

func (s *Server) oidcRoutes() {
	s.handle("GET /api/v1/oidc/start", public("signing in with the owner's provider starts before anyone is signed in").demoDenied(), s.oidcStart)
	s.handle("GET "+oidcCallback, public("the provider sends the browser back here").demoDenied(), s.oidcBack)
	s.handle("POST /api/v1/oidc/connect", signedIn.demoDenied().humansOnly(), s.oidcConnect)
	s.handle("POST /api/v1/oidc/disconnect", signedIn.demoDenied().humansOnly(), s.oidcDisconnect)
	s.oidcAppRoutes()
}

// Why a sign-in with the provider did not end well: the app has the words (web/src/i18n/words.ts, signInProblem).
const (
	ssoFailed       = "sso_failed"        // the provider did not answer, refused, or answered something that cannot be trusted
	ssoStale        = "sso_stale"         // it was started elsewhere, or too long ago
	ssoStranger     = "sso_stranger"      // it is somebody else's identity
	ssoNotConnected = "sso_not_connected" // the owner connected none
)

var (
	errSSOOnly   = &failure{http.StatusForbidden, "sso_only", "This server is signed in to with its provider, not with a password."}
	errSSOTaken  = &failure{http.StatusConflict, "sso_connected", "An identity is connected already. Disconnect it first."}
	errSSOStale  = &failure{http.StatusBadRequest, ssoStale, "The sign-in was not started here, or is over."}
	errSSOFailed = &failure{http.StatusBadGateway, ssoFailed, "The provider does not answer as it should. The server's log says why."}
)

// sso is the provider as the app shows it.
type sso struct {
	Name string `json:"name"`
	Only bool   `json:"only"`
	// Connected says that the owner can sign in with it, and As with which identity, when it has a name.
	Connected bool   `json:"connected"`
	As        string `json:"as,omitempty"`
}

// identity is the one that signs the owner in with the provider of now; nil when none is connected, or it was another
// provider's.
func (s *Server) identity(ctx context.Context) (*store.Identity, error) {
	if s.SSO == nil {
		return nil, nil
	}
	id, err := s.Store.Identity(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil || !oidc.SameIssuer(id.Issuer, s.SSO.Issuer) {
		return nil, err
	}
	return id, nil
}

// ssoOf is what there is to show of the provider; nil without one.
func (s *Server) ssoOf(ctx context.Context) (*sso, error) {
	if s.SSO == nil {
		return nil, nil
	}
	id, err := s.identity(ctx)
	if err != nil {
		return nil, err
	}
	o := &sso{Name: s.SSO.Name, Only: s.SSO.Only}
	if id != nil {
		o.Connected, o.As = true, id.Label
	}
	return o, nil
}

// passwordRefused says whether only the provider signs in: never before the owner connected it, so that asking for it
// cannot lock them out.
func (s *Server) passwordRefused(ctx context.Context) (bool, error) {
	if s.SSO == nil || !s.SSO.Only {
		return false, nil
	}
	id, err := s.identity(ctx)
	return id != nil, err
}

func (s *Server) oidcRedirect() string { return origin(s.PublicURL) + oidcCallback }

func (s *Server) setFlowCookie(w http.ResponseWriter, r *http.Request, value string, lasts time.Duration) {
	// #nosec G124 -- Secure whenever the app is reached over https; a browser would drop such a cookie over http
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(r) + "-sso", Value: value, Path: "/", MaxAge: int(lasts / time.Second),
		HttpOnly: true, Secure: s.secure(r), SameSite: http.SameSiteLaxMode})
}

// goTo sends the browser to a page of the app that says what happened: signing in, or the account's settings for whoever
// is in already.
func goTo(w http.ResponseWriter, r *http.Request, v *visitor, what string) error {
	page := "/"
	if v != nil {
		page = "/settings/account"
	}
	http.Redirect(w, r, page+"?"+url.Values{"signin": {what}}.Encode(), http.StatusSeeOther)
	return nil
}

// aPage refuses what a browser says is not a page being opened: another site could use up the owner's attempts by naming
// these addresses as pictures.
func aPage(r *http.Request) error {
	if d := r.Header.Get("Sec-Fetch-Dest"); d != "" && d != "document" {
		return errOrigin
	}
	return nil
}

func (s *Server) oidcStart(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := aPage(r); err != nil {
		return err
	}
	app, err := appOf(r.URL.Query())
	if err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return ends(w, r, v, app, errSlowDown.Code)
	}
	if id, err := s.identity(r.Context()); err != nil {
		return err
	} else if id == nil {
		return ends(w, r, v, app, ssoNotConnected)
	}
	address, cookie, err := s.SSO.Begin(r.Context(), s.oidcRedirect(), oidc.Flow{App: app})
	if err != nil {
		s.Log.Warn("signing in with the provider", "error", err)
		return ends(w, r, v, app, ssoFailed)
	}
	s.setFlowCookie(w, r, cookie, oidc.FlowLasts)
	http.Redirect(w, r, address, http.StatusSeeOther)
	return nil
}

// ownPassword checks the password of whoever changes how the server is signed in to: a browser left open is not enough.
func (s *Server) ownPassword(r *http.Request) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Password string `json:"password"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ok, err := s.Store.PasswordIs(r.Context(), in.Password)
	if err == nil && !ok {
		return errOwnPass
	}
	return err
}

// oidcConnect starts a sign-in that connects the identity it ends with, in the same session, to the owner.
func (s *Server) oidcConnect(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := s.ownPassword(r); err != nil {
		return err
	}
	// One takes the place of another only in the open: disconnecting signs the other devices out.
	if id, err := s.identity(r.Context()); err != nil {
		return err
	} else if id != nil {
		return errSSOTaken
	}
	address, cookie, err := s.SSO.Begin(r.Context(), s.oidcRedirect(), oidc.Flow{Connect: v.session})
	if err != nil {
		s.Log.Warn("connecting the provider", "error", err)
		return errSSOFailed
	}
	s.setFlowCookie(w, r, cookie, oidc.FlowLasts)
	s.answer(w, http.StatusOK, map[string]string{"url": address})
	return nil
}

// oidcDisconnect forgets the identity and signs every other device out, as a new password does. The password just given
// signs in again.
func (s *Server) oidcDisconnect(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := s.ownPassword(r); err != nil {
		return err
	}
	if err := s.Store.ForgetIdentity(r.Context(), v.session); err != nil {
		return err
	}
	return s.answerMe(w, r)
}

// oidcBack is where the provider sends the browser: it signs the owner in, asks them about a phone app (confirm),
// or connects their identity.
func (s *Server) oidcBack(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := aPage(r); err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return goTo(w, r, v, errSlowDown.Code)
	}
	q := r.URL.Query()
	cookie := ""
	if c, err := r.Cookie(s.cookieName(r) + "-sso"); err == nil {
		cookie = c.Value
	}
	s.setFlowCookie(w, r, "", -time.Second)
	attempt, err := s.SSO.Check(cookie, q.Get("state"))
	if err != nil {
		return goTo(w, r, v, ssoStale)
	}
	connects := len(attempt.Connect) > 0
	if connects && (v == nil || !bytes.Equal(v.session, attempt.Connect)) {
		return ends(w, r, v, attempt.App, ssoStale) // whoever comes back must be the one who gave the password, still signed in
	}
	if q.Get("code") == "" {
		s.Log.Warn("the provider refused to sign in", "error", clip(q.Get("error"), 100))
		return ends(w, r, v, attempt.App, ssoFailed)
	}
	claims, err := s.SSO.Finish(r.Context(), s.oidcRedirect(), attempt, q.Get("code"))
	if err != nil {
		s.Log.Warn("signing in with the provider", "error", err)
		return ends(w, r, v, attempt.App, ssoFailed)
	}
	if connects {
		if err := s.Store.SetIdentity(r.Context(), store.Identity{Issuer: claims.Issuer, Subject: claims.Subject, Label: claims.Label()}, attempt.Connect); errors.Is(err, store.ErrNotFound) {
			return ends(w, r, v, attempt.App, ssoStale)
		} else if err != nil {
			return err
		}
		s.Log.Info("the owner connected their provider", "issuer", claims.Issuer)
		http.Redirect(w, r, "/settings/account", http.StatusSeeOther)
		return nil
	}
	id, err := s.identity(r.Context())
	if err != nil {
		return err
	}
	if id == nil {
		return ends(w, r, v, attempt.App, ssoNotConnected)
	}
	if id.Subject != claims.Subject {
		s.Log.Warn("somebody else signed in with the provider", "subject", clip(claims.Subject, 100))
		return ends(w, r, v, attempt.App, ssoStranger)
	}
	if attempt.App != (oidc.App{}) {
		return s.confirm(w, r, id, attempt.App)
	}
	if err := s.startSession(w, r, store.SessionLasts); err != nil {
		return err
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
