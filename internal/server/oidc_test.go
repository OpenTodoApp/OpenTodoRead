package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc/oidctest"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

const ownPassword = "a long password"

// withProvider is a server set up by its owner, with a provider it may sign in with.
func withProvider(t *testing.T, only bool) (*Server, *oidctest.Provider, *browser) {
	t.Helper()
	s := newServer(t, "https://read.example.com", false)
	p := oidctest.New(t)
	s.SSO = oidc.New(oidc.Config{Issuer: p.Issuer(), ClientID: p.ClientID, ClientSecret: p.ClientSecret, Name: "Home SSO", Only: only}, p.HTTPClient(), time.Now)
	s.limit.most = 1000
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": ownPassword})
	return s, p, b
}

// atProvider goes through the provider's page and gives the path it sends the browser back to.
func atProvider(t *testing.T, p *oidctest.Provider, address string) string {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.HTTPClient().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	back, err := resp.Location()
	if err != nil || back.Scheme+"://"+back.Host != "https://read.example.com" {
		t.Fatalf("sent back to %v %v", back, err)
	}
	return back.RequestURI()
}

// follow asks for a page that sends the browser elsewhere, and says where.
func (b *browser) follow(target string) string {
	b.t.Helper()
	w, _ := b.call("GET", target, nil)
	if w.Code != http.StatusSeeOther {
		b.t.Fatalf("%s: %d %s", target, w.Code, w.Body)
	}
	return w.Header().Get("Location")
}

func (b *browser) in() bool {
	b.t.Helper()
	return b.must(200, "GET", "/api/v1/status", nil)["me"] != nil
}

func (b *browser) connect(p *oidctest.Provider) string {
	b.t.Helper()
	address := b.must(200, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})["url"].(string)
	return b.follow(atProvider(b.t, p, address))
}

func TestTheOwnerSignsInWithTheirProvider(t *testing.T) {
	s, p, b := withProvider(t, false)
	stranger := &browser{t: t, s: s}

	// Nobody comes in, or becomes the owner, before the owner connects: not even with the owner's address.
	p.SetUser(oidctest.User{Subject: "eve", Email: "a@example.com"})
	if at := stranger.follow("/api/v1/oidc/start"); at != "/?signin=sso_not_connected" {
		t.Fatalf("not connected: %s", at)
	}
	if st := stranger.must(200, "GET", "/api/v1/status", nil); st["sso"] != nil {
		t.Fatalf("offered before it works: %v", st)
	}

	p.SetUser(oidctest.User{Subject: "ada", Email: "ada@sso.example"})
	b.must(403, "POST", "/api/v1/oidc/connect", map[string]string{"password": "not my password"})
	if at := b.connect(p); at != "/settings/account" {
		t.Fatalf("connected: %s", at)
	}
	me := b.must(200, "GET", "/api/v1/status", nil)["me"].(map[string]any)["sso"].(map[string]any)
	if me["connected"] != true || me["as"] != "ada@sso.example" || me["name"] != "Home SSO" {
		t.Fatalf("shown %v", me)
	}

	// Now it signs in, and the password still does.
	phone := &browser{t: t, s: s}
	st := phone.must(200, "GET", "/api/v1/status", nil)
	if got := st["sso"].(map[string]any); got["name"] != "Home SSO" || got["only"] != false || len(got) != 2 {
		t.Fatalf("a visitor is told %v", got)
	}
	if at := phone.follow(atProvider(t, p, phone.follow("/api/v1/oidc/start"))); at != "/" || !phone.in() {
		t.Fatalf("signed in: %s", at)
	}
	(&browser{t: t, s: s}).must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": ownPassword})

	// Anybody else of the same provider is refused, with the owner's addresses too.
	p.SetUser(oidctest.User{Subject: "eve", Email: "ada@sso.example"})
	if at := stranger.follow(atProvider(t, p, stranger.follow("/api/v1/oidc/start"))); at != "/?signin=sso_stranger" || stranger.in() {
		t.Fatalf("somebody else: %s", at)
	}

	// Disconnected, it signs in no more, and the devices it signed in are out.
	b.must(403, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": "not my password"})
	b.must(200, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})
	if phone.in() || !b.in() {
		t.Fatal("disconnecting did not sign out the others alone")
	}
	if at := phone.follow("/api/v1/oidc/start"); at != "/?signin=sso_not_connected" {
		t.Fatalf("disconnected: %s", at)
	}
}

// A sign-in counts only in the browser that started it, once, and one that connects only in the session that asked.
func TestASignInBelongsToWhoStartedIt(t *testing.T) {
	s, p, b := withProvider(t, false)
	p.SetUser(oidctest.User{Subject: "ada"})
	b.connect(p)

	one := &browser{t: t, s: s}
	back := atProvider(t, p, one.follow("/api/v1/oidc/start"))
	if at := (&browser{t: t, s: s}).follow(back); at != "/?signin=sso_stale" {
		t.Fatalf("another browser: %s", at)
	}
	cookies := one.cookie
	if one.follow(back); !one.in() {
		t.Fatal("not signed in")
	}
	again := &browser{t: t, s: s, cookie: cookies}
	if at := again.follow(back); at != "/?signin=sso_stale" || again.in() {
		t.Fatalf("twice: %s", at)
	}

	// One identity does not quietly take the place of another.
	b.must(409, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})
	b.must(200, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})

	// The person signs out while the provider's page is open: who comes back is nobody, and connects nothing.
	p.SetUser(oidctest.User{Subject: "eve"})
	address := b.must(200, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})["url"].(string)
	b.must(204, "POST", "/api/v1/signout", nil)
	b.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": ownPassword})
	if at := b.follow(atProvider(t, p, address)); at != "/settings/account?signin=sso_stale" {
		t.Fatalf("another session connected: %s", at)
	}
	// Nor does a session that ends while the provider is asked who it is.
	address = b.must(200, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})["url"].(string)
	back = atProvider(t, p, address)
	p.MutateClaims = func(map[string]any) { _ = s.Store.ForgetIdentity(t.Context(), nil) }
	if at := b.follow(back); at != "/settings/account?signin=sso_stale" || b.in() {
		t.Fatalf("an ended session connected: %s", at)
	}
	if id, err := s.Store.Identity(t.Context()); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("%+v %v", id, err)
	}
}

func TestAProviderThatFails(t *testing.T) {
	s, p, b := withProvider(t, false)
	b.connect(p)
	v := &browser{t: t, s: s}
	p.AuthorizeError = "access_denied"
	if at := v.follow(atProvider(t, p, v.follow("/api/v1/oidc/start"))); at != "/?signin=sso_failed" {
		t.Fatalf("refused: %s", at)
	}
	p.AuthorizeError = ""
	p.MutateClaims = func(c map[string]any) { c["aud"] = "another app" }
	if at := v.follow(atProvider(t, p, v.follow("/api/v1/oidc/start"))); at != "/?signin=sso_failed" || v.in() {
		t.Fatalf("a token for another app: %s", at)
	}
	// Gone altogether, the button says so and the password signs in.
	s.SSO = oidc.New(s.SSO.Config, p.HTTPClient(), time.Now)
	p.Server.Close()
	if at := v.follow("/api/v1/oidc/start"); at != "/?signin=sso_failed" {
		t.Fatalf("gone: %s", at)
	}
	b.must(200, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})
	b.must(502, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})
	v.must(200, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": ownPassword})
}

// With OTR_OIDC_SSO_ONLY the password signs nobody in, but only once there is another way in.
func TestOnlyTheProvider(t *testing.T) {
	s, p, b := withProvider(t, true)
	signIn := func(want int) {
		t.Helper()
		(&browser{t: t, s: s}).must(want, "POST", "/api/v1/signin", map[string]string{"email": "a@example.com", "password": ownPassword})
	}
	signIn(200)
	b.connect(p)
	signIn(403)
	if got := (&browser{t: t, s: s}).must(200, "GET", "/api/v1/status", nil)["sso"].(map[string]any); got["only"] != true {
		t.Fatalf("a visitor is told %v", got)
	}
	// Scripts and other RSS apps have their own ways in.
	token := b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "cli"})["secret"].(string)
	cli := &browser{t: t, s: s, token: token}
	cli.must(200, "GET", "/api/v1/sources", nil)
	cli.must(403, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})
	cli.must(403, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})

	// Another provider in the variables, the variable taken away or the identity disconnected: the password is back.
	had := s.SSO
	s.SSO = oidc.New(oidc.Config{Issuer: "https://new.example.com", ClientID: "read", Only: true}, p.HTTPClient(), time.Now)
	signIn(200)
	s.SSO = nil
	signIn(200)
	b.must(404, "POST", "/api/v1/oidc/connect", map[string]string{"password": ownPassword})
	s.SSO = had
	signIn(403)
	b.must(200, "POST", "/api/v1/oidc/disconnect", map[string]string{"password": ownPassword})
	signIn(200)
}

func TestProviderCookiesAndLimits(t *testing.T) {
	s, p, b := withProvider(t, false)
	b.connect(p)
	s.limit.most = 10
	r := httptest.NewRequest("GET", "/api/v1/oidc/start", nil)
	r.RemoteAddr = "203.0.113.9:1"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	c := w.Result().Cookies()
	if len(c) != 1 || c[0].Name != "__Host-read-sso" || !c[0].HttpOnly || !c[0].Secure || c[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie %+v", c)
	}
	at, _ := url.Parse(w.Header().Get("Location"))
	if at.Query().Get("redirect_uri") != "https://read.example.com/api/v1/oidc/callback" || strings.Contains(at.String(), p.ClientSecret) {
		t.Fatalf("sent to %v", at)
	}
	for _, target := range []string{"/api/v1/oidc/start", "/api/v1/oidc/callback"} {
		last := ""
		for range 12 {
			r := httptest.NewRequest("GET", target, nil)
			r.RemoteAddr = "203.0.113.10:1"
			w := httptest.NewRecorder()
			s.ServeHTTP(w, r)
			last = w.Header().Get("Location")
		}
		if last != "/?signin=slow_down" {
			t.Errorf("%s has no limit: %s", target, last)
		}
	}
	// Another site's page cannot use up the attempts, or start anything, with a picture.
	r = httptest.NewRequest("GET", "/api/v1/oidc/start", nil)
	r.Header.Set("Sec-Fetch-Dest", "image")
	w = httptest.NewRecorder()
	if s.ServeHTTP(w, r); w.Code != 403 || len(w.Result().Cookies()) != 0 {
		t.Errorf("a picture started a sign-in: %d", w.Code)
	}
	slow := 0
	for range 12 {
		if w, _ := b.call("POST", "/api/v1/oidc/connect", map[string]string{"password": "a guess of mine"}); w.Code == 429 {
			slow++
		}
	}
	if slow == 0 {
		t.Error("passwords can be tried without a limit")
	}
}

func TestNoProviderOnTheDemo(t *testing.T) {
	s := newServer(t, "https://demo.example.com", true)
	b := &browser{t: t, s: s}
	b.must(403, "GET", "/api/v1/oidc/start", nil)
	b.must(403, "GET", "/api/v1/oidc/callback", nil)
	b.must(403, "POST", "/api/v1/oidc/confirm", nil)
	b.must(403, "POST", "/api/v1/oidc/app", nil)
	if st := b.must(200, "GET", "/api/v1/status", nil); st["sso"] != nil {
		t.Fatalf("the demo offers %v", st["sso"])
	}
}
