package oidc

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
)

// What a sign-in needs when it comes back travels in one cookie, signed with a key of this process, so nothing is kept
// for the sign-ins that never do. Starting the server again only ends those under way. Each comes back once.

// FlowLasts is how long a sign-in may take.
const FlowLasts = 10 * time.Minute

// ErrState says that a sign-in was not started by this browser, took too long, or already came back.
var ErrState = errors.New("oidc: the sign-in was not started here, or is over")

// Flow is what a sign-in is for.
type Flow struct {
	// Connect is the session, as the store names it, that connects the identity to the owner; empty signs in.
	Connect []byte `json:"c,omitempty"`
	// App is the phone app that started it; empty in a browser.
	App
}

// Attempt is one sign-in under way.
type Attempt struct {
	Flow
	State    string `json:"s"`
	Nonce    string `json:"n"`
	Verifier string `json:"v"`
	Until    int64  `json:"e"` // Unix seconds
}

type stateCodec struct {
	key []byte
	now func() time.Time

	mu   sync.Mutex
	used map[string]int64 // state -> until
}

func newStateCodec(now func() time.Time) *stateCodec {
	key := make([]byte, 32)
	_, _ = rand.Read(key) // never fails (crypto/rand)
	return &stateCodec{key: key, now: now, used: map[string]int64{}}
}

func (c *stateCodec) start(f Flow) Attempt {
	// A verifier has 43 characters or more (RFC 7636); a Text has 26, of 130 random bits.
	return Attempt{Flow: f, State: rand.Text(), Nonce: rand.Text(), Verifier: rand.Text() + rand.Text(), Until: c.now().Add(FlowLasts).Unix()}
}

func (c *stateCodec) encode(a Attempt) string {
	raw, _ := json.Marshal(a) // strings, bytes and a number: never fails
	p := base64.RawURLEncoding.EncodeToString(raw)
	return p + "." + base64.RawURLEncoding.EncodeToString(c.sign(p))
}

func (c *stateCodec) sign(payload string) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write([]byte(payload))
	return m.Sum(nil)
}

func (c *stateCodec) consume(cookie, state string) (*Attempt, error) {
	p, signed, _ := strings.Cut(cookie, ".")
	sig, err := base64.RawURLEncoding.DecodeString(signed)
	if err != nil || !hmac.Equal(sig, c.sign(p)) {
		return nil, ErrState
	}
	var a Attempt
	raw, err := base64.RawURLEncoding.DecodeString(p)
	if err != nil || json.Unmarshal(raw, &a) != nil {
		return nil, ErrState
	}
	now := c.now().Unix()
	if now > a.Until || state == "" || !hmac.Equal([]byte(state), []byte(a.State)) {
		return nil, ErrState
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for s, until := range c.used {
		if until < now {
			delete(c.used, s)
		}
	}
	if _, seen := c.used[a.State]; seen {
		return nil, ErrState
	}
	c.used[a.State] = a.Until
	return &a, nil
}
