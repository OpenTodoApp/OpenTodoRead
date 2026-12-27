// Package oidc signs the owner in with an OpenID Connect provider of theirs, with the standard library alone: discovery,
// the authorization-code flow with PKCE and the verification of the identity token. It is OpenTodo's (internal/oidc
// there) without what a server of one person does not need. It knows nothing of accounts: whose identity it is, and what
// they may do, is the server's to say (internal/server/oidc.go).
package oidc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// Config is the provider as the owner names it, in the server's variables.
type Config struct {
	Issuer, ClientID, ClientSecret string
	// Name is what the button says.
	Name string
	// Only refuses the password once the owner connected the provider.
	Only bool
}

// maxBody caps the provider's answers.
const maxBody = 1 << 20

// Scopes are what is asked for: who it is, and a name and address to show them by.
const Scopes = "openid email profile"

// Metadata is what Read uses of the discovery document.
type Metadata struct {
	Issuer                   string   `json:"issuer"`
	AuthorizationEndpoint    string   `json:"authorization_endpoint"`
	TokenEndpoint            string   `json:"token_endpoint"`
	JWKSURI                  string   `json:"jwks_uri"`
	CodeChallengeMethods     []string `json:"code_challenge_methods_supported"`
	TokenEndpointAuthMethods []string `json:"token_endpoint_auth_methods_supported"`
}

var (
	// ErrDiscovery wraps failures to read what the provider says of itself.
	ErrDiscovery = errors.New("oidc: discovery failed")
	// ErrExchange wraps failures of the token endpoint.
	ErrExchange = errors.New("oidc: code exchange failed")
)

// ValidateIssuer accepts an https address without a user name, a query or a fragment.
func ValidateIssuer(issuer string) error {
	u, err := url.Parse(issuer)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return errors.New("must be the https address of the provider, such as https://sso.example.com/realms/home")
	}
	return nil
}

// SameIssuer compares issuers whether or not they end with a slash.
func SameIssuer(a, b string) bool { return strings.TrimRight(a, "/") == strings.TrimRight(b, "/") }

// Provider signs in with one provider. It keeps the discovery document and the keys for a while. Safe for concurrent use.
type Provider struct {
	Config
	client *http.Client
	now    func() time.Time
	states *stateCodec

	handoffs handoffs

	mu        sync.Mutex
	meta      *Metadata
	metaAt    time.Time
	metaErr   error
	keys      []JWK
	keysTried time.Time
}

// New is a provider asked through client (outbound.ForSignIn). Nothing is asked before someone signs in.
func New(c Config, client *http.Client, now func() time.Time) *Provider {
	return &Provider{Config: c, client: client, now: now, states: newStateCodec(now), handoffs: handoffs{now: now}}
}

// Begin starts a sign-in: the address to send the browser to, and the cookie that must come back with it. flow says what
// the sign-in is for.
func (p *Provider) Begin(ctx context.Context, redirect string, flow Flow) (address, cookie string, err error) {
	m, err := p.metadata(ctx)
	if err != nil {
		return "", "", err
	}
	a := p.states.start(flow)
	q := url.Values{
		"response_type": {"code"}, "client_id": {p.ClientID}, "redirect_uri": {redirect}, "scope": {Scopes},
		"state": {a.State}, "nonce": {a.Nonce}, "code_challenge": {challenge(a.Verifier)}, "code_challenge_method": {"S256"},
	}
	sep := "?"
	if strings.Contains(m.AuthorizationEndpoint, "?") {
		sep = "&"
	}
	return m.AuthorizationEndpoint + sep + q.Encode(), p.states.encode(a), nil
}

// Check says what a sign-in that came back is for, once: ErrState when it was not started by this browser, is too old or
// already came back.
func (p *Provider) Check(cookie, state string) (*Attempt, error) {
	return p.states.consume(cookie, state)
}

// Finish asks the provider who signed in, with the code it gave, and verifies the answer.
func (p *Provider) Finish(ctx context.Context, redirect string, a *Attempt, code string) (*Claims, error) {
	m, err := p.metadata(ctx)
	if err != nil {
		return nil, err
	}
	raw, err := p.exchange(ctx, m, code, a.Verifier, redirect)
	if err != nil {
		return nil, err
	}
	return VerifyIDToken(raw, func(kid string) ([]JWK, error) { return p.keysFor(ctx, m, kid) },
		VerifyOptions{Issuer: m.Issuer, ClientID: p.ClientID, Nonce: a.Nonce, Now: p.now()})
}

// challenge is the S256 code challenge of a verifier (RFC 7636).
func challenge(verifier string) string {
	h := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

const (
	// metadataLasts is how long a discovery document is used.
	metadataLasts = time.Hour
	// askAgain is the least time between two tries of a document that failed, or for a key not known: people pressing the
	// button, or forged tokens, cannot become a flood of requests to the provider.
	askAgain = 10 * time.Second
)

func (p *Provider) metadata(ctx context.Context) (*Metadata, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	age := p.now().Sub(p.metaAt)
	if p.meta != nil && age < metadataLasts || p.metaErr != nil && age < askAgain {
		return p.meta, p.metaErr
	}
	// Whoever asked first may leave: the answer is for the others too.
	p.meta, p.metaErr = p.discover(context.WithoutCancel(ctx))
	p.metaAt = p.now()
	return p.meta, p.metaErr
}

// discover reads <issuer>/.well-known/openid-configuration and checks that it is the issuer's own and that its addresses
// are https.
func (p *Provider) discover(ctx context.Context) (*Metadata, error) {
	var m Metadata
	if err := p.getJSON(ctx, strings.TrimRight(p.Issuer, "/")+"/.well-known/openid-configuration", &m); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDiscovery, err)
	}
	if !SameIssuer(m.Issuer, p.Issuer) {
		return nil, fmt.Errorf("%w: the provider says its issuer is %.200q, not %q", ErrDiscovery, m.Issuer, p.Issuer)
	}
	for name, v := range map[string]string{"authorization_endpoint": m.AuthorizationEndpoint, "token_endpoint": m.TokenEndpoint, "jwks_uri": m.JWKSURI} {
		if u, err := url.Parse(v); err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, fmt.Errorf("%w: %s must be an https address", ErrDiscovery, name)
		}
	}
	if len(m.CodeChallengeMethods) > 0 && !slices.Contains(m.CodeChallengeMethods, "S256") {
		return nil, fmt.Errorf("%w: the provider does not support PKCE with S256", ErrDiscovery)
	}
	return &m, nil
}

func (p *Provider) getJSON(ctx context.Context, address string, into any) error {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	r.Header.Set("Accept", "application/json")
	resp, err := p.client.Do(r)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered HTTP %d", address, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(into); err != nil {
		return fmt.Errorf("%s did not answer with JSON", address)
	}
	return nil
}

// exchange redeems the code for the raw identity token. The client says who it is with HTTP basic auth, unless the
// provider only takes client_secret_post; without a secret it sends its id alone.
func (p *Provider) exchange(ctx context.Context, m *Metadata, code, verifier, redirect string) (string, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {redirect}, "code_verifier": {verifier}}
	basic := p.ClientSecret != "" && (len(m.TokenEndpointAuthMethods) == 0 || slices.Contains(m.TokenEndpointAuthMethods, "client_secret_basic"))
	if !basic {
		form.Set("client_id", p.ClientID)
		if p.ClientSecret != "" {
			form.Set("client_secret", p.ClientSecret)
		}
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, m.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrExchange, err)
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Accept", "application/json")
	if basic { // RFC 6749 2.3.1: both parts are form-encoded first
		r.SetBasicAuth(url.QueryEscape(p.ClientID), url.QueryEscape(p.ClientSecret))
	}
	resp, err := p.client.Do(r)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrExchange, err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		IDToken     string `json:"id_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&out); err != nil {
		return "", fmt.Errorf("%w: HTTP %d without JSON", ErrExchange, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK || out.Error != "" {
		return "", fmt.Errorf("%w: HTTP %d %.100s %.200s", ErrExchange, resp.StatusCode, out.Error, out.Description)
	}
	if out.IDToken == "" {
		return "", fmt.Errorf("%w: no id_token in the answer", ErrExchange)
	}
	return out.IDToken, nil
}

// keysFor is the provider's keys, asked for again when none of those kept has this id.
func (p *Provider) keysFor(ctx context.Context, m *Metadata, kid string) ([]JWK, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	known := slices.ContainsFunc(p.keys, func(k JWK) bool { return k.Kid == kid })
	if known || !p.keysTried.IsZero() && p.now().Sub(p.keysTried) < askAgain {
		return p.keys, nil
	}
	p.keysTried = p.now()
	var set JWKS
	if err := p.getJSON(ctx, m.JWKSURI, &set); err != nil {
		return nil, err
	}
	p.keys = set.Keys
	return p.keys, nil
}
