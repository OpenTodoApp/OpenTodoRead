package oidc

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"slices"
	"sync"
	"time"
)

// The phone apps sign in in the system's browser, whose cookies are not theirs (OpenTodo's app-sso-system-browser). What
// comes back from the provider waits here, in memory: first for the person to confirm it on a page in that browser, with
// a ticket, then for the app to fetch it, with a code sent to the app's own address and a verifier that only the app
// which started has.

// HandoffLasts is how long each of the two steps may take.
const HandoffLasts = 2 * time.Minute

// maxHandoffs is how many wait at once. Only the owner's own identity gets this far, so a new one takes the place of the
// oldest: a browser closed without an answer leaves one behind, and must not keep the owner out.
const maxHandoffs = 3

// Handoff is a sign-in on its way to a phone app.
type Handoff struct {
	Subject string // who signed in
	App
}

// App is the part of a sign-in that belongs to the phone app that started it.
type App struct {
	Challenge string `json:"ac,omitempty"` // S256 of the app's verifier (RFC 7636)
	State     string `json:"as,omitempty"` // sent back with the answer, so that the app knows its own
}

// Valid says whether both are what an app sends: a digest, and a short text that is safe in an address.
func (a App) Valid() bool {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(a.Challenge)
	return err == nil && len(raw) == 32 && len(a.State) >= 16 && len(a.State) <= 128 && !slices.ContainsFunc([]byte(a.State), func(c byte) bool {
		return (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '-' && c != '_'
	})
}

type waiting struct {
	Handoff
	ticket, code string // one or the other
	until        time.Time
}

type handoffs struct {
	now func() time.Time

	mu  sync.Mutex
	all []waiting // oldest first
}

func secret() string { return rand.Text() + rand.Text() }

func same(a, b string) bool { return a != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// take removes the one that is, and gives it if it is still in time.
func (h *handoffs) take(is func(waiting) bool) (waiting, bool) {
	i := slices.IndexFunc(h.all, is)
	if i < 0 {
		return waiting{}, false
	}
	w := h.all[i]
	h.all = slices.Delete(h.all, i, i+1)
	return w, !h.now().After(w.until)
}

func (h *handoffs) add(w waiting) {
	w.until = h.now().Add(HandoffLasts)
	if len(h.all) >= maxHandoffs {
		h.all = slices.Delete(h.all, 0, 1)
	}
	h.all = append(h.all, w)
}

// Hold keeps a sign-in until the person confirms it with the ticket.
func (p *Provider) Hold(o Handoff) (ticket string) {
	h := &p.handoffs
	h.mu.Lock()
	defer h.mu.Unlock()
	ticket = secret()
	h.add(waiting{Handoff: o, ticket: ticket})
	return ticket
}

// Confirm ends a ticket. With yes the sign-in waits for the app, which fetches it with the code; without, it is over.
func (p *Provider) Confirm(ticket string, yes bool) (code string, app App, ok bool) {
	h := &p.handoffs
	h.mu.Lock()
	defer h.mu.Unlock()
	w, ok := h.take(func(w waiting) bool { return same(w.ticket, ticket) })
	if !ok {
		return "", App{}, false
	}
	if yes {
		code = secret()
		h.add(waiting{Handoff: w.Handoff, code: code})
	}
	return code, w.App, true
}

// Redeem gives the sign-in of a code to the app that holds the verifier. A code is tried once, right or wrong.
func (p *Provider) Redeem(code, verifier string) (subject string, ok bool) {
	h := &p.handoffs
	h.mu.Lock()
	defer h.mu.Unlock()
	w, ok := h.take(func(w waiting) bool { return same(w.code, code) })
	if !ok || !same(w.Challenge, challenge(verifier)) {
		return "", false
	}
	return w.Subject, true
}
