package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/opml"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func (s *Server) sourceRoutes() {
	s.handle("GET /api/v1/sources", signedIn, s.sources)
	s.handle("POST /api/v1/sources", signedIn, s.addSource)
	s.followsRoutes()
	s.manyRoutes()
	s.handle("PUT /api/v1/sources/order", signedIn, s.arrangeSources)
	s.handle("PATCH /api/v1/sources/{id}", signedIn, s.renameSource)
	s.handle("DELETE /api/v1/sources/{id}", signedIn, s.removeSource)
	s.handle("POST /api/v1/sources/{id}/refresh", signedIn, s.refreshSource)
	s.handle("POST /api/v1/sources/refresh", signedIn, s.refreshAll)
	s.handle("GET /api/v1/fetching", signedIn, s.fetching)
	s.handle("PUT /api/v1/fetching", signedIn.demoDenied(), s.setFetching)
	s.handle("PUT /api/v1/sources/{id}/every", signedIn.demoDenied(), s.chooseEvery)
	s.handle("GET /api/v1/opml", signedIn, s.exportOPML)
	s.handle("POST /api/v1/opml", signedIn.demoDenied(), s.importOPML)
}

type sourceView struct {
	ID      string `json:"id"`
	URL     string `json:"url"`
	Name    string `json:"name"`
	Title   string `json:"title"`
	SiteURL string `json:"siteUrl"`
	Folder  string `json:"folder"`
	Unread  int    `json:"unread"`
	// Episodes is how many of the unread are episodes, which are in no list of articles; Podcast says that the source is
	// one, Picture where this server gives its cover (add &w=640 for a small one) and About what it says of itself.
	Episodes  int    `json:"episodes,omitempty"`
	Podcast   bool   `json:"podcast,omitempty"`
	Picture   string `json:"picture,omitempty"`
	About     string `json:"about,omitempty"`
	LastFetch string `json:"lastFetch,omitempty"`
	NextFetch string `json:"nextFetch,omitempty"`
	// Every is how often the person chose, in minutes; 0 follows their default.
	Every int `json:"every"`
	// Pages is when its articles are read whole from their pages: opened, always or never.
	Pages string `json:"pages"`
	// TextService is the address of the person's own service that gives their whole text, before their pages are asked.
	TextService string `json:"textService,omitempty"`
	// Proxy says that it is read through the proxy the owner named in OTR_PROXY.
	Proxy bool `json:"proxy"`
	// Login says how it stands with a name and a password: left out when it needs none, kept, wanted or refused.
	Login string `json:"login,omitempty"`
	// List is the path of the links followed on a page without a feed; left out for a feed.
	List string `json:"list,omitempty"`
	// Watch is the part of a page followed for what changes in it: page, price or the path of a piece; Says is what it says
	// now. Both are left out for the others.
	Watch string `json:"watch,omitempty"`
	Says  string `json:"says,omitempty"`
	Error string `json:"error,omitempty"`
	// Weeks are its articles in each of the last 8 weeks, oldest first, and OpenedWeeks those the person opened;
	// Articles30 and Opened30 count the last 30 days; Last is when its newest article came out.
	Weeks       []int  `json:"weeks,omitempty"`
	OpenedWeeks []int  `json:"openedWeeks,omitempty"`
	Articles30  int    `json:"articles30"`
	Opened30    int    `json:"opened30"`
	Last        string `json:"last,omitempty"`
	// Weight is its room in the five, from -2 to 2; Care is its care group: broken, quiet, never, loved or empty.
	Weight int    `json:"weight"`
	Care   string `json:"care,omitempty"`
	// Show is what the person chose for its list: unread, all or read; left out when they did not.
	Show string `json:"show,omitempty"`
	// Notify says that each new article is told to the devices the person allowed.
	Notify bool `json:"notify,omitempty"`
	// Archive is how far its whole archive was read; left out when the person did not ask for it.
	Archive *archiveView `json:"archive,omitempty"`
}

// archiveView is the whole archive of a source. State is reading (older articles are still looked for), done (the site
// gives nothing older), full (as many as are kept) or stopped (Error says why; asking again goes on). Articles are all
// those of the source here, since Oldest; Left are those known to be still to read.
type archiveView struct {
	State    string `json:"state"`
	Error    string `json:"error,omitempty"`
	Articles int    `json:"articles"`
	Left     int    `json:"left,omitempty"`
	Oldest   string `json:"oldest,omitempty"`
}

func archiveOf(a store.ArchiveView) *archiveView {
	v := &archiveView{State: a.State, Error: a.Error, Articles: a.Articles, Left: a.Left}
	if !a.Oldest.IsZero() {
		v.Oldest = a.Oldest.UTC().Format(time.RFC3339)
	}
	return v
}

func viewOf(sub store.Subscription) sourceView {
	v := sourceView{ID: sub.ID, URL: sub.URL, Name: sub.Name, Title: sub.Title, SiteURL: sub.SiteURL, Folder: sub.Folder, Unread: sub.Unread, Episodes: sub.Episodes, Podcast: sub.Podcast, Picture: sub.Picture, About: sub.About, Pages: pagesName(sub.Pages), TextService: sub.TextService, Proxy: sub.Proxy, List: sub.List, Watch: sub.Watch, Says: content.Shorten(sub.Says, 200), Login: loginState(sub), Show: sub.Shows, Notify: sub.Notify}
	if !sub.LastFetch.IsZero() {
		v.LastFetch = sub.LastFetch.UTC().Format("2006-01-02T15:04:05Z")
		v.NextFetch = sub.NextFetch.UTC().Format("2006-01-02T15:04:05Z")
	}
	v.Every = int(sub.Chosen / time.Minute)
	if sub.Failures > 0 {
		v.Error = sub.LastError
	}
	return v
}

func (s *Server) sources(w http.ResponseWriter, r *http.Request, v *visitor) error {
	list, care, err := s.sourceList(r.Context())
	if err != nil {
		return err
	}
	later, err := s.Store.CountLater(r.Context())
	if err != nil {
		return err
	}
	shows, err := s.Store.FolderShows(r.Context())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"sources": list, "care": care, "later": later, "shows": shows})
	return nil
}

var (
	errNoFeed     = &failure{http.StatusUnprocessableEntity, "no_feed", "This page has no feed. Try the address of its blog or its news."}
	errOnlyPage   = &failure{http.StatusUnprocessableEntity, "only_page", "This page has no feed. Preview it to see the articles it lists, then follow it with the list you choose."}
	errNoList     = &failure{http.StatusUnprocessableEntity, "no_list", "That part of the page has no articles. Preview the page to see the parts that have some."}
	errPageSilent = &failure{http.StatusUnprocessableEntity, "no_text", "This page has no text without its scripts, so Read cannot tell when it changes."}
	errNoPiece    = &failure{http.StatusUnprocessableEntity, "no_words", "These words are not on the page as this server sees it. Copy them from the page as they are."}
	errReach      = &failure{http.StatusBadGateway, "unreachable", "That address could not be reached."}
	errAddress    = &failure{http.StatusBadRequest, "address", "Write the address of a site or a feed, such as https://go.dev/blog."}
	errProxy      = &failure{http.StatusBadGateway, "unreachable", "The proxy in OTR_PROXY does not answer, or refuses this server."}
	errNoProxy    = &failure{http.StatusConflict, "no_proxy", "This server has no proxy. Its owner can name one in OTR_PROXY."}
	errPrivate    = &failure{http.StatusForbidden, "private_address", "This server does not fetch addresses on a private network. Its owner can allow it with OTR_ALLOW_PRIVATE."}
	errDemoURL    = &failure{http.StatusForbidden, "demo", "On the public demo only the sources it offers can be added."}
)

func (s *Server) addSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in following
	if err := read(r, &in); err != nil {
		return err
	}
	sub, err := s.follow(r.Context(), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusCreated, map[string]any{"source": viewOf(*sub)})
	return nil
}

// following is what a person wants to follow: the address of a site or a feed, in a folder; for a page without a feed,
// also the path of the list of links that are its articles, as the preview gives it.
type following struct {
	URL    string `json:"url"`
	Folder string `json:"folder"`
	List   string `json:"list"`
	// Watch follows a page, with a feed or without, for what changes in it: page, price, or a piece as the preview names it.
	Watch string `json:"watch"`
	// Notify tells each new article to the devices the person allowed.
	Notify bool `json:"notify"`
	// Login is the name and password the site asks for, if it does.
	Login *login `json:"login"`
}

func (s *Server) follow(ctx context.Context, in following) (*store.Subscription, error) {
	if in.Notify && s.Demo {
		return nil, errDemoNotify
	}
	sub, err := s.followOne(ctx, in)
	if err != nil || !in.Notify || sub.Notify {
		return sub, err
	}
	sub.Notify = true
	return sub, s.Store.NotifySource(ctx, sub.ID, true)
}

func (s *Server) followOne(ctx context.Context, in following) (*store.Subscription, error) {
	in.Watch = strings.TrimSpace(in.Watch)
	in.URL, in.Folder, in.List = strings.TrimSpace(in.URL), strings.TrimSpace(in.Folder), strings.TrimSpace(in.List)
	if in.URL == "" || len(in.URL) > 2048 || utf8.RuneCountInString(in.Folder) > 60 {
		return nil, errAddress
	}
	if in.List != "" && feed.CheckPath(in.List) != nil {
		return nil, errNoList
	}
	if in.Watch != "" && (in.List != "" || feed.CheckWatch(in.Watch) != nil) {
		return nil, errNoPiece
	}
	if s.Demo && (in.Watch != "" || !demoAllows(in.URL)) {
		return nil, errDemoURL
	}
	var login *outbound.Login
	var err error
	written := in.URL
	if in.URL, login, err = s.loginFor(ctx, in.URL, in.Login); err != nil {
		return nil, err
	}
	given := in.Login != nil || in.URL != written
	// A source already known needs no fetch, unless to try a name and a password.
	known, err := s.Store.SourceByURL(ctx, in.URL)
	if err == nil && in.List == "" && in.Watch == "" && !given {
		return s.subscribed(ctx, in.Folder, &fetch.Found{URL: known.URL, Title: known.Title, SiteURL: known.SiteURL}, nil)
	}
	// Full already: say so before asking the site.
	if n, err := s.Store.Following(ctx); err != nil {
		return nil, err
	} else if n >= store.MaxSources && known == nil {
		return nil, errTooManySources
	}
	if in.Watch != "" {
		return s.watchPage(ctx, in, login)
	}
	found, err := s.Fetcher.Find(ctx, in.URL, in.List, login)
	if err != nil {
		return nil, findError(err)
	}
	if s.Demo && !demoAllows(found.URL) {
		return nil, errDemoURL
	}
	if found.Gone {
		return nil, errNoFeed
	}
	if found.List != "" && in.List == "" { // the person has not seen what the page would bring
		return nil, errOnlyPage
	}
	return s.subscribed(ctx, in.Folder, found, login)
}

func findError(err error) error {
	var asks *fetch.LoginError
	var closed fetch.ClosedError
	switch {
	case errors.As(err, &asks):
		return loginFailure(asks)
	case errors.As(err, &closed):
		return &failureAt{&failure{http.StatusUnprocessableEntity, "closed_site", closed.Error() + "."}, "", closed.Network}
	case errors.Is(err, fetch.ErrNoFeed):
		return errNoFeed
	case errors.Is(err, feed.ErrNoList), errors.Is(err, feed.ErrPath):
		return errNoList
	case errors.Is(err, feed.ErrNoText):
		return errPageSilent
	case errors.Is(err, feed.ErrNoWords):
		return errNoPiece
	case errors.Is(err, outbound.ErrRefused):
		return errPrivate
	case errors.Is(err, outbound.ErrProxy):
		return errProxy
	case errors.Is(err, fetch.ErrNoAddress):
		return errAddress
	default:
		return &failure{errReach.status, errReach.Code, errReach.Message + " " + shortError(err)}
	}
}

// shortError is the last part of a network error, which says what went wrong without the whole chain.
func shortError(err error) string {
	msg := err.Error()
	if i := strings.LastIndex(msg, ": "); i >= 0 {
		msg = msg[i+2:]
	}
	if len(msg) > 120 {
		msg = msg[:120]
	}
	return "(" + msg + ")"
}

// subscribed follows what was found and keeps its articles; without a Feed, it is a source known already. login is what it
// was found with, if anything: it is kept when it is for the site of what is followed.
func (s *Server) subscribed(ctx context.Context, folder string, found *fetch.Found, login *outbound.Login) (*store.Subscription, error) {
	src, err := s.Store.SubscribePage(ctx, found.URL, found.Title, found.SiteURL, folder, store.Way{List: found.List}, s.Now())
	if errors.Is(err, store.ErrTooManySources) {
		return nil, errTooManySources
	} else if err != nil {
		return nil, err
	}
	if err := s.reached(ctx, src, found.URL, found.Proxy, login); err != nil {
		return nil, err
	}
	if found.Feed != nil && (src.LastFetch.IsZero() || found.List != "") {
		u, _ := url.Parse(found.URL)
		keep := s.Fetcher.Keep
		if found.List != "" {
			keep = s.Fetcher.KeepPage
		}
		if _, err := keep(ctx, src.ID, found.Feed, u); err != nil {
			return nil, err
		}
		if err := s.fetchedNow(ctx, src); err != nil {
			return nil, err
		}
	}
	return s.subscription(ctx, src.ID)
}

// reached keeps how a source just followed was reached: through the proxy, with a name and a password.
func (s *Server) reached(ctx context.Context, src *store.Source, address string, proxy bool, login *outbound.Login) error {
	if proxy {
		if err := s.Store.ChooseProxy(ctx, src.ID, true, s.Now()); err != nil {
			return err
		}
		src.Proxy = true
	}
	if at, err := url.Parse(address); err == nil && login.For(at) {
		login.Site = outbound.SiteOf(at) // https from now on, when http led there
		if err := s.Store.SetSourceLogin(ctx, src.ID, login, s.Now()); err != nil {
			return err
		}
		s.Fetcher.Wake() // a source known already may have been failing for it
	}
	return nil
}

// fetchedNow records that a source was just fetched well.
func (s *Server) fetchedNow(ctx context.Context, src *store.Source) (err error) {
	if src.Every, err = s.Store.WantedEvery(ctx, src.ID); err != nil {
		return err
	}
	src.LastFetch, src.Failures, src.LastError = s.Now(), 0, ""
	src.NextFetch = s.Now().Add(src.Every)
	return s.Store.Fetched(ctx, src)
}

// watchPage follows a page for what changes in the part in.Watch names. What it says now is what it is compared with: no
// article is made of it.
func (s *Server) watchPage(ctx context.Context, in following, login *outbound.Login) (*store.Subscription, error) {
	look, err := s.Fetcher.LookAt(ctx, in.URL, login)
	if err != nil {
		return nil, findError(err)
	}
	if look.Page.Text(in.Watch) == "" {
		if in.Watch == feed.WatchPage {
			return nil, errPageSilent
		}
		return nil, errNoPiece
	}
	src, err := s.Store.SubscribePage(ctx, look.URL, look.Title, look.URL, in.Folder, store.Way{Watch: in.Watch}, s.Now())
	if errors.Is(err, store.ErrTooManySources) {
		return nil, errTooManySources
	} else if err != nil {
		return nil, err
	}
	if err := s.reached(ctx, src, look.URL, look.Proxy, login); err != nil {
		return nil, err
	}
	if _, err := s.Store.Watched(ctx, src.ID); errors.Is(err, store.ErrNotFound) {
		// The person may close the dialog meanwhile: what it said now is kept all the same.
		ctx := context.WithoutCancel(ctx)
		if err := s.Fetcher.Watch(ctx, src, look, login); err != nil {
			return nil, err
		}
		if err := s.fetchedNow(ctx, src); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return s.subscription(ctx, src.ID)
}

// subscription is one source as the person follows it.
func (s *Server) subscription(ctx context.Context, id string) (*store.Subscription, error) {
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	for i := range subs {
		if subs[i].ID == id {
			return &subs[i], nil
		}
	}
	return nil, errNotFound
}

func (s *Server) renameSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Name   string `json:"name"`
		Folder string `json:"folder"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if utf8.RuneCountInString(in.Name) > 120 || utf8.RuneCountInString(in.Folder) > 60 {
		return errName
	}
	if err := s.Store.RenameSubscription(r.Context(), r.PathValue("id"), in.Name, in.Folder); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.Unsubscribe(r.Context(), r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) refreshSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id := r.PathValue("id")
	if ok, err := s.Store.Follows(r.Context(), id); err != nil {
		return err
	} else if !ok {
		return errNotFound
	}
	if err := s.slow(r); err != nil {
		return err
	}
	src, err := s.Store.Source(r.Context(), id)
	if err != nil {
		return err
	}
	if err := s.Fetcher.One(r.Context(), *src); err != nil {
		return findError(err)
	}
	return s.sources(w, r, v)
}

func (s *Server) exportOPML(w http.ResponseWriter, r *http.Request, v *visitor) error {
	subs, err := s.Store.Subscriptions(r.Context(), s.Now())
	if err != nil {
		return err
	}
	entries := make([]opml.Entry, 0, len(subs))
	logins := 0
	for _, sub := range subs {
		if sub.URL == store.SavedSourceURL || sub.URL == store.WebSourceURL { // no other reader can follow it
			continue
		}
		entries = append(entries, opml.Entry{URL: sub.URL, Title: sub.Name, SiteURL: sub.SiteURL, Folder: sub.Folder, List: sub.List, Watch: sub.Watch})
		if sub.Login {
			logins++
		}
	}
	note := ""
	if logins > 0 {
		note = fmt.Sprintf("Sources read with a name and a password: %d. They are not in this file: the reader that imports it will ask for them.", logins)
	}
	out, err := opml.Write("OpenTodo Read", note, entries, s.Now())
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/x-opml; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="opentodo-read.opml"`)
	_, err = w.Write(out)
	return err
}

// importOPML follows every feed of a list. Each is fetched in the background, at its turn.
func (s *Server) importOPML(w http.ResponseWriter, r *http.Request, v *visitor) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			return errTooLarge
		}
		return err
	}
	entries, err := opml.Parse(body)
	if err != nil {
		if entries = listed(body); len(entries) == 0 {
			return &failure{http.StatusBadRequest, "not_opml", "This file is not an OPML list of feeds."}
		}
	}
	done, err := s.followAll(r.Context(), entries, nil)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, done)
	return nil
}

// joined says what became of a list of sources.
type joined struct {
	Added   int    `json:"added"`
	Skipped int    `json:"skipped"`
	Full    bool   `json:"full"`
	Message string `json:"message"`
}

// followAll follows every feed of a list, through the proxy those proxied names by their address. Each is fetched in the
// background, at its turn.
func (s *Server) followAll(ctx context.Context, entries []opml.Entry, proxied map[string]bool) (*joined, error) {
	done := &joined{}
	for i, e := range entries {
		u, err := url.Parse(e.URL)
		// An address the fetcher would refuse (another scheme, or a private one when the local network is not
		// allowed) is skipped now, not kept as a source that fails for ever.
		if err != nil || s.Client.Check(u) != nil || e.List != "" && feed.CheckPath(e.List) != nil ||
			e.Watch != "" && (e.List != "" || feed.CheckWatch(e.Watch) != nil) {
			done.Skipped++
			continue
		}
		title := e.Title
		if title == "" {
			title = u.Hostname()
		}
		src, err := s.Store.SubscribePage(ctx, u.String(), title, e.SiteURL, e.Folder, store.Way{List: e.List, Watch: e.Watch}, s.Now())
		if errors.Is(err, store.ErrTooManySources) {
			done.Skipped += len(entries) - i
			done.Full = true
			break
		} else if err != nil {
			return nil, err
		}
		if proxied[e.URL] {
			if err := s.Store.ChooseProxy(ctx, src.ID, true, s.Now()); err != nil {
				return nil, err
			}
		}
		done.Added++
	}
	s.Fetcher.Wake()
	done.Message = fmt.Sprintf("%d sources added", done.Added)
	if done.Full {
		done.Message += fmt.Sprintf("; the rest were not, because Read follows at most %d sources", store.MaxSources)
	}
	return done, nil
}

var errTooManySources = &failure{http.StatusConflict, "too_many_sources",
	fmt.Sprintf("Read follows at most %d sources. Unfollow some first.", store.MaxSources)}

var errEvery = &failure{http.StatusBadRequest, "every", "Choose one of the offered intervals."}

// everyOf reads minutes as one of the offered intervals.
func everyOf(minutes int) (time.Duration, error) {
	d := time.Duration(minutes) * time.Minute
	if !store.ValidEvery(d) {
		return 0, errEvery
	}
	return d, nil
}

// fetching is how often the person wants their sources fetched, and the choices.
func (s *Server) fetching(w http.ResponseWriter, r *http.Request, v *visitor) error {
	every, err := s.Store.FetchEvery(r.Context())
	if err != nil {
		return err
	}
	if every == 0 {
		every = store.DefaultEvery
	}
	choices := make([]int, 0, len(store.Everies))
	for _, d := range store.Everies {
		choices = append(choices, int(d/time.Minute))
	}
	s.answer(w, http.StatusOK, map[string]any{"every": int(every / time.Minute), "choices": choices, "proxy": s.Client.HasProxy()})
	return nil
}

func (s *Server) setFetching(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Every int `json:"every"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	every, err := everyOf(in.Every)
	if err != nil || every == 0 {
		return errEvery
	}
	if err := s.Store.SetFetchEvery(r.Context(), every); err != nil {
		return err
	}
	return s.fetching(w, r, v)
}

func (s *Server) chooseEvery(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Every int `json:"every"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	every, err := everyOf(in.Every)
	if err != nil {
		return err
	}
	if err := s.Store.ChooseEvery(r.Context(), r.PathValue("id"), every); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	return s.sources(w, r, v)
}

// refreshAll asks for every source the person follows to be fetched in the next pass, except those just fetched.
func (s *Server) refreshAll(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	n, err := s.Store.FetchAllNow(r.Context(), s.Now())
	if err != nil {
		return err
	}
	s.answer(w, http.StatusAccepted, map[string]any{"due": n})
	return nil
}
