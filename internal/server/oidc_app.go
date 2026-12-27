package server

import (
	"bytes"
	"html/template"
	"net/http"
	"net/url"

	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Signing in from a phone app (OpenSpec: phone-app, "Signing in with a provider"), as OpenTodo's apps do. The app opens
// oidcStart in the system's browser with a challenge and a state of its own, because providers refuse web views and the
// person's passkeys and other sign-ins are in the browser. Back from the provider, that browser is not signed in: a page
// asks the person whether to sign in on this device, a code goes to the app's address, and the app's web view, which
// alone has the verifier, exchanges it for a session.

// appAddress opens the phone apps. Any app can claim it, so what is sent there is of no use without the verifier.
const appAddress = "opentodoread://sso"

func (s *Server) oidcAppRoutes() {
	s.handle("POST /api/v1/oidc/confirm", public("the person confirms a phone app's sign-in in a browser that is not signed in").demoDenied(), s.oidcConfirm)
	s.handle("POST /api/v1/oidc/app", public("a phone app fetches the sign-in it started, before it has a session").demoDenied(), s.oidcApp)
}

// appOf is the phone app's part of the address a sign-in starts at; the zero App in a browser.
func appOf(q url.Values) (oidc.App, error) {
	a := oidc.App{Challenge: q.Get("app_challenge"), State: q.Get("app_state")}
	if a != (oidc.App{}) && !a.Valid() {
		return a, errUnclear
	}
	return a, nil
}

// toApp sends the browser back to the phone app, with its state.
func toApp(w http.ResponseWriter, r *http.Request, a oidc.App, q url.Values) error {
	q.Set("state", a.State)
	http.Redirect(w, r, appAddress+"?"+q.Encode(), http.StatusSeeOther)
	return nil
}

// ends says what a sign-in came to: to the phone app that started it, or on the page of the app in the browser.
func ends(w http.ResponseWriter, r *http.Request, v *visitor, a oidc.App, what string) error {
	if a != (oidc.App{}) {
		return toApp(w, r, a, url.Values{"error": {what}})
	}
	return goTo(w, r, v, what)
}

type confirmPage struct{ Lang, Title, Ask, Yes, No, Host, Who, Ticket string }

// confirm asks the person, in the browser, whether the app on this device may sign in. Without it another app could start
// a sign-in and, the provider still knowing the person, get it without a word.
func (s *Server) confirm(w http.ResponseWriter, r *http.Request, id *store.Identity, a oidc.App) error {
	p := confirmPage{Lang: "en", Title: "Sign in on this device", Ask: "Did you just press Sign in in the Read app? Only then, continue.", Yes: "Sign in", No: "Cancel"}
	if italian(r) {
		p = confirmPage{Lang: "it", Title: "Accedi su questo dispositivo", Ask: "Hai appena premuto Accedi nell’app Read? Solo in questo caso, continua.", Yes: "Accedi", No: "Annulla"}
	}
	p.Host, p.Who, p.Ticket = s.PublicURL.Host, id.Label, s.SSO.Hold(oidc.Handoff{Subject: id.Subject, App: a})
	var body bytes.Buffer
	if err := confirmTemplate.Execute(&body, p); err != nil {
		return err
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	// Only its own style, and a form whose answer opens the app: browsers hold where a form is sent on to form-action too.
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self' opentodoread:; frame-ancestors 'none'")
	// With no-referrer the browser would send the form with "Origin: null", which is refused.
	h.Set("Referrer-Policy", "same-origin")
	_, _ = w.Write(body.Bytes())
	return nil
}

func (s *Server) oidcConfirm(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return goTo(w, r, v, errSlowDown.Code)
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := r.ParseForm(); err != nil {
		return errUnclear
	}
	code, app, ok := s.SSO.Confirm(r.PostForm.Get("ticket"), r.PostForm.Get("answer") == "yes")
	switch {
	case !ok:
		return goTo(w, r, v, ssoStale)
	case code == "":
		return toApp(w, r, app, url.Values{}) // its state alone: nothing happened
	}
	return toApp(w, r, app, url.Values{"code": {code}})
}

func (s *Server) oidcApp(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if s.SSO == nil {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Code     string `json:"code"`
		Verifier string `json:"verifier"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	subject, ok := s.SSO.Redeem(in.Code, in.Verifier)
	if !ok {
		return errSSOStale
	}
	// The owner may have disconnected it meanwhile.
	if id, err := s.identity(r.Context()); err != nil {
		return err
	} else if id == nil || id.Subject != subject {
		return errSSOStale
	}
	if err := s.startSession(w, r, store.SessionLasts); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// The colours are those of the default theme, as on a shared page (sharedpage.go).
var confirmTemplate = template.Must(template.New("confirm").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<title>{{.Title}}</title>
<style>
:root { color-scheme: light dark; --ground: light-dark(#fff, #0f1522); --strong: light-dark(#0f172a, #f1f5f9);
  --text: light-dark(#334155, #cbd5e1); --muted: light-dark(#5b6779, #94a3b8); --accent: #047857; --line: light-dark(#cbd5e1, #334155) }
body { margin: 0; min-height: 100dvh; display: grid; place-items: center; background: var(--ground); color: var(--text); font: 1rem/1.5 system-ui, sans-serif }
main { box-sizing: border-box; width: 100%; max-width: 24rem; padding: 2rem 1.25rem; overflow-wrap: anywhere }
h1 { margin: 0 0 1rem; color: var(--strong); font-size: 1.375rem; line-height: 1.25 }
dl { margin: 0 0 1rem }
dt { color: var(--strong); font-weight: 600 }
dd { margin: 0; color: var(--muted) }
form { display: flex; flex-direction: row-reverse; gap: .75rem; margin-top: 1.5rem }
button { flex: 1; min-height: 2.75rem; border: 1px solid var(--line); border-radius: .5rem; background: none; color: var(--strong); font: inherit; font-weight: 500 }
button[value=yes] { border-color: var(--accent); background: var(--accent); color: #fff }
</style>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
<dl><dt>{{.Host}}</dt>{{if .Who}}<dd>{{.Who}}</dd>{{end}}</dl>
<p>{{.Ask}}</p>
<form method="post" action="/api/v1/oidc/confirm"><input type="hidden" name="ticket" value="{{.Ticket}}">
<button name="answer" value="yes">{{.Yes}}</button><button name="answer" value="no">{{.No}}</button></form>
</main>
</body>
</html>
`))
