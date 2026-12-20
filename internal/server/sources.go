package server

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/opml"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func (s *Server) sourceRoutes() {
	s.handle("GET /api/v1/sources", signedIn, s.sources)
	s.handle("POST /api/v1/sources", signedIn, s.addSource)
	s.handle("PATCH /api/v1/sources/{id}", signedIn, s.renameSource)
	s.handle("DELETE /api/v1/sources/{id}", signedIn, s.removeSource)
	s.handle("POST /api/v1/sources/{id}/refresh", signedIn, s.refreshSource)
	s.handle("GET /api/v1/opml", signedIn, s.exportOPML)
	s.handle("POST /api/v1/opml", signedIn.demoDenied(), s.importOPML)
}

type sourceView struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	SiteURL   string `json:"siteUrl"`
	Folder    string `json:"folder"`
	Unread    int    `json:"unread"`
	LastFetch string `json:"lastFetch,omitempty"`
	Error     string `json:"error,omitempty"`
}

func viewOf(sub store.Subscription) sourceView {
	v := sourceView{ID: sub.ID, URL: sub.URL, Name: sub.Name, Title: sub.Title, SiteURL: sub.SiteURL, Folder: sub.Folder, Unread: sub.Unread}
	if !sub.LastFetch.IsZero() {
		v.LastFetch = sub.LastFetch.UTC().Format("2006-01-02T15:04:05Z")
	}
	if sub.Failures > 0 {
		v.Error = sub.LastError
	}
	return v
}

func (s *Server) sources(w http.ResponseWriter, r *http.Request, v *visitor) error {
	subs, err := s.Store.Subscriptions(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	list := make([]sourceView, 0, len(subs))
	for _, sub := range subs {
		list = append(list, viewOf(sub))
	}
	s.answer(w, http.StatusOK, map[string]any{"sources": list})
	return nil
}

var (
	errNoFeed  = &failure{http.StatusUnprocessableEntity, "no_feed", "There is no feed at this address, and the page names none."}
	errReach   = &failure{http.StatusBadGateway, "unreachable", "That address could not be reached."}
	errAddress = &failure{http.StatusBadRequest, "address", "Write the address of a site or a feed, such as https://go.dev/blog."}
	errPrivate = &failure{http.StatusForbidden, "private_address", "This server does not fetch addresses on a private network. Its owner can allow it with OTR_ALLOW_PRIVATE."}
	errDemoURL = &failure{http.StatusForbidden, "demo", "On the public demo only the sources it offers can be added."}
)

func (s *Server) addSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		URL    string `json:"url"`
		Folder string `json:"folder"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	in.URL, in.Folder = strings.TrimSpace(in.URL), strings.TrimSpace(in.Folder)
	if in.URL == "" || len(in.URL) > 2048 || utf8.RuneCountInString(in.Folder) > 60 {
		return errAddress
	}
	if s.Demo {
		if !demoAllows(in.URL) {
			return errDemoURL
		}
	}
	// A source someone already follows needs no fetch.
	if known, err := s.Store.SourceByURL(r.Context(), in.URL); err == nil {
		return s.subscribed(w, r, v, known.URL, known.Title, known.SiteURL, in.Folder, nil)
	}
	found, err := s.Fetcher.Find(r.Context(), in.URL)
	if err != nil {
		return findError(err)
	}
	if s.Demo && !demoAllows(found.URL) {
		return errDemoURL
	}
	return s.subscribed(w, r, v, found.URL, found.Title, found.SiteURL, in.Folder, found)
}

func findError(err error) error {
	switch {
	case errors.Is(err, fetch.ErrNoFeed):
		return errNoFeed
	case errors.Is(err, outbound.ErrRefused):
		return errPrivate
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

func (s *Server) subscribed(w http.ResponseWriter, r *http.Request, v *visitor, feedURL, title, site, folder string, found *fetch.Found) error {
	src, err := s.Store.Subscribe(r.Context(), v.user.ID, feedURL, title, site, folder, s.Now())
	if err != nil {
		return err
	}
	if found != nil && src.LastFetch.IsZero() {
		u, _ := url.Parse(found.URL)
		if _, err := s.Fetcher.Keep(r.Context(), src.ID, found.Feed, u); err != nil {
			return err
		}
		src.LastFetch = s.Now()
		src.Every = store.DefaultEvery
		src.NextFetch = s.Now().Add(store.DefaultEvery)
		if err := s.Store.Fetched(r.Context(), src); err != nil {
			return err
		}
	}
	subs, err := s.Store.Subscriptions(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	for _, sub := range subs {
		if sub.ID == src.ID {
			s.answer(w, http.StatusCreated, map[string]any{"source": viewOf(sub)})
			return nil
		}
	}
	return errNotFound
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
	if err := s.Store.RenameSubscription(r.Context(), v.user.ID, r.PathValue("id"), in.Name, in.Folder); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) removeSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	if err := s.Store.Unsubscribe(r.Context(), v.user.ID, r.PathValue("id")); errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) refreshSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id := r.PathValue("id")
	if ok, err := s.Store.Follows(r.Context(), v.user.ID, id); err != nil {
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
	subs, err := s.Store.Subscriptions(r.Context(), v.user.ID)
	if err != nil {
		return err
	}
	entries := make([]opml.Entry, 0, len(subs))
	for _, sub := range subs {
		entries = append(entries, opml.Entry{URL: sub.URL, Title: sub.Name, SiteURL: sub.SiteURL, Folder: sub.Folder})
	}
	out, err := opml.Write("OpenTodo Read", entries, s.Now())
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
		return &failure{http.StatusBadRequest, "not_opml", "This file is not an OPML list of feeds."}
	}
	added, skipped := 0, 0
	for _, e := range entries {
		u, err := url.Parse(e.URL)
		if err != nil || outbound.CheckURL(u) != nil {
			skipped++
			continue
		}
		title := e.Title
		if title == "" {
			title = u.Hostname()
		}
		if _, err := s.Store.Subscribe(r.Context(), v.user.ID, u.String(), title, e.SiteURL, e.Folder, s.Now()); err != nil {
			return err
		}
		added++
	}
	s.Fetcher.Wake()
	s.answer(w, http.StatusOK, map[string]any{"added": added, "skipped": skipped, "message": fmt.Sprintf("%d sources added", added)})
	return nil
}
