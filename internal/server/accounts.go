package server

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// demoLasts is how long a demo visitor's sandbox lives.
const demoLasts = 24 * time.Hour

// inviteLasts is how long an invite link works.
const inviteLasts = 7 * 24 * time.Hour

func (s *Server) accountRoutes() {
	s.handle("POST /api/v1/setup", public("the first account is made before anyone can sign in; it needs the code in the log").demoDenied(), s.setup)
	s.handle("POST /api/v1/signin", public("signing in").demoDenied(), s.signIn)
	s.handle("POST /api/v1/signout", signedIn.humansOnly(), s.signOut)
	s.handle("POST /api/v1/password", signedIn.demoDenied().humansOnly(), s.password)
	s.handle("GET /api/v1/invites/{secret}", public("the join page checks its link before asking for a name").demoDenied(), s.checkInvite)
	s.handle("POST /api/v1/join", public("an invited person makes an account; it needs the link").demoDenied(), s.join)
	s.handle("POST /api/v1/invites", ownerOnly.demoDenied().humansOnly(), s.invite)
	s.handle("GET /api/v1/people", ownerOnly.humansOnly(), s.people)
	s.handle("DELETE /api/v1/people/{id}", ownerOnly.demoDenied().humansOnly(), s.removePerson)
	s.handle("GET /api/v1/tokens", signedIn.humansOnly(), s.tokens)
	s.handle("POST /api/v1/tokens", signedIn.demoDenied().humansOnly(), s.addToken)
	s.handle("DELETE /api/v1/tokens/{id}", signedIn.humansOnly(), s.deleteToken)
	s.handle("POST /api/v1/demo", public("a visitor of the public demo gets a sandbox of their own"), s.demo)
}

func (s *Server) cookieName() string {
	if s.secure() {
		return "__Host-read" // the browser takes it only over https and for this host alone
	}
	return "read"
}

func (s *Server) setCookie(w http.ResponseWriter, secret string, lasts time.Duration) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(), Value: secret, Path: "/", MaxAge: int(lasts / time.Second),
		HttpOnly: true, Secure: s.secure(), SameSite: http.SameSiteLaxMode})
}

func (s *Server) visitor(r *http.Request) (*visitor, error) {
	if secret, ok := bearerToken(r); ok {
		u, err := s.Store.TokenUser(r.Context(), secret, s.Now())
		if errors.Is(err, store.ErrNotFound) {
			return nil, errToken
		}
		if err != nil {
			return nil, err
		}
		if !u.DemoUntil.IsZero() && s.Now().After(u.DemoUntil) {
			return nil, errToken
		}
		return &visitor{user: u, token: true}, nil
	}
	c, err := r.Cookie(s.cookieName())
	if err != nil {
		return nil, nil
	}
	u, h, err := s.Store.Session(r.Context(), c.Value, s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &visitor{user: u, session: h}, nil
}

type person struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
	Demo  bool   `json:"demo,omitempty"`
}

func personOf(u *store.User) person {
	return person{ID: u.ID, Email: u.Email, Name: u.Name, Role: u.Role, Demo: !u.DemoUntil.IsZero()}
}

func (s *Server) status(w http.ResponseWriter, r *http.Request, v *visitor) error {
	has, err := s.Store.HasUsers(r.Context())
	if err != nil {
		return err
	}
	body := map[string]any{"version": s.Version, "demo": s.Demo, "setup": !has && !s.Demo}
	if v != nil {
		body["me"] = personOf(v.user)
		_, ready, err := s.loadAI(r.Context())
		if err != nil {
			return err
		}
		body["ai"] = ready
	}
	s.answer(w, http.StatusOK, body)
	return nil
}

var (
	errSetupCode = &failure{http.StatusForbidden, "wrong_code", "That is not the code in the server's log."}
	errSetUp     = &failure{http.StatusConflict, "set_up", "This server already has an owner. Sign in."}
	errSignIn    = &failure{http.StatusUnauthorized, "wrong_sign_in", "The email address or the password is wrong."}
	errInvite    = &failure{http.StatusNotFound, "invite_gone", "This link has been used or has expired. Ask for a new one."}
	errTaken     = &failure{http.StatusConflict, "email_taken", "Someone already signs in with this email address."}
	errEmail     = &failure{http.StatusBadRequest, "email", "Write an email address, such as ada@example.com."}
	errName      = &failure{http.StatusBadRequest, "name", "Write a name of 1 to 60 characters."}
	errPassword  = &failure{http.StatusBadRequest, "password", "Choose a password of at least 10 characters."}
)

type account struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (a *account) check() error {
	a.Email, a.Name = strings.TrimSpace(a.Email), strings.TrimSpace(a.Name)
	if m, err := mail.ParseAddress(a.Email); err != nil || m.Address != a.Email || len(a.Email) > 254 {
		return errEmail
	}
	if n := utf8.RuneCountInString(a.Name); n < 1 || n > 60 {
		return errName
	}
	if n := utf8.RuneCountInString(a.Password); n < 10 || len(a.Password) > 1024 {
		return errPassword
	}
	return nil
}

func (s *Server) signedInAs(w http.ResponseWriter, r *http.Request, u *store.User, lasts time.Duration) error {
	secret, err := s.Store.StartSession(r.Context(), u.ID, device(r), s.Now())
	if err != nil {
		return err
	}
	s.setCookie(w, secret, lasts)
	s.answer(w, http.StatusOK, map[string]any{"me": personOf(u)})
	return nil
}

// device names a browser in the list of sign-ins, roughly.
func device(r *http.Request) string {
	ua := r.UserAgent()
	for _, name := range []string{"iPhone", "iPad", "Android", "Mac", "Windows", "Linux"} {
		if strings.Contains(ua, name) {
			return name
		}
	}
	return "Browser"
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		account
		Code string `json:"code"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if !sameCode(in.Code, s.SetupCode) {
		return errSetupCode
	}
	if err := in.check(); err != nil {
		return err
	}
	u, err := s.Store.SetupOwner(r.Context(), in.Email, in.Name, in.Password, s.Now())
	if errors.Is(err, store.ErrTaken) {
		return errSetUp
	}
	if err != nil {
		return err
	}
	s.Log.Info("the owner's account was made", "email", u.Email)
	return s.signedInAs(w, r, u, store.SessionLasts)
}

// sameCode compares setup codes, ignoring case, spaces and dashes.
func sameCode(given, want string) bool {
	norm := func(c string) string {
		return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(c))
	}
	return want != "" && norm(given) == norm(want)
}

func (s *Server) signIn(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	u, err := s.Store.SignIn(r.Context(), in.Email, in.Password)
	if errors.Is(err, store.ErrNotFound) {
		return errSignIn
	}
	if err != nil {
		return err
	}
	return s.signedInAs(w, r, u, store.SessionLasts)
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.EndSession(r.Context(), v.session); err != nil {
		return err
	}
	s.setCookie(w, "", -time.Second)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) password(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		Old string `json:"old"`
		New string `json:"new"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	ok, err := s.Store.CheckUserPassword(r.Context(), v.user.ID, in.Old)
	if err != nil {
		return err
	}
	if !ok {
		return errSignIn
	}
	if n := utf8.RuneCountInString(in.New); n < 10 || len(in.New) > 1024 {
		return errPassword
	}
	if err := s.Store.SetPassword(r.Context(), v.user.ID, in.New, v.session); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) invite(w http.ResponseWriter, r *http.Request, v *visitor) error {
	until := s.Now().Add(inviteLasts)
	secret, err := s.Store.CreateInvite(r.Context(), v.user.ID, s.Now(), until)
	if err != nil {
		return err
	}
	// The secret is after the #, so that no server or link preview on the way sees it.
	s.answer(w, http.StatusCreated, map[string]any{"link": origin(s.PublicURL) + "/#/join/" + secret, "until": until.UTC().Format(time.RFC3339)})
	return nil
}

func (s *Server) checkInvite(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	if err := s.Store.Invite(r.Context(), r.PathValue("secret"), s.Now()); errors.Is(err, store.ErrNotFound) {
		return errInvite
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) join(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	var in struct {
		account
		Invite string `json:"invite"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := in.check(); err != nil {
		return err
	}
	u, err := s.Store.Join(r.Context(), in.Invite, in.Email, in.Name, in.Password, s.Now())
	switch {
	case errors.Is(err, store.ErrNotFound):
		return errInvite
	case errors.Is(err, store.ErrTaken):
		return errTaken
	case err != nil:
		return err
	}
	return s.signedInAs(w, r, u, store.SessionLasts)
}

func (s *Server) people(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	users, err := s.Store.Users(r.Context())
	if err != nil {
		return err
	}
	list := make([]person, 0, len(users))
	for i := range users {
		list = append(list, personOf(&users[i]))
	}
	s.answer(w, http.StatusOK, map[string]any{"people": list})
	return nil
}

func (s *Server) removePerson(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.DeleteUser(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// demo gives a visitor of the public demo a sandbox: an account without a password, following the demo's sources.
func (s *Server) demo(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.Demo {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return err
	}
	now := s.Now()
	id := store.NewID()[:10]
	u, err := s.Store.CreateUser(r.Context(), "visitor-"+id+"@demo.invalid", "Visitor", "", "member", now, now.Add(demoLasts))
	if err != nil {
		return err
	}
	for _, src := range DemoSources {
		if _, err := s.Store.Subscribe(r.Context(), u.ID, src.URL, src.Title, src.SiteURL, src.Folder, now); err != nil {
			return err
		}
	}
	return s.signedInAs(w, r, u, demoLasts)
}

// Run does the server's work in the background until ctx ends: removing what expired, and the workers. It returns once
// every worker has, so that the store can be closed after it.
func (s *Server) Run(ctx context.Context) {
	var workers sync.WaitGroup
	defer workers.Wait()
	s.expectJobs()
	for _, work := range []func(context.Context){s.tagger, s.vectorizer, s.notifier, s.linker, s.mailReader, s.backupper} {
		workers.Go(func() { work(ctx) })
	}
	tick := time.NewTicker(sweepEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobSweep, func(ctx context.Context) error { return s.Store.RemoveExpired(ctx, s.Now()) }); err != nil && ctx.Err() == nil {
			s.Log.Error("removing what expired", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

var (
	errToken     = &failure{http.StatusUnauthorized, "token", "This token is not valid any more. Make a new one in Settings."}
	errHumans    = &failure{http.StatusForbidden, "humans_only", "This is done in the app, not with a token."}
	errTokenName = &failure{http.StatusBadRequest, "token_name", "Name the token, in up to 60 characters, such as “laptop CLI”."}
)

// bearerToken is the token of an Authorization header, if there is one.
func bearerToken(r *http.Request) (string, bool) {
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return strings.TrimSpace(secret), ok
}

func (s *Server) tokens(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Tokens(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	if list == nil {
		list = []store.Token{}
	}
	s.answer(w, http.StatusOK, map[string]any{"tokens": list})
	return nil
}

func (s *Server) addToken(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 60 {
		return errTokenName
	}
	t, secret, err := s.Store.AddToken(r.Context(), v.user.ID, in.Name, s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"token": t, "secret": secret})
	return nil
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.DeleteToken(r.Context(), v.user.ID, r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
