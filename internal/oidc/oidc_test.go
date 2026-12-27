package oidc_test

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc/oidctest"
)

func baseClaims(p *oidctest.Provider, now time.Time) map[string]any {
	return map[string]any{
		"iss": p.Issuer(), "sub": "abc", "aud": p.ClientID, "exp": now.Add(5 * time.Minute).Unix(),
		"iat": now.Unix(), "nonce": "n-1", "email": "a@example.com",
	}
}

func lookup(p *oidctest.Provider) oidc.KeyLookup {
	return func(string) ([]oidc.JWK, error) { return p.JWKS().Keys, nil }
}

func opts(p *oidctest.Provider, now time.Time) oidc.VerifyOptions {
	return oidc.VerifyOptions{Issuer: p.Issuer(), ClientID: p.ClientID, Nonce: "n-1", Now: now}
}

// TestVerifyIDTokenVectors covers every accepted algorithm and the refusals:
// alg none, HMAC confusion, unknown or missing kid, tampering, and each claim
// check (issuer, audience, azp, expiry with leeway, iat, nbf, nonce, sub).
func TestVerifyIDTokenVectors(t *testing.T) {
	p := oidctest.New(t)
	now := time.Now()
	for _, alg := range []string{"RS256", "RS384", "RS512", "PS256", "PS384", "PS512", "ES256", "EdDSA"} {
		t.Run("accept "+alg, func(t *testing.T) {
			c, err := oidc.VerifyIDToken(p.Sign(baseClaims(p, now), alg), lookup(p), opts(p, now))
			if err != nil {
				t.Fatal(err)
			}
			if c.Subject != "abc" || c.Email != "a@example.com" {
				t.Fatalf("claims = %+v", c)
			}
		})
	}
	t.Run("accept within leeway, array audience with azp", func(t *testing.T) {
		cl := baseClaims(p, now)
		cl["exp"] = now.Add(-30 * time.Second).Unix()
		cl["aud"] = []string{p.ClientID, "other"}
		cl["azp"] = p.ClientID
		if _, err := oidc.VerifyIDToken(p.Sign(cl, "RS256"), lookup(p), opts(p, now)); err != nil {
			t.Fatal(err)
		}
	})

	enc := base64.RawURLEncoding.EncodeToString
	hdr := func(h map[string]any) string { b, _ := json.Marshal(h); return enc(b) }
	payload := func(c map[string]any) string { b, _ := json.Marshal(c); return enc(b) }
	// HS256 "signed" with the RSA modulus as the secret: the classic key confusion.
	confusion := func() string {
		in := hdr(map[string]any{"alg": "HS256", "kid": "rsa1"}) + "." + payload(baseClaims(p, now))
		m := hmac.New(sha256.New, p.RSA.N.Bytes())
		m.Write([]byte(in))
		return in + "." + enc(m.Sum(nil))
	}
	mutate := func(f func(map[string]any)) string {
		cl := baseClaims(p, now)
		f(cl)
		return p.Sign(cl, "RS256")
	}
	good := p.Sign(baseClaims(p, now), "RS256")
	parts := strings.Split(good, ".")
	other := baseClaims(p, now)
	other["sub"] = "someone-else"

	cases := map[string]string{
		"alg none":            hdr(map[string]any{"alg": "none", "kid": "rsa1"}) + "." + payload(baseClaims(p, now)) + ".",
		"alg HS256 confusion": confusion(),
		"alg ES512":           p.SignWith(map[string]any{"alg": "ES512", "kid": "ec1"}, baseClaims(p, now)),
		"missing kid":         p.SignWith(map[string]any{"alg": "RS256"}, baseClaims(p, now)),
		"unknown kid":         p.SignWith(map[string]any{"alg": "RS256", "kid": "nope"}, baseClaims(p, now)),
		"kid of another key":  p.SignWith(map[string]any{"alg": "RS256", "kid": "ec1"}, baseClaims(p, now)),
		"crit header":         p.SignWith(map[string]any{"alg": "RS256", "kid": "rsa1", "crit": []string{"x"}}, baseClaims(p, now)),
		"tampered payload":    parts[0] + "." + payload(other) + "." + parts[2],
		"truncated signature": parts[0] + "." + parts[1] + "." + parts[2][:20],
		"two parts":           parts[0] + "." + parts[1],
		"wrong issuer":        mutate(func(c map[string]any) { c["iss"] = "https://evil.example.com" }),
		"wrong audience":      mutate(func(c map[string]any) { c["aud"] = "someone-else" }),
		"azp mismatch":        mutate(func(c map[string]any) { c["aud"] = []string{p.ClientID, "x"}; c["azp"] = "x" }),
		"multi aud no azp":    mutate(func(c map[string]any) { c["aud"] = []string{p.ClientID, "x"} }),
		"expired":             mutate(func(c map[string]any) { c["exp"] = now.Add(-2 * time.Minute).Unix() }),
		"no exp":              mutate(func(c map[string]any) { delete(c, "exp") }),
		"iat in future":       mutate(func(c map[string]any) { c["iat"] = now.Add(5 * time.Minute).Unix() }),
		"nbf in future":       mutate(func(c map[string]any) { c["nbf"] = now.Add(5 * time.Minute).Unix() }),
		"nonce mismatch":      mutate(func(c map[string]any) { c["nonce"] = "other" }),
		"no nonce":            mutate(func(c map[string]any) { delete(c, "nonce") }),
		"no sub":              mutate(func(c map[string]any) { delete(c, "sub") }),
	}
	for name, tok := range cases {
		t.Run("refuse "+name, func(t *testing.T) {
			if _, err := oidc.VerifyIDToken(tok, lookup(p), opts(p, now)); !errors.Is(err, oidc.ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
	t.Run("refuse ES256 key advertised for another alg", func(t *testing.T) {
		keys := p.JWKS().Keys
		for i := range keys {
			keys[i].Alg = "RS256"
		}
		tok := p.Sign(baseClaims(p, now), "ES256")
		if _, err := oidc.VerifyIDToken(tok, func(string) ([]oidc.JWK, error) { return keys, nil }, opts(p, now)); err == nil {
			t.Fatal("accepted a key whose alg does not match")
		}
	})
	t.Run("refuse small RSA key", func(t *testing.T) {
		keys := p.JWKS().Keys
		keys[0].N = enc(p.RSA.N.Bytes()[:128]) // 1024-bit modulus
		if _, err := oidc.VerifyIDToken(good, func(string) ([]oidc.JWK, error) { return keys, nil }, opts(p, now)); err == nil {
			t.Fatal("accepted a 1024-bit RSA key")
		}
	})
}

// TestRFC8037Ed25519Vector checks the EdDSA path against the published RFC 8037
// appendix A.4 signature (no kid in that header, so the key is tagged with one
// and the token re-headed is not possible; the raw signature is checked).
func TestRFC8037Ed25519Vector(t *testing.T) {
	x, _ := base64.RawURLEncoding.DecodeString("11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo")
	jws := "eyJhbGciOiJFZERTQSJ9.RXhhbXBsZSBvZiBFZDI1NTE5IHNpZ25pbmc.hgyY0il_MGCjP0JzlnLWG1PPOt7-09PGcvMg3AIbQR6dWbhijcNR4ki4iylGjg5BhVsPt9g7sVvpAr_MuM0KAg"
	parts := strings.Split(jws, ".")
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	if !ed25519.Verify(ed25519.PublicKey(x), []byte(parts[0]+"."+parts[1]), sig) {
		t.Fatal("RFC 8037 A.4 vector does not verify")
	}
	// The same key through the JWK path refuses this token because it has no kid.
	key := oidc.JWK{Kty: "OKP", Crv: "Ed25519", X: "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo"}
	if _, err := oidc.VerifyIDToken(jws, func(string) ([]oidc.JWK, error) { return []oidc.JWK{key}, nil }, oidc.VerifyOptions{}); err == nil {
		t.Fatal("token without kid accepted")
	}
}

const back = "https://read.example.com/api/v1/oidc/callback"

func provider(p *oidctest.Provider, now func() time.Time) *oidc.Provider {
	return oidc.New(oidc.Config{Issuer: p.Issuer(), ClientID: p.ClientID, ClientSecret: p.ClientSecret}, p.HTTPClient(), now)
}

// begin starts a sign-in and goes through the provider's page: the cookie, and what the browser comes back with.
func begin(t *testing.T, p *oidctest.Provider, o *oidc.Provider, f oidc.Flow) (cookie string, q url.Values) {
	t.Helper()
	address, cookie, err := o.Begin(t.Context(), back, f)
	if err != nil {
		t.Fatal(err)
	}
	r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.HTTPClient().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	to, err := resp.Location()
	if err != nil || !strings.HasPrefix(to.String(), back) {
		t.Fatalf("back to %v %v", to, err)
	}
	return cookie, to.Query()
}

func TestSignIn(t *testing.T) {
	p := oidctest.New(t)
	o := provider(p, time.Now)
	cookie, q := begin(t, p, o, oidc.Flow{Connect: []byte("session")})
	if a := p.LastAuthorize; a.Get("scope") != oidc.Scopes || a.Get("nonce") == "" || a.Get("code_challenge") == "" {
		t.Fatalf("asked with %v", a)
	}
	a, err := o.Check(cookie, q.Get("state"))
	if err != nil || string(a.Connect) != "session" {
		t.Fatalf("%+v %v", a, err)
	}
	c, err := o.Finish(t.Context(), back, a, q.Get("code"))
	if err != nil || c.Subject != "user-1" || c.Label() != "ada@example.com" || p.LastClientAuth != "basic" {
		t.Fatalf("%+v %v %s", c, err, p.LastClientAuth)
	}
	// The code is good once, and only with its own verifier and the right secret.
	if _, err := o.Finish(t.Context(), back, a, q.Get("code")); !errors.Is(err, oidc.ErrExchange) {
		t.Fatalf("again: %v", err)
	}
	cookie, q = begin(t, p, o, oidc.Flow{})
	a, _ = o.Check(cookie, q.Get("state"))
	a.Verifier = strings.Repeat("x", 52)
	if _, err := o.Finish(t.Context(), back, a, q.Get("code")); !errors.Is(err, oidc.ErrExchange) {
		t.Fatalf("another verifier: %v", err)
	}
	// An answer meant for another sign-in is refused by its nonce.
	cookie, q = begin(t, p, o, oidc.Flow{})
	a, _ = o.Check(cookie, q.Get("state"))
	a.Nonce = "other"
	if _, err := o.Finish(t.Context(), back, a, q.Get("code")); !errors.Is(err, oidc.ErrInvalidToken) {
		t.Fatalf("another nonce: %v", err)
	}
	wrong := oidc.New(oidc.Config{Issuer: p.Issuer(), ClientID: p.ClientID, ClientSecret: "s3cret-guess"}, p.HTTPClient(), time.Now)
	cookie, q = begin(t, p, wrong, oidc.Flow{})
	a, _ = wrong.Check(cookie, q.Get("state"))
	if _, err := wrong.Finish(t.Context(), back, a, q.Get("code")); !errors.Is(err, oidc.ErrExchange) || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("a wrong secret: %v", err)
	}
}

func TestStateIsForOneBrowserOnceAndForAWhile(t *testing.T) {
	p := oidctest.New(t)
	now := time.Now()
	o := provider(p, func() time.Time { return now })
	cookie, q := begin(t, p, o, oidc.Flow{})
	state := q.Get("state")
	forged := []byte(cookie)
	if i := len(forged) - 5; forged[i] == 'A' {
		forged[i] = 'B'
	} else {
		forged[i] = 'A'
	}
	for name, try := range map[string][2]string{"no cookie": {"", state}, "no state": {cookie, ""}, "another state": {cookie, "x"}, "forged": {string(forged), state}} {
		if _, err := o.Check(try[0], try[1]); !errors.Is(err, oidc.ErrState) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := provider(p, time.Now).Check(cookie, state); !errors.Is(err, oidc.ErrState) {
		t.Errorf("another server's: %v", err)
	}
	if _, err := o.Check(cookie, state); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Check(cookie, state); !errors.Is(err, oidc.ErrState) {
		t.Errorf("twice: %v", err)
	}
	cookie, q = begin(t, p, o, oidc.Flow{})
	now = now.Add(oidc.FlowLasts + 2*time.Second)
	if _, err := o.Check(cookie, q.Get("state")); !errors.Is(err, oidc.ErrState) {
		t.Errorf("too late: %v", err)
	}
}

func TestDiscovery(t *testing.T) {
	p := oidctest.New(t)
	now := time.Now()
	clock := func() time.Time { return now }
	// The same issuer with a slash is the same.
	if _, _, err := oidc.New(oidc.Config{Issuer: p.Issuer() + "/", ClientID: "read"}, p.HTTPClient(), clock).Begin(t.Context(), back, oidc.Flow{}); err != nil {
		t.Fatal(err)
	}
	// One that says it is another is not, and is not asked again at once.
	o := provider(p, clock)
	p.IssuerOverride = "https://other.example.com"
	if _, _, err := o.Begin(t.Context(), back, oidc.Flow{}); !errors.Is(err, oidc.ErrDiscovery) {
		t.Fatalf("another issuer: %v", err)
	}
	p.IssuerOverride = ""
	if _, _, err := o.Begin(t.Context(), back, oidc.Flow{}); !errors.Is(err, oidc.ErrDiscovery) {
		t.Fatalf("asked again at once: %v", err)
	}
	now = now.Add(time.Minute)
	if _, _, err := o.Begin(t.Context(), back, oidc.Flow{}); err != nil {
		t.Fatalf("a minute later: %v", err)
	}
	for _, bad := range []string{"http://sso.example.com", "sso.example.com", "https://me:x@sso.example.com", "https://sso.example.com?x=1"} {
		if oidc.ValidateIssuer(bad) == nil {
			t.Errorf("%s is accepted", bad)
		}
	}
}

// A key not known is asked for once, not at every token that names one.
func TestUnknownKeysAreAskedForOnce(t *testing.T) {
	p := oidctest.New(t)
	now := time.Now()
	o := provider(p, func() time.Time { return now })
	finish := func() error {
		cookie, q := begin(t, p, o, oidc.Flow{})
		a, err := o.Check(cookie, q.Get("state"))
		if err != nil {
			t.Fatal(err)
		}
		_, err = o.Finish(t.Context(), back, a, q.Get("code"))
		return err
	}
	for range 2 {
		if err := finish(); err != nil {
			t.Fatal(err)
		}
	}
	if p.JWKSRequests != 1 {
		t.Fatalf("asked %d times for known keys", p.JWKSRequests)
	}
	p.Kid = "rotated"
	now = now.Add(time.Minute)
	for range 3 {
		if err := finish(); !errors.Is(err, oidc.ErrInvalidToken) {
			t.Fatalf("an unknown key: %v", err)
		}
	}
	if p.JWKSRequests != 2 {
		t.Fatalf("asked %d times, want 2", p.JWKSRequests)
	}
}

func TestLabel(t *testing.T) {
	for want, c := range map[string]oidc.Claims{
		"a@example.com": {Email: "a@example.com", Name: "Ada"}, "Ada L": {Name: " Ada\n L "}, "ada": {PreferredUsername: "ada"}, "": {Subject: "x", Name: strings.Repeat("x", 300)},
	} {
		if got := c.Label(); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
