package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/discover"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Finding new sites on the web (OpenSpec: sources, "New sites from the web"), with the search engine and the key of the
// owner. Each search is one the person, or an agent for them, asks for; only a watcher told to look on the web searches by
// itself (webwatch.go).
func (s *Server) discoverRoutes() {
	s.handle("POST /api/v1/discover", signedIn.demoDenied(), s.discover)
	s.handle("POST /api/v1/discover/refused", signedIn.demoDenied(), s.setRefused)
	s.handle("GET /api/v1/discover/engine", signedIn, s.getEngine)
	s.handle("PUT /api/v1/discover/engine", signedIn.demoDenied().humansOnly(), s.setEngine)
	s.handle("DELETE /api/v1/discover/engine", signedIn.demoDenied().humansOnly(), s.removeEngine)
	s.handle("POST /api/v1/discover/engine/try", signedIn.demoDenied().humansOnly(), s.tryEngine)
}

const (
	engineSetting  = "web_search"
	refusedSetting = "refused_sites"
	// mostRefused is how many refused sites are remembered; the oldest go first.
	mostRefused = 2000
)

var (
	errNoEngine    = &failure{http.StatusConflict, "no_engine", "No search engine is set up on this server. Choose one in Settings › Search."}
	errEngine      = &failure{http.StatusBadGateway, "engine_failed", "The search engine did not answer. Try again, or check it in Settings › Search."}
	errEngineKey   = &failure{http.StatusBadGateway, "engine_key", "The search engine refuses the key. Check it in Settings › Search."}
	errEngineLimit = &failure{http.StatusTooManyRequests, "engine_limit", "The search engine has no searches left for now."}
	errEngineJSON  = &failure{http.StatusBadGateway, "engine_json", "This SearXNG does not answer in JSON. Add json to search.formats in its settings.yml."}
	errEngineSet   = &failure{http.StatusBadRequest, "engine", "Choose tavily, brave or exa with its key, or searxng with its address (http or https)."}
	errAbout       = &failure{http.StatusBadRequest, "subject", "Write what the sites should be about, in up to 200 characters."}
)

func engineFailure(err error) *failure {
	switch {
	case errors.Is(err, discover.ErrKey):
		return errEngineKey
	case errors.Is(err, discover.ErrLimit):
		return errEngineLimit
	case errors.Is(err, discover.ErrJSON):
		return errEngineJSON
	}
	return errEngine
}

// engine is the search engine the owner set up; ok is false when there is none.
func (s *Server) engine(ctx context.Context) (c discover.Config, ok bool, err error) {
	raw, err := s.Store.Setting(ctx, engineSetting)
	if errors.Is(err, store.ErrNotFound) {
		return c, false, nil
	}
	if err != nil {
		return c, false, err
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return c, false, err
	}
	if c.Key, err = s.Store.WebKey(); err != nil {
		return c, false, err
	}
	return c, c.Check() == nil, nil
}

// engineView says which engine is set up, never its key.
type engineView struct {
	Engine string `json:"engine"`
	URL    string `json:"url,omitempty"`
	HasKey bool   `json:"hasKey"`
	Ready  bool   `json:"ready"`
}

func (s *Server) engineNow(ctx context.Context) (engineView, error) {
	c, ok, err := s.engine(ctx)
	return engineView{Engine: c.Engine, URL: c.URL, HasKey: c.Key != "", Ready: ok && !s.Demo}, err
}

func (s *Server) getEngine(w http.ResponseWriter, r *http.Request, v *visitor) error {
	view, err := s.engineNow(r.Context())
	if err != nil {
		return err
	}
	if v.token { // the address is the owner's
		view.URL = ""
	}
	s.answer(w, http.StatusOK, view)
	return nil
}

// engineInput is what the owner sends. A key left out keeps the one saved for the same engine.
type engineInput struct {
	Engine string  `json:"engine"`
	URL    string  `json:"url"`
	Key    *string `json:"key"`
}

func (s *Server) engineOf(r *http.Request) (discover.Config, error) {
	var in engineInput
	if err := read(r, &in); err != nil {
		return discover.Config{}, err
	}
	old, _, err := s.engine(r.Context())
	if err != nil {
		return old, err
	}
	c := discover.Config{Engine: in.Engine, URL: in.URL}
	if in.Key != nil {
		c.Key = *in.Key
	} else if in.Engine == old.Engine {
		c.Key = old.Key
	}
	if c.Check() != nil {
		return c, errEngineSet
	}
	return c, nil
}

func (s *Server) setEngine(w http.ResponseWriter, r *http.Request, v *visitor) error {
	c, err := s.engineOf(r)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err := errors.Join(s.Store.SetWebKey(c.Key), s.Store.SetSetting(r.Context(), engineSetting, raw)); err != nil {
		return err
	}
	if err := s.Store.LookAgain(r.Context()); err != nil {
		return err
	}
	s.wakeWeb()
	return s.getEngine(w, r, v)
}

func (s *Server) removeEngine(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := errors.Join(s.Store.SetWebKey(""), s.Store.DeleteSetting(r.Context(), engineSetting)); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// tryEngine makes one search with the engine sent, saved or not.
func (s *Server) tryEngine(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	c, err := s.engineOf(r)
	if err != nil {
		return err
	}
	if !s.webLimit.allow("web", s.Now()) {
		return errSlowDown
	}
	got, err := c.Search(r.Context(), s.ModelHTTP, "blog", "")
	if err != nil {
		s.Log.Warn("trying the search engine", "error", err)
		return engineFailure(err)
	}
	s.answer(w, http.StatusOK, map[string]int{"found": len(got)})
	return nil
}

// foundSite is a site to follow, found on the web.
type foundSite struct {
	// URL is its feed: following it is POST /api/v1/sources with it.
	URL         string `json:"url"`
	Title       string `json:"title"`
	SiteURL     string `json:"siteUrl"`
	Description string `json:"description,omitempty"`
	// PerDay is how many articles it writes a day; Articles are its latest.
	PerDay   float64          `json:"perDay"`
	Articles []previewArticle `json:"articles"`
	// By are the sites that recommend it.
	By []string `json:"by"`
}

// search looks for sites about a subject and calls each with every one as it is found, never two at once.
func (s *Server) search(ctx context.Context, about, lang string, each func(foundSite)) error {
	about = strings.Join(strings.Fields(about), " ")
	if about == "" || utf8.RuneCountInString(about) > 200 {
		return errAbout
	}
	c, ok, err := s.engine(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return errNoEngine
	}
	if !s.webLimit.allow("web", s.Now()) {
		return errSlowDown
	}
	known, err := s.knownSites(ctx)
	if err != nil {
		return err
	}
	if languageName[lang] == "" {
		lang = ""
	}
	err = discover.Look{
		Subject: about, Lang: lang, Now: s.Now(),
		Search: func(ctx context.Context, query string) ([]discover.Result, error) {
			return c.Search(ctx, s.ModelHTTP, query, lang)
		},
		Find: func(ctx context.Context, address string) (*fetch.Found, error) {
			return s.Fetcher.Find(ctx, address, "", nil)
		},
		Page: func(ctx context.Context, address string) (*outbound.Answer, error) {
			return s.Client.Get(ctx, outbound.Request{URL: address, Accept: "text/html", Limit: 4 << 20})
		},
		Known: func(address string) bool { return known[address] || known[discover.SiteKey(address)] },
	}.Sites(ctx, func(found discover.Site) {
		site := foundSite{URL: found.URL, Title: content.Shorten(found.Title, 120), SiteURL: found.SiteURL,
			Description: content.Shorten(strings.TrimSpace(feed.StripTags(found.Feed.Description)), 200),
			PerDay:      pace(found.Feed, s.Now()), Articles: latest(found.Feed), By: found.By}
		if site.By == nil {
			site.By = []string{}
		}
		each(site)
	})
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		s.Log.Warn("searching the web", "error", err)
		return engineFailure(err)
	}
	return nil
}

// knownSites are the sites the person follows or refused, by the address of the feed and by discover.SiteKey.
func (s *Server) knownSites(ctx context.Context) (map[string]bool, error) {
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	refused, err := s.refusedSites(ctx)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, site := range refused {
		known[site] = true
	}
	for _, sub := range subs {
		known[sub.URL], known[discover.SiteKey(sub.URL)], known[discover.SiteKey(sub.SiteURL)] = true, true, true
	}
	delete(known, "") // what has no key of its own is known by its address alone
	return known, nil
}

func (s *Server) refusedSites(ctx context.Context) ([]string, error) {
	var refused []string
	raw, err := s.Store.Setting(ctx, refusedSetting)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return refused, json.Unmarshal(raw, &refused)
}

// refuse has a site never proposed again, or, with back, proposed as any other.
func (s *Server) refuse(ctx context.Context, address string, back bool) error {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || len(address) > 2048 {
		return errAddress
	}
	key := discover.SiteKey(address)
	if key == "" {
		key = address
	}
	s.refusing.Lock()
	defer s.refusing.Unlock()
	refused, err := s.refusedSites(ctx)
	if err != nil {
		return err
	}
	refused = slices.DeleteFunc(refused, func(site string) bool { return site == key })
	if !back {
		refused = append(refused, key)
	}
	raw, err := json.Marshal(refused[max(0, len(refused)-mostRefused):])
	if err != nil {
		return err
	}
	return s.Store.SetSetting(ctx, refusedSetting, raw)
}

func (s *Server) setRefused(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		URL  string `json:"url"`
		Back bool   `json:"back"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.refuse(r.Context(), in.URL, in.Back); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ndjson is the type of an answer that is one JSON value to a line, each sent when it is known.
const ndjson = "application/x-ndjson"

// discover answers with every site at once or, to who accepts ndjson, with a line for each as it is found and a last one
// that says it is done, or what went wrong.
func (s *Server) discover(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		About string `json:"about"`
		Lang  string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if !strings.Contains(r.Header.Get("Accept"), ndjson) {
		sites := []foundSite{}
		if err := s.search(r.Context(), in.About, in.Lang, func(site foundSite) { sites = append(sites, site) }); err != nil {
			return err
		}
		s.answer(w, http.StatusOK, map[string]any{"sites": sites})
		return nil
	}
	var once sync.Once
	line := func(v any) {
		once.Do(func() {
			w.Header().Set("Content-Type", ndjson)
			w.Header().Set("X-Accel-Buffering", "no") // nginx passes each line on
		})
		if err := json.NewEncoder(w).Encode(v); err != nil {
			return // nobody is listening: the request's context ends the search
		}
		_ = http.NewResponseController(w).Flush() // a test's recorder may have none
	}
	// The engine fails before any site is found, so an error still has a status of its own.
	if err := s.search(r.Context(), in.About, in.Lang, func(site foundSite) { line(map[string]any{"site": site}) }); err != nil {
		return err
	}
	line(map[string]bool{"done": true})
	return nil
}
