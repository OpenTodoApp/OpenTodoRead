package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Sharing a collection as an Atom feed (OpenSpec: collections, "Sharing a collection as a feed"). The feed is the one
// place where what Read holds can be read without signing in: nothing is there until the person shares a collection,
// and only its articles are, never what they did with them.

// excerptMost is how many characters of an article a feed shows, unless it is shared whole: enough to choose whether
// to open it where it was published.
const excerptMost = 200

var (
	errNoCollection = &failure{http.StatusNotFound, "not_found", "There is no collection with that name."}
	errNotShared    = &failure{http.StatusNotFound, "not_shared", "This is not shared."}
	errShareDo      = &failure{http.StatusBadRequest, "do", "do is share, renew or stop."}
)

func (s *Server) shareRoutes() {
	s.handle("GET /api/v1/labels/{label}/feed", signedIn.demoDenied(), s.labelFeed)
	s.handle("PUT /api/v1/labels/{label}/feed", signedIn.demoDenied(), s.shareLabel)
	s.handle("DELETE /api/v1/labels/{label}/feed", signedIn.demoDenied(), s.unshareLabel)
	s.handle("POST /api/v1/labels/{label}/feed/renew", signedIn.demoDenied(), s.renewLabelFeed)
	s.handle("GET /feed/{secret}", public("a feed reader cannot sign in: the address of a collection the person shared is the secret").demoDenied(), s.sharedFeed)
}

// feedView is a shared collection for the person who shares it.
type feedView struct {
	URL   string `json:"url"`
	Whole bool   `json:"whole"`
	Since string `json:"since"`
}

// feedOf is how a collection is shared, nil when it is not.
func (s *Server) feedOf(ctx context.Context, label string) (*feedView, error) {
	sh, err := s.Store.Shared(ctx, label)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &feedView{URL: s.address(ctx) + "/feed/" + sh.Secret, Whole: sh.Whole, Since: sh.Since.Format(time.RFC3339)}, nil
}

func (s *Server) answerFeed(w http.ResponseWriter, r *http.Request) error {
	f, err := s.feedOf(r.Context(), r.PathValue("label"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"feed": f})
	return nil
}

func (s *Server) labelFeed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	return s.answerFeed(w, r)
}

func (s *Server) shareLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in struct {
		// Whole is left out to keep what the feed has: an excerpt of each article at first.
		Whole *bool `json:"whole"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.Store.ShareLabel(r.Context(), r.PathValue("label"), in.Whole, s.Now()); err != nil {
		return shareFailed(err, errNoCollection)
	}
	return s.answerFeed(w, r)
}

func (s *Server) renewLabelFeed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.RenewShare(r.Context(), r.PathValue("label")); err != nil {
		return shareFailed(err, errNotShared)
	}
	return s.answerFeed(w, r)
}

func (s *Server) unshareLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.Store.UnshareLabel(r.Context(), r.PathValue("label")); err != nil {
		return shareFailed(err, errNotShared)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// shareFailed says what a missing row means to the person.
func shareFailed(err error, missing *failure) error {
	if errors.Is(err, store.ErrNotFound) {
		return missing
	}
	return err
}

// sharedFeed answers whoever has the address. An address that ended is the same as one that never was.
func (s *Server) sharedFeed(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if !s.feedLimit.allow(network(clientAddress(r)), s.Now()) {
		return errSlowDown
	}
	h := w.Header()
	h.Set("X-Robots-Tag", "noindex")
	h.Set("Cache-Control", "private, no-cache") // asked again each time, so that ending it ends it
	sh, err := s.Store.SharedAt(r.Context(), r.PathValue("secret"))
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	items, err := s.Store.SharedItems(r.Context(), sh)
	if err != nil {
		return err
	}
	body, err := atomOf(sh, items)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	h.Set("ETag", `"`+base64.RawURLEncoding.EncodeToString(sum[:16])+`"`)
	h.Set("Content-Type", "application/atom+xml; charset=utf-8")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body)) // answers 304 to who has this very feed
	return nil
}

// shareTool is collection_feed, which looks, and share_collection, which changes.
func (s *Server) shareTool(ctx context.Context, name string, decode func(any) error) (any, error) {
	if s.Demo {
		return nil, errDemo
	}
	var in struct {
		Label string
		Whole *bool
		Do    string
	}
	if err := decode(&in); err != nil {
		return nil, err
	}
	if name == "share_collection" {
		var err error
		switch in.Do {
		case "", "share":
			err = shareFailed(s.Store.ShareLabel(ctx, in.Label, in.Whole, s.Now()), errNoCollection)
		case "renew":
			err = shareFailed(s.Store.RenewShare(ctx, in.Label), errNotShared)
		case "stop":
			err = shareFailed(s.Store.UnshareLabel(ctx, in.Label), errNotShared)
		default:
			err = errShareDo
		}
		if err != nil {
			return nil, err
		}
	}
	f, err := s.feedOf(ctx, in.Label)
	return map[string]any{"feed": f}, err
}

type (
	atomFeed struct {
		XMLName   xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
		ID        string      `xml:"id"`
		Title     string      `xml:"title"`
		Updated   string      `xml:"updated"`
		Generator string      `xml:"generator"`
		Entries   []atomEntry `xml:"entry"`
	}
	atomEntry struct {
		ID        string    `xml:"id"`
		Title     string    `xml:"title"`
		Link      *atomLink `xml:"link"`
		Author    string    `xml:"author>name"`
		Published string    `xml:"published"`
		Updated   string    `xml:"updated"`
		Source    string    `xml:"source>title,omitempty"`
		Summary   *atomText `xml:"summary"`
		Content   *atomText `xml:"content"`
	}
	atomLink struct {
		Rel  string `xml:"rel,attr"`
		Href string `xml:"href,attr"`
	}
	atomText struct {
		Type string `xml:"type,attr"`
		Text string `xml:",chardata"`
	}
)

// atomOf writes a shared feed. Its ids are tag URIs (RFC 4151) that hold neither the secret nor the server's address.
func atomOf(sh *store.Share, items []store.SharedItem) ([]byte, error) {
	const tag = "tag:read.open-todo.app,2026:"
	sum := sha256.Sum256([]byte(sh.Secret))
	f := atomFeed{ID: tag + "feed/" + base64.RawURLEncoding.EncodeToString(sum[:16]), Title: sh.Label,
		Updated: sh.Since.Format(time.RFC3339), Generator: "OpenTodo Read"}
	for _, it := range items {
		e := atomEntry{ID: tag + "article/" + strconv.FormatInt(it.ID, 10), Title: it.Title, Source: it.Source, Author: it.Author,
			Published: it.Published.Format(time.RFC3339), Updated: it.Added.Format(time.RFC3339)}
		if e.Author == "" {
			e.Author = it.Source
		}
		if strings.HasPrefix(it.URL, "https://") || strings.HasPrefix(it.URL, "http://") {
			e.Link = &atomLink{"alternate", it.URL}
		}
		if it.Content != "" {
			e.Content = &atomText{"html", content.Direct(it.Content)}
		} else if it.Summary != "" {
			e.Summary = &atomText{"text", content.Shorten(it.Summary, excerptMost)}
		}
		f.Entries = append(f.Entries, e)
	}
	if len(items) > 0 {
		f.Updated = items[0].Added.Format(time.RFC3339)
	}
	body, err := xml.Marshal(f)
	return append([]byte(xml.Header), body...), err
}
