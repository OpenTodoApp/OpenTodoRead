package server

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc/oidctest"
)

const appVerifier, ofTheApp = "a-verifier-that-only-the-app-has-0123456789", "a-state-of-the-app"

func appStart() string {
	sum := sha256.Sum256([]byte(appVerifier))
	return "/api/v1/oidc/start?" + url.Values{"app_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "app_state": {ofTheApp}}.Encode()
}

var ticketIn = regexp.MustCompile(`name="ticket" value="([^"]+)"`)

// ask goes through the provider in the phone's browser, and gives the ticket of the page that asks.
func (b *browser) ask(p *oidctest.Provider) string {
	b.t.Helper()
	w, _ := b.call("GET", atProvider(b.t, p, b.follow(appStart())), nil)
	m := ticketIn.FindStringSubmatch(w.Body.String())
	if w.Code != 200 || m == nil {
		b.t.Fatalf("no question: %d %s", w.Code, w.Body)
	}
	if h := w.Header(); !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") || h.Get("Referrer-Policy") != "same-origin" || h.Get("Cache-Control") != "no-store" {
		b.t.Fatalf("headers %v", h)
	}
	return m[1]
}

func (b *browser) answer(ticket, answer string) *url.URL {
	b.t.Helper()
	b.kind = "application/x-www-form-urlencoded"
	defer func() { b.kind = "" }()
	w, _ := b.call("POST", "/api/v1/oidc/confirm", url.Values{"ticket": {ticket}, "answer": {answer}}.Encode())
	to, err := w.Result().Location()
	if err != nil || w.Code != http.StatusSeeOther {
		b.t.Fatalf("answered %d %s", w.Code, w.Body)
	}
	return to
}

// code signs in at the provider, confirms, and gives what the app is sent.
func (b *browser) code(p *oidctest.Provider) string {
	b.t.Helper()
	to := b.answer(b.ask(p), "yes")
	if to.Scheme+"://"+to.Host != "opentodoread://sso" || to.Query().Get("state") != ofTheApp || to.Query().Get("code") == "" {
		b.t.Fatalf("the app is sent %v", to)
	}
	return to.Query().Get("code")
}

func TestAPhoneAppSignsIn(t *testing.T) {
	s, p, b := withProvider(t, true)
	p.SetUser(oidctest.User{Subject: "ada", Email: "ada@sso.example"})
	b.connect(p)
	outside, app := &browser{t: t, s: s}, &browser{t: t, s: s}

	code := outside.code(p)
	if outside.in() {
		t.Fatal("the phone's browser is signed in")
	}
	app.must(204, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": appVerifier})
	if !app.in() {
		t.Fatal("the app is not signed in")
	}
	// Once only, and a code tried with another verifier is spent.
	other := &browser{t: t, s: s}
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": appVerifier})
	code = outside.code(p)
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": "somebody else's"})
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": appVerifier})
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": "", "verifier": ""})
	// The ticket of the page is no code, and counts once too.
	ticket := outside.ask(p)
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": ticket, "verifier": appVerifier})
	if to := outside.answer(ticket, "no"); to.String() != "opentodoread://sso?state="+ofTheApp {
		t.Fatalf("cancelled: %v", to)
	}
	if to := outside.answer(ticket, "yes"); to.String() != "/?signin=sso_stale" {
		t.Fatalf("a ticket used twice: %v", to)
	}
	// Disconnected meanwhile, the code signs nobody in.
	code = outside.code(p)
	b.must(200, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})
	other.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": appVerifier})
	if other.in() {
		t.Fatal("somebody else is signed in")
	}
}

func TestAPhoneAppIsToldWhatWentWrong(t *testing.T) {
	s, p, b := withProvider(t, false)
	outside := &browser{t: t, s: s}
	if at := outside.follow(appStart()); at != "opentodoread://sso?error=sso_not_connected&state="+ofTheApp {
		t.Fatalf("not connected: %s", at)
	}
	p.SetUser(oidctest.User{Subject: "ada"})
	b.connect(p)
	p.SetUser(oidctest.User{Subject: "eve"})
	if at := outside.follow(atProvider(t, p, outside.follow(appStart()))); at != "opentodoread://sso?error=sso_stranger&state="+ofTheApp {
		t.Fatalf("somebody else: %s", at)
	}
	p.AuthorizeError = "access_denied"
	if at := outside.follow(atProvider(t, p, outside.follow(appStart()))); at != "opentodoread://sso?error=sso_failed&state="+ofTheApp {
		t.Fatalf("refused: %s", at)
	}
	for _, q := range []string{"app_challenge=short&app_state=" + ofTheApp, "app_state=" + ofTheApp, strings.SplitN(appStart(), "?", 2)[1] + "%22%3E"} {
		outside.must(400, "GET", "/api/v1/oidc/start?"+q, nil)
	}
}

// Both steps are over after two minutes, and an unanswered page never keeps the owner out.
func TestAPhoneAppsSignInEnds(t *testing.T) {
	s, p, b := withProvider(t, false)
	p.SetUser(oidctest.User{Subject: "ada"})
	b.connect(p)
	late := time.Duration(0)
	s.SSO = oidc.New(s.SSO.Config, p.HTTPClient(), func() time.Time { return time.Now().Add(late) })
	outside, app := &browser{t: t, s: s}, &browser{t: t, s: s}
	ticket := outside.ask(p)
	late += oidc.HandoffLasts + time.Second
	if to := outside.answer(ticket, "yes"); to.String() != "/?signin=sso_stale" {
		t.Fatalf("a late answer: %v", to)
	}
	code := outside.code(p)
	late += oidc.HandoffLasts + time.Second
	app.must(400, "POST", "/api/v1/oidc/app", map[string]string{"code": code, "verifier": appVerifier})
	for range 5 {
		outside.ask(p)
	}
	app.must(204, "POST", "/api/v1/oidc/app", map[string]string{"code": outside.code(p), "verifier": appVerifier})
}
