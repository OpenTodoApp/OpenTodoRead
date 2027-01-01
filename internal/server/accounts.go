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

func (s *Server) accountRoutes() {
	s.handle("POST /api/v1/setup", public("the account is made before anyone can sign in; it needs the code in the log").demoDenied(), s.setup)
	s.handle("POST /api/v1/signin", public("signing in").demoDenied(), s.signIn)
	s.handle("POST /api/v1/signout", signedIn.humansOnly(), s.signOut)
	s.handle("POST /api/v1/password", signedIn.demoDenied().humansOnly(), s.password)
	s.handle("GET /api/v1/tokens", signedIn.humansOnly(), s.tokens)
	s.handle("POST /api/v1/tokens", signedIn.demoDenied().humansOnly(), s.addToken)
	s.handle("DELETE /api/v1/tokens/{id}", signedIn.humansOnly(), s.deleteToken)
	s.handle("POST /api/v1/demo", public("a visitor of the public demo gets a sandbox of their own"), s.demo)
}

func (s *Server) cookieName(r *http.Request) string {
	if s.secure(r) {
		return "__Host-read" // the browser takes it only over https and for this host alone
	}
	return "read"
}

func (s *Server) setCookie(w http.ResponseWriter, r *http.Request, secret string, lasts time.Duration) {
	// #nosec G124 -- Secure whenever the app is reached over https; a browser would drop such a cookie over http
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(r), Value: secret, Path: "/", MaxAge: int(lasts / time.Second),
		HttpOnly: true, Secure: s.secure(r), SameSite: http.SameSiteLaxMode})
}

func (s *Server) visitor(r *http.Request) (*visitor, error) {
	if secret, ok := bearerToken(r); ok {
		err := s.Store.UseToken(r.Context(), secret, s.Now())
		if errors.Is(err, store.ErrNotFound) {
			return nil, errToken
		}
		if err != nil {
			return nil, err
		}
		return &visitor{token: true}, nil
	}
	c, err := r.Cookie(s.cookieName(r))
	if err != nil {
		return nil, nil
	}
	h, err := s.Store.Session(r.Context(), c.Value, s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &visitor{session: h}, nil
}

type person struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Face  *face  `json:"face,omitempty"`
	Demo  bool   `json:"demo,omitempty"`
	// SSO is their provider, when the server has one.
	SSO *sso `json:"sso,omitempty"`
}

func (s *Server) personOf(ctx context.Context, o *store.Owner) (person, error) {
	f, err := s.face(ctx)
	if err != nil {
		return person{}, err
	}
	p, err := s.ssoOf(ctx)
	return person{Email: o.Email, Name: o.Name, Face: f, Demo: s.Demo, SSO: p}, err
}

func (s *Server) status(w http.ResponseWriter, r *http.Request, v *visitor) error {
	has, err := s.Store.HasOwner(r.Context())
	if err != nil {
		return err
	}
	body := map[string]any{"version": s.Version, "demo": s.Demo, "setup": !has && !s.Demo}
	if v != nil {
		owner, err := s.Store.Owner(r.Context())
		if err != nil {
			return err
		}
		if body["me"], err = s.personOf(r.Context(), owner); err != nil {
			return err
		}
		_, ready, err := s.loadAI(r.Context())
		if err != nil {
			return err
		}
		body["ai"] = ready
	} else if p, err := s.ssoOf(r.Context()); err != nil {
		return err
	} else if p != nil && p.Connected { // who it is connected to is not for whoever asks
		body["sso"] = map[string]any{"name": p.Name, "only": p.Only}
	}
	s.answer(w, http.StatusOK, body)
	return nil
}

var (
	errSetupCode = &failure{http.StatusForbidden, "wrong_code", "That is not the code in the server's log."}
	errSetUp     = &failure{http.StatusConflict, "set_up", "This server already has an owner. Sign in."}
	errSignIn    = &failure{http.StatusUnauthorized, "wrong_sign_in", "The email address or the password is wrong."}
	errEmail     = &failure{http.StatusBadRequest, "email", "Write an email address, such as ada@example.com."}
	errName      = &failure{http.StatusBadRequest, "name", "Write a name of 1 to 60 characters."}
	errPassword  = &failure{http.StatusBadRequest, "password", "Choose a password of at least 10 characters."}
)

type account struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// emailFits trims an email address and says whether it is one.
func emailFits(email string) (string, bool) {
	email = strings.TrimSpace(email)
	m, err := mail.ParseAddress(email)
	return email, err == nil && m.Address == email && len(email) <= 254
}

// nameFits trims a person's name and says whether it has 1 to 60 characters.
func nameFits(name string) (string, bool) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	return name, n >= 1 && n <= 60
}

func (a *account) check() error {
	var ok bool
	if a.Email, ok = emailFits(a.Email); !ok {
		return errEmail
	}
	if a.Name, ok = nameFits(a.Name); !ok {
		return errName
	}
	if !PasswordFits(a.Password) {
		return errPassword
	}
	return nil
}

func (s *Server) signedInAs(w http.ResponseWriter, r *http.Request, o *store.Owner, lasts time.Duration) error {
	me, err := s.personOf(r.Context(), o)
	if err != nil {
		return err
	}
	if err := s.startSession(w, r, lasts); err != nil {
		return err
	}
	if s.PublicURL == nil {
		if err := s.Store.SetSetting(r.Context(), "address", []byte(r.Header.Get("Origin"))); err != nil {
			return err
		}
	}
	s.answer(w, http.StatusOK, map[string]any{"me": me})
	return nil
}

// startSession signs this browser in.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, lasts time.Duration) error {
	secret, err := s.Store.StartSession(r.Context(), device(r), s.Now())
	if err != nil {
		return err
	}
	s.setCookie(w, r, secret, lasts)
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
	owner, err := s.Store.SetOwner(r.Context(), in.Email, in.Name, in.Password, s.Now())
	if errors.Is(err, store.ErrTaken) {
		return errSetUp
	}
	if err != nil {
		return err
	}
	s.Log.Info("the owner's account was made", "email", owner.Email)
	return s.signedInAs(w, r, owner, store.SessionLasts)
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
	if refused, err := s.passwordRefused(r.Context()); err != nil {
		return err
	} else if refused {
		return errSSOOnly
	}
	owner, err := s.Store.SignIn(r.Context(), in.Email, in.Password)
	if errors.Is(err, store.ErrNotFound) {
		return errSignIn
	}
	if err != nil {
		return err
	}
	return s.signedInAs(w, r, owner, store.SessionLasts)
}

func (s *Server) signOut(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.EndSession(r.Context(), v.session); err != nil {
		return err
	}
	s.setCookie(w, r, "", -time.Second)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// PasswordFits says whether a password is long enough to choose, and not too long to check.
func PasswordFits(password string) bool {
	return utf8.RuneCountInString(password) >= 10 && len(password) <= 1024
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
	ok, err := s.Store.PasswordIs(r.Context(), in.Old)
	if err != nil {
		return err
	}
	if !ok {
		return errSignIn
	}
	if !PasswordFits(in.New) {
		return errPassword
	}
	if err := s.Store.SetPassword(r.Context(), in.New, v.session); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Run does the server's work in the background until ctx ends: removing what expired, and the workers. It returns once
// every worker has, so that the store can be closed after it.
func (s *Server) Run(ctx context.Context) {
	var workers sync.WaitGroup
	defer workers.Wait()
	s.observeSelf()
	defer s.closeSandboxes()
	for _, work := range []func(context.Context){s.tagger, s.namer, s.vectorizer, s.mapper, s.notifier, s.webWatcher, s.linker, s.sender, s.mailReader, s.pageReader, s.waitingReader, s.transcriber, s.speaker, s.backupper, s.originalsMover, s.archiver} {
		workers.Go(func() { work(ctx) })
	}
	if s.Storage {
		workers.Go(func() { s.originalsSender(ctx) })
	}
	tick := time.NewTicker(sweepEvery)
	defer tick.Stop()
	for {
		s.uploads.sweep(s.Now())
		if err := s.Observe.Run(ctx, jobSweep, func(ctx context.Context) error {
			return errors.Join(s.Store.RemoveExpired(ctx, s.Now()), s.Store.NoteSize(ctx, s.Now()), s.Store.SweepOriginals(ctx, s.Now()))
		}); err != nil && ctx.Err() == nil {
			s.Log.Error("removing what expired", "error", err)
		}
		s.expireSandboxes()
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
	errNoToken   = &failure{http.StatusUnauthorized, "no_token", "Send a token, made in Settings › Connected apps, as Authorization: Bearer."}
	errTokenName = &failure{http.StatusBadRequest, "token_name", "Name the token, in up to 60 characters, such as “laptop CLI”."}
)

// bearerToken is the token of an Authorization header, if there is one.
func bearerToken(r *http.Request) (string, bool) {
	secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return strings.TrimSpace(secret), ok
}

func (s *Server) tokens(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, err := s.Store.Tokens(r.Context())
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
		// App asks for the password of another RSS app instead of a token.
		App bool `json:"app"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 60 {
		return errTokenName
	}
	add := s.Store.AddToken
	if in.App {
		add = s.Store.AddAppPassword
	}
	t, secret, err := add(r.Context(), in.Name, s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"token": t, "secret": secret})
	return nil
}

func (s *Server) deleteToken(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.DeleteToken(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
