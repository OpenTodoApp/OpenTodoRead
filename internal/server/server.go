// Package server answers the browsers and, later, the CLI, MCP clients and the API.
package server

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/backup"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/oidc"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Config is what a Server needs.
type Config struct {
	// PublicURL is the address people open; nil takes the address each request came to.
	PublicURL *url.URL
	// Demo says that this is the public demo: a banner, and what could be abused is off.
	Demo    bool
	Version string
	// SetupCode lets the owner make their account; it is in the log.
	SetupCode string
	Store     *store.Store
	Fetcher   *fetch.Fetcher
	Client    *outbound.Client
	// Backups makes and lists the archives of the data folder; nil keeps none (the demo, or OTR_BACKUPS=0).
	Backups *backup.Backups
	// Storage says that the originals of files go to storage of the owner's (store.KeepOriginalsIn).
	Storage bool
	// MailTLS overrides the TLS settings of mail servers (tests); nil verifies them against the system roots.
	MailTLS *tls.Config
	// ModelHTTP reaches the AI provider the owner configured (outbound.ForModel).
	ModelHTTP *http.Client
	// SoundHTTP reaches the services that write what is said and speak (outbound.ForSound).
	SoundHTTP *http.Client
	Signer    content.Signer
	App       fs.FS
	Log       *slog.Logger
	// Observe counts and times the server's work; one is made when it is nil.
	Observe *observe.Observer
	// SSO is the owner's OpenID Connect provider; nil without one. It needs PublicURL, where the provider sends people back.
	SSO *oidc.Provider
	// MetricsToken, when set, reads /metrics and nothing else.
	MetricsToken string
	// Program is the server's own executable, which reads each PDF in a process apart; empty reads them in this one (tests).
	Program string
	// Now is the clock; nothing else here asks for the time.
	Now func() time.Time
}

// Server is the http.Handler of the app.
type Server struct {
	Config
	mux    *http.ServeMux
	routes []route
	limit  limiter
	// aiLimit counts uses of the AI, which are paid for.
	aiLimit  limiter
	webLimit limiter // searches of the web, each of which opens many sites
	webDay   limiter // the searches of the watchers in a day
	// webWake has the watchers of the web look at once (webwatch.go).
	webWake chan struct{}
	// webNow are the ids of the watchers looking there now.
	webNow sync.Map
	// feedLimit counts who asks for the shared feeds (share.go).
	feedLimit limiter
	// nameWake starts a reading for names now (atlas.go).
	nameWake chan struct{}
	// tagWake starts a pass of the tagger now, rather than at its next turn.
	tagWake chan struct{}
	// vecWake starts a pass of the vectorizer now; vecs are the vectors of the last days.
	vecWake chan struct{}
	// sky is the map of the galaxy; skyWake has it drawn (galaxy.go).
	sky     sky
	skyWake chan struct{}
	vecs    vectors
	// soundSizes are the sizes of the episodes whose hosts do not say them, by address (audio_part.go).
	soundSizes sync.Map
	// undos are the last changes of many articles, until they are taken back (bulk.go).
	undos undos
	// images are the images the image route fetched, kept on disk.
	images *imageCache
	// documents is held while a file is read.
	documents sync.Mutex
	// translating is held while an article is translated.
	translating sync.Mutex
	// answersIn is within how long a request that prefers so is answered, and minute the minute the wait for the model is
	// counted in; tests shorten both.
	answersIn, minute time.Duration
	// patient are the requests answered apart from their connection (patient.go).
	patient patientWorks
	// kept are the vectors of everything kept, to search the memory by meaning.
	kept keptVectors
	// graphSaved is when the article index's graphs were last saved or loaded, in seconds.
	graphSaved atomic.Int64
	// otdWake starts a pass of the OpenTodo linker now; otdMu keeps two passes from sending the same article.
	otdWake chan struct{}
	otdMu   sync.Mutex
	// servicesWake sends what waits to the other services now; servicesMu lets one pass, or one change of them, at a time.
	servicesWake chan struct{}
	servicesMu   sync.Mutex
	notionAPI    string     // where a test's Notion answers; empty for Notion's own
	appsMu       sync.Mutex // one at a time says where Read is to OpenTodo, or leaves its list
	// mailMu keeps two passes from reading the same mailbox at once.
	mailMu sync.Mutex
	// backupMu keeps the daily backup and one asked for from running together.
	backupMu sync.Mutex
	// pageWake starts reading waiting article pages now; pageBusy are the articles whose page is being read.
	pageWake chan struct{}
	pageMu   sync.Mutex
	pageBusy map[int64]chan struct{}
	// covers is held while a cover is drawn again (covers.go).
	covers sync.Mutex
	// writing is the episode whose words are being written, or the last one (writing.go).
	writing soundWork[writtenSoFar]
	// speaking is the article whose sound is being made, or the last one (speaking.go).
	speaking   soundWork[saidSoFar]
	soundFiles sync.Mutex // over the folder of the sounds and what the store says is in it
	// waitingWake starts reading the pages of saved links now; importMu lets one file in at a time.
	waitingWake chan struct{}
	importMu    sync.Mutex
	// refusing is held while a site is added to those not to propose (discover.go).
	refusing sync.Mutex
	// uploads are the files being sent in parts (uploads.go).
	uploads uploads
	// boxes are the sandboxes of the demo's visitors (demo.go).
	boxes sandboxes
	// tried is the last request tried for the five and what the AI chose by it (try.go).
	tried lastTried
	// typing tells a search that goes on as the person types from a new one (stats.go).
	typing typing
	// openAPIAnonymous and openAPISigned are the API description as served, built at the first request.
	openAPIAnonymous, openAPISigned openAPIServed
}

type route struct {
	pattern string
	policy  policy
}

// policy says who may call a route. The zero value is not a policy, so that one cannot be forgotten.
// Every route is signed in unless public names why it is not (OpenTodo's rule, internal/httpapi/policy.go there).
type policy struct {
	kind, reason string
	// notInDemo closes the route on the public demo; humans closes it to tokens.
	notInDemo, humans bool
	// secret is a token of its own that also opens the route, and only that.
	secret string
}

var signedIn = policy{kind: "signed in"}

// rssApp opens a route to other RSS apps, with an app password and nothing else: neither the app's cookie nor a token.
var rssApp = policy{kind: "app password"}

// demoDenied closes a route on the public demo, where it could be abused.
func (p policy) demoDenied() policy { p.notInDemo = true; return p }

// humansOnly closes a route to tokens: the account, keys and tokens are changed in the app, by a person.
func (p policy) humansOnly() policy { p.humans = true; return p }

// orSecret also opens a route to whoever sends this bearer token; an empty one opens it to no one else.
func (p policy) orSecret(token string) policy { p.secret = token; return p }

// public opens a route to anyone. The reason is for the reader.
func public(reason string) policy { return policy{kind: "public", reason: reason} }

// visitor is who asks; nil on a public route without a sign-in.
type visitor struct {
	session []byte
	// token says that a token signed the request in: a script, the CLI or an agent, not the app.
	token bool
}

type handler func(w http.ResponseWriter, r *http.Request, v *visitor) error

// maxBody is far more than any request needs, but an OPML file.
const (
	maxBody = 64 << 10
	maxOPML = 2 << 20
)

// New makes the server.
func New(c Config) *Server {
	if c.Observe == nil {
		c.Observe = observe.New(c.Now, nil)
	}
	s := &Server{Config: c, mux: http.NewServeMux(), answersIn: answersIn, minute: time.Minute, limit: limiter{every: time.Minute, most: 10},
		aiLimit: limiter{every: time.Minute, most: 20}, webLimit: limiter{every: time.Minute, most: 6}, webDay: limiter{every: 24 * time.Hour, most: webMostDay}, feedLimit: limiter{every: time.Minute, most: 60}, tagWake: make(chan struct{}, 1), nameWake: make(chan struct{}, 1),
		vecWake: make(chan struct{}, 1), skyWake: make(chan struct{}, 1), otdWake: make(chan struct{}, 1), servicesWake: make(chan struct{}, 1), webWake: make(chan struct{}, 1),
		pageWake: make(chan struct{}, 1), waitingWake: make(chan struct{}, 1), pageBusy: map[int64]chan struct{}{}, writing: newSoundWork[writtenSoFar](), speaking: newSoundWork[saidSoFar]()}
	if c.Store != nil {
		s.images = newImageCache(c.Store.Dir(), imageCacheMax)
	}
	s.handle("GET /healthz", public("the container's health check"), s.health)
	s.observeRoutes()
	s.handle("GET /api/v1/status", public("the app asks what this server is and who is signed in before anything else"), s.status)
	s.handle("GET /api/v1/openapi.json", public("the API's description: it describes routes, not anyone's data"), s.openAPI)
	s.handle("/api/", signedIn, func(http.ResponseWriter, *http.Request, *visitor) error { return errNotFound })
	s.handle("/", public("the app's files hold no data"), s.app)
	s.accountRoutes()
	s.oidcRoutes()
	s.profileRoutes()
	s.sourceRoutes()
	s.itemRoutes()
	s.pageRoutes()
	s.saveRoutes()
	s.documentRoutes()
	s.passageRoutes()
	s.writingRoutes()
	s.speakingRoutes()
	s.offlineRoutes()
	s.collectRoutes()
	s.shapeRoutes()
	s.looseRoutes()
	s.shareRoutes()
	s.aiRoutes()
	s.searchModelRoutes()
	s.editionRoutes()
	s.watcherRoutes()
	s.pushRoutes()
	s.muteRoutes()
	s.memoryRoutes()
	s.exportRoutes()
	s.sharedPageRoutes()
	s.importRoutes()
	s.askRoutes()
	s.todayRoutes()
	s.frontRoutes()
	s.tableRoutes()
	s.widgetRoutes()
	s.correctRoutes()
	s.orderRoutes()
	s.backRoutes()
	s.exploreRoutes()
	s.discoverRoutes()
	s.queueRoutes()
	s.sittingRoutes()
	s.howRoutes()
	s.appearanceRoutes()
	s.opentodoRoutes()
	s.serviceRoutes()
	s.mailRoutes()
	s.careRoutes()
	s.backupRoutes()
	s.statsRoutes()
	s.galaxyRoutes()
	s.atlasRoutes()
	s.mcpRoutes()
	s.appRoutes()
	return s
}

func (s *Server) handle(pattern string, p policy, h handler) {
	if p.kind == "" || (p.kind == "public" && p.reason == "") {
		panic("route without a policy: " + pattern)
	}
	s.routes = append(s.routes, route{pattern, p})
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if p.secret != "" && sentToken(r, p.secret) {
			if err := h(w, r, nil); err != nil {
				s.fail(w, r, err)
			}
			return
		}
		who := s.visitor
		switch p.kind {
		case rssApp.kind:
			who = s.appVisitor
		case widgetKey.kind:
			who = s.widgetVisitor
		}
		v, err := who(r)
		switch {
		case err != nil:
		case p.notInDemo && s.Demo:
			err = errDemo
		case v == nil && p.kind != "public":
			err = errSignedOut
		case p.humans && v != nil && v.token:
			err = errHumans
		}
		if err == nil {
			err = h(w, r, v)
		}
		if err != nil {
			s.fail(w, r, err)
		}
	})
}

// policyCSP lets the app load only what is its own, and the player of a video once the person presses play.
const policyCSP = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self' data:; media-src 'self' blob:; " +
	"connect-src 'self'; frame-src https://www.youtube-nocookie.com; manifest-src 'self'; worker-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// ServeHTTP puts what every answer has in common around the routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Demo { // sample articles are nothing to find in a search engine
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}
	if s.visitorServes(w, r) {
		return
	}
	r = withoutAppBase(r)
	w, r, done := s.watch(w, r)
	defer done()
	h := w.Header()
	h.Set("Content-Security-Policy", policyCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	if s.secure(r) { // browsers ignore both over http
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
	if strings.HasPrefix(r.URL.Path, "/api/") || forApps(r) {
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
		// A browser sends the cookie by itself, so a change must come from this app's page. A token is sent only by
		// the program that holds it, and a request with one ignores the cookie (visitor), so it needs no Origin.
		// Nor does what other RSS apps call, which never looks at the cookie (rssApp).
		_, bearer := bearerToken(r)
		if !bearer && r.URL.Path == "/mcp" {
			// Only a token signs in there. Clients ask once without one, to learn how to: a 401 says so, and the cookie
			// is not looked at.
			s.fail(w, r, errNoToken)
			return
		}
		if !bearer && !forApps(r) && !s.ownOrigin(r) {
			s.fail(w, r, errOrigin)
			return
		}
		limit := int64(maxBody)
		switch {
		case r.URL.Path == "/api/v1/me/picture":
			limit = maxPicture
		case r.URL.Path == "/api/v1/saved":
			limit = maxSaved
		case r.URL.Path == "/api/v1/files":
			limit = maxDocument
		case r.URL.Path == "/api/v1/opml", r.URL.Path == "/api/v1/sources/look", r.URL.Path == "/api/v1/sources/many":
			limit = maxOPML
		case r.URL.Path == partsPath:
			limit = maxPart
		case strings.HasPrefix(r.URL.Path, "/api/v1/memory/import"):
			limit = maxImport
		case strings.HasPrefix(r.URL.Path, "/api/v1/tables/"):
			limit = maxTableBody
		case strings.HasPrefix(r.URL.Path, appAPI):
			limit = maxAppBody
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	s.mux.ServeHTTP(w, r)
}

func origin(u *url.URL) string { return u.Scheme + "://" + u.Host }

// ownOrigin says whether a request comes from this app's own page: one at the public address or, when none is set, one
// at the very host the request was sent to, so that a home server works at its IP address, its name and its domain.
func (s *Server) ownOrigin(r *http.Request) bool {
	from := r.Header.Get("Origin")
	if s.PublicURL != nil {
		return from == origin(s.PublicURL)
	}
	return r.Host != "" && (strings.EqualFold(from, "http://"+r.Host) || strings.EqualFold(from, "https://"+r.Host))
}

// secure says whether people reach the app over https: as the public address says or, when none is set, as the proxy on
// a private network in front of the server does.
func (s *Server) secure(r *http.Request) bool {
	if s.PublicURL != nil {
		return s.PublicURL.Scheme == "https"
	}
	return fromPrivate(r) && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// address is where links from elsewhere point, without a "/" at the end: the public address or, when none is set, the
// one the owner last signed in at.
func (s *Server) address(ctx context.Context) string {
	if s.PublicURL != nil {
		return origin(s.PublicURL)
	}
	if at, err := s.Store.Setting(ctx, "address"); err == nil {
		return string(at)
	}
	return "http://localhost:8080"
}

// failure is an error for a person: a short code for the app and a plain sentence.
type failure struct {
	status        int
	Code, Message string
}

func (f *failure) Error() string { return f.Code }

// failureAt is a failure about an address that may not be the one asked for, or about a network: the answer says which.
type failureAt struct {
	*failure
	url     string
	network string
}

func (f *failureAt) Unwrap() error { return f.failure }

var (
	errSignedOut = &failure{http.StatusUnauthorized, "signed_out", "Sign in first."}
	errDemo      = &failure{http.StatusForbidden, "demo", "This is switched off on the public demo."}
	errUnclear   = &failure{http.StatusBadRequest, "unclear", "The request could not be read."}
	errSlowDown  = &failure{http.StatusTooManyRequests, "slow_down", "Too many attempts. Wait a minute."}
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
	said := map[string]string{"code": f.Code, "message": f.Message}
	if at := (*failureAt)(nil); errors.As(err, &at) {
		if at.url != "" {
			said["url"] = at.url
		}
		if at.network != "" {
			said["network"] = at.network
		}
	}
	s.answer(w, f.status, map[string]any{"error": said})
}

func (s *Server) answer(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.Log.Debug("answer not sent", "error", err)
	}
}

// read decodes the request's body into what, refusing fields it does not know.
func read(r *http.Request, what any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	err := d.Decode(what)
	var large *http.MaxBytesError
	if err != nil && !errors.As(err, &large) {
		return errUnclear
	}
	return err
}

func (s *Server) health(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.Ping(r.Context()); err != nil {
		s.Log.Error("health", "error", err)
		return errDown
	}
	s.answer(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// app serves the built files. Those in assets/ carry their content in their name and can be kept for ever.
func (s *Server) app(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return errNotFound
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	// The app's own addresses (the reader, the sources page, the galaxy, Explore, the podcasts, the library, the collections, what is to be filed, the front pages, the time one has, the memory, the settings and their sections) are its page.
	// /share is where the phone's share menu sends a page (the manifest's share target); /theme is where a theme link opens.
	switch top, _, below := strings.Cut(name, "/"); {
	case name == "", name == "sources", name == "statistics", name == "share", name == "settings", name == "library", name == "galaxy", name == "atlas", name == "tables", name == "collections", name == "tidy", name == "time", name == "explore", name == "podcasts", name == "memory", name == "theme",
		name == "listen", // where the podcasts were
		below && (top == "settings" || top == "podcasts" || top == "fronts" || top == "tables" || top == "atlas"):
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
