// Package server answers the browsers and, later, the CLI, MCP clients and the API.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Config is what a Server needs.
type Config struct {
	// PublicURL is the address people open.
	PublicURL *url.URL
	// Demo says that this is the public demo: a banner, and what could be abused is off.
	Demo    bool
	Version string
	Store   *store.Store
	App     fs.FS
	Log     *slog.Logger
	// Now is the clock; nothing else here asks for the time.
	Now func() time.Time
}

// Server is the http.Handler of the app.
type Server struct {
	Config
	mux    *http.ServeMux
	routes []route
}

type route struct {
	pattern string
	policy  policy
}

// policy says who may call a route. The zero value is not a policy, so that one cannot be forgotten.
// Every route is signed in unless public names why it is not (OpenTodo's rule, internal/httpapi/policy.go there).
type policy struct{ kind, reason string }

var signedIn = policy{kind: "signed in"}

// public opens a route to anyone. The reason is for the reader.
func public(reason string) policy { return policy{"public", reason} }

type handler func(w http.ResponseWriter, r *http.Request) error

// maxBody is far more than any request of this version needs.
const maxBody = 64 << 10

// New makes the server.
func New(c Config) *Server {
	s := &Server{Config: c, mux: http.NewServeMux()}
	s.handle("GET /healthz", public("the container's health check"), s.health)
	s.handle("GET /api/v1/status", public("the app asks what this server is before anyone signs in"), s.status)
	s.handle("/api/", signedIn, func(http.ResponseWriter, *http.Request) error { return errNotFound })
	s.handle("/", public("the app's files hold no data"), s.app)
	return s
}

func (s *Server) handle(pattern string, p policy, h handler) {
	if p.kind == "" || (p.kind == "public" && p.reason == "") {
		panic("route without a policy: " + pattern)
	}
	s.routes = append(s.routes, route{pattern, p})
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		var err error
		if p.kind == signedIn.kind {
			err = errSignedOut // there are no accounts yet
		} else {
			err = h(w, r)
		}
		if err != nil {
			s.fail(w, r, err)
		}
	})
}

const policyCSP = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; manifest-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// ServeHTTP puts what every answer has in common around the routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", policyCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if s.secure() { // browsers ignore both over http
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		h.Set("Cache-Control", "no-store")
	}
	defer func() {
		if p := recover(); p != nil {
			if p == http.ErrAbortHandler {
				panic(p)
			}
			s.fail(w, r, errors.New("panic")) // the value may hold data
		}
	}()
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if r.Header.Get("Origin") != origin(s.PublicURL) {
			s.fail(w, r, errOrigin)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	}
	s.mux.ServeHTTP(w, r)
}

func origin(u *url.URL) string { return u.Scheme + "://" + u.Host }

func (s *Server) secure() bool { return s.PublicURL.Scheme == "https" }

// failure is an error for a person: a short code for the app and a plain sentence.
type failure struct {
	status        int
	Code, Message string
}

func (f *failure) Error() string { return f.Code }

var (
	errSignedOut = &failure{http.StatusUnauthorized, "signed_out", "Sign in first."}
	errNotFound  = &failure{http.StatusNotFound, "not_found", "There is no such thing here."}
	errOrigin    = &failure{http.StatusForbidden, "wrong_address", "Open the app at its own address, or set OTR_PUBLIC_URL to this one."}
	errTooLarge  = &failure{http.StatusRequestEntityTooLarge, "too_large", "That is too much at once."}
	errInternal  = &failure{http.StatusInternalServerError, "internal", "Something went wrong. Try again."}
	errDown      = &failure{http.StatusServiceUnavailable, "unavailable", "The server cannot read its data right now."}
)

// fail answers with a known failure, or logs any other error and says only that something went wrong.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var f *failure
	var large *http.MaxBytesError
	switch {
	case errors.As(err, &f):
	case errors.As(err, &large):
		f = errTooLarge
	case errors.Is(err, context.Canceled):
		return // nobody is listening
	default:
		f = errInternal
		s.Log.Error("request failed", "method", r.Method, "route", r.Pattern, "error", err)
	}
	s.answer(w, f.status, map[string]any{"error": map[string]string{"code": f.Code, "message": f.Message}})
}

func (s *Server) answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.Log.Debug("answer not sent", "error", err)
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	if err := s.Store.Ping(r.Context()); err != nil {
		s.Log.Error("health", "error", err)
		return errDown
	}
	s.answer(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (s *Server) status(w http.ResponseWriter, _ *http.Request) error {
	s.answer(w, http.StatusOK, map[string]any{"version": s.Version, "demo": s.Demo})
	return nil
}

// app serves the built files. Those in assets/ carry their content in their name and can be kept for ever.
func (s *Server) app(w http.ResponseWriter, r *http.Request) error {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return errNotFound
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	info, err := fs.Stat(s.App, name)
	if err != nil || info.IsDir() || strings.HasPrefix(path.Base(name), ".") {
		return errNotFound
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if name == "index.html" { // ServeFileFS would redirect index.html to the folder
		page, err := fs.ReadFile(s.App, name)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, err = w.Write(page)
		return err
	}
	http.ServeFileFS(w, r, s.App, name)
	return nil
}
