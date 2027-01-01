package server

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/opml"
	"github.com/OpenTodoApp/OpenTodoRead/internal/social"
)

func (s *Server) followsRoutes() {
	s.handle("GET /api/v1/sources/follows", signedIn.demoDenied(), s.getFollows)
	s.handle("POST /api/v1/sources/follows", signedIn.demoDenied(), s.addFollows)
}

var (
	errNoAccount = &failure{http.StatusBadRequest, "not_account", "Write an account of Bluesky or Mastodon, such as @name.bsky.social or @name@server."}
	errHidden    = &failure{http.StatusConflict, "follows_hidden", "This account does not show whom it follows. On Mastodon, import the file of the accounts you follow instead (Preferences, Import and export)."}
)

// followed is an account that another one follows. Following says that Read follows it already.
type followed struct {
	social.Person
	Following bool `json:"following"`
}

// people are the accounts that one follows. Left are those of networks without a feed, More says there are others.
type people struct {
	Network string     `json:"network"`
	People  []followed `json:"people"`
	Left    int        `json:"left"`
	More    bool       `json:"more"`
}

func (s *Server) follows(ctx context.Context, account string) (*people, error) {
	account = strings.TrimSpace(account)
	if account == "" || len(account) > 2048 {
		return nil, errNoAccount
	}
	got, err := s.Fetcher.Follows(ctx, account)
	switch {
	case errors.Is(err, fetch.ErrHidden):
		return nil, errHidden
	case errors.Is(err, fetch.ErrNoAccount), errors.Is(err, social.ErrNoAnswer):
		return nil, errNoAccount
	case err != nil:
		return nil, findError(err)
	}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, sub := range subs {
		known[sub.URL] = true
	}
	out := &people{Network: got.Network, People: make([]followed, 0, len(got.People)), Left: got.Left, More: got.More}
	for _, p := range got.People {
		out.People = append(out.People, followed{p, known[p.Feed]})
	}
	return out, nil
}

// followsWanted are the accounts to follow among those that Account follows: Only holds their handles or feeds, and
// All takes them all.
type followsWanted struct {
	Account string   `json:"account"`
	Only    []string `json:"only"`
	All     bool     `json:"all"`
	Folder  string   `json:"folder"`
}

func (s *Server) followFollows(ctx context.Context, in followsWanted) (*joined, error) {
	if in.All == (len(in.Only) > 0) {
		return nil, &failure{http.StatusBadRequest, "which_accounts", "Name the accounts in only, or set all."}
	}
	got, err := s.follows(ctx, in.Account)
	if err != nil {
		return nil, err
	}
	var entries []opml.Entry
	for _, p := range got.People {
		if !p.Following && (in.All || slices.Contains(in.Only, p.Handle) || slices.Contains(in.Only, p.Feed)) {
			entries = append(entries, opml.Entry{URL: p.Feed, Title: p.Name, SiteURL: p.Page, Folder: strings.TrimSpace(in.Folder)})
		}
	}
	return s.followAll(ctx, entries, nil)
}

func (s *Server) getFollows(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	if err := s.slow(r); err != nil {
		return err
	}
	got, err := s.follows(r.Context(), r.URL.Query().Get("account"))
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, got)
	return nil
}

func (s *Server) addFollows(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	var in followsWanted
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	done, err := s.followFollows(r.Context(), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, done)
	return nil
}

// listed reads the file in which a network hands over whom a person follows, as the entries of an OPML list.
func listed(body []byte) []opml.Entry {
	network, all := social.List(body)
	entries := make([]opml.Entry, 0, len(all))
	for _, p := range all {
		entries = append(entries, opml.Entry{URL: p.Feed, Title: p.Name, SiteURL: p.Page, Folder: network})
	}
	return entries
}

// networkOf is the network whose account the feed at address is of; empty for another feed.
func networkOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return social.Network(u)
}
