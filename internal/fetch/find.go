package fetch

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// Found is a feed found from an address a person gave.
type Found struct {
	URL, Title, SiteURL string
	Feed                *feed.Feed
	// List is the path of the links followed on a page without a feed, whose articles are Feed; empty for a feed. Lists
	// are all those the page has, the most likely first.
	List  string
	Lists []feed.List
	// Gone says that there is no page at the address, and this is the feed of its site: a guess to show, not to follow unseen.
	Gone bool
	// Proxy says that the site answered only through the owner's proxy.
	Proxy bool
	// Silent says that the feed is there but does not answer now: it is without Feed, for the fetcher to ask later.
	Silent bool
}

// ClosedError says that the address is of a network that gives other apps no feed.
type ClosedError struct{ Network string }

func (c ClosedError) Error() string { return c.Network + " gives no feed to other apps" }

// ErrNoFeed says that no feed was found from the address, nor a list of articles on its page.
var ErrNoFeed = errors.New("no feed at this address")

// ErrNoAddress says that what was written is not an address.
var ErrNoAddress = errors.New("not an address")

// statusError is an answer other than 200, and the address it came from.
type statusError struct {
	status int
	at     *url.URL
}

func (s statusError) Error() string { return fmt.Sprintf("the server answered %d", s.status) }

// A search asks a site a few questions, not all of it.
const (
	searchAsks = 24               // requests after the page itself
	searchTime = 20 * time.Second // for all of them
	// longSilent is how old the newest article of a feed may be before Read doubts that the site still writes it: some
	// leave an old feed where it was. One the page names is taken at its word.
	longSilent = 365 * 24 * time.Hour
	// feedLimit is the longest feed read: a podcast with a thousand episodes takes 10 MB.
	feedLimit = 16 << 20
)

// Find looks for the feed of the address a person gave, as they typed it: the address itself, the feed its page names
// or links, the one its platform or its site keeps at a usual address, or that of its blog. Without any, it reads the
// page as a source, with the lists of links that may be its articles. With list, the path of one of them, it reads the
// page and that list only. A site that does not answer this server, or refuses it, is asked again through the owner's
// proxy, when there is one. login, if any, is sent to its own site only; when the address, or the feed its page names,
// wants one, Find stops there with a LoginError.
func (f *Fetcher) Find(ctx context.Context, address, list string, login *outbound.Login) (*Found, error) {
	found, err := f.find(ctx, address, list, login, false)
	var asks *LoginError
	if err == nil && found.Silent && f.Client.HasProxy() && ctx.Err() == nil {
		if again, err := f.find(ctx, address, list, login, true); err == nil {
			return again, nil
		}
	}
	if err == nil || !f.Client.HasProxy() || ctx.Err() != nil || errors.As(err, new(ClosedError)) || errors.Is(err, outbound.ErrRefused) ||
		errors.Is(err, ErrNoFeed) || errors.Is(err, ErrNoAddress) || errors.Is(err, feed.ErrNoList) || errors.Is(err, feed.ErrPath) || errors.As(err, &asks) {
		return found, err
	}
	return f.find(ctx, address, list, login, true)
}

func (f *Fetcher) find(ctx context.Context, address, list string, login *outbound.Login, proxy bool) (*Found, error) {
	found, err := f.findFeed(ctx, address, list, login, proxy)
	if err == nil && found.Feed != nil && found.List == "" && login == nil {
		if u, err := url.Parse(found.URL); err == nil {
			f.posts(ctx, u, found.Feed, found.Proxy)
		}
	}
	return found, err
}

func (f *Fetcher) findFeed(ctx context.Context, address, list string, login *outbound.Login, proxy bool) (*Found, error) {
	address = feed.InHand(address)
	if page, asks := feed.Account(address); page != "" {
		address = f.accountPage(ctx, page, asks, proxy)
	}
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return nil, ErrNoAddress
	}
	if list != "" {
		a, _, err := f.look(ctx, address, login, proxy)
		if err != nil {
			return nil, err
		}
		parsed, err := feed.ParsePage(a.Body, a.ContentType, a.URL, list)
		if err != nil {
			return nil, err
		}
		return pageFound(a.URL, proxy, []feed.List{{Path: list, Feed: parsed}}), nil
	}
	if chosen, err := f.chosen(ctx, address, proxy); err != nil {
		return nil, err
	} else if chosen != nil {
		return &Found{URL: address, Title: titleOr(chosen.Title, u), SiteURL: address, Feed: chosen, Proxy: proxy}, nil
	}
	if name := feed.Closed(u); name != "" {
		return nil, ClosedError{name}
	}
	s := &search{f: f, login: login, proxy: proxy, asked: map[string]bool{}}
	if found := s.platform(ctx, u); found != nil {
		return found, nil
	}
	if s.busy != nil {
		if s.busy.SiteURL == "" {
			name := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") + strings.TrimSuffix(u.Path, "/")
			if sub, ok := strings.CutPrefix(s.busy.URL, "https://www.reddit.com/"); ok {
				name = strings.TrimSuffix(sub, "/.rss")
			}
			s.busy.Title, s.busy.SiteURL = name, u.String()
		}
		return s.busy, nil // the address itself says which feed it is
	}
	s.asks = nil // a platform's refusal says nothing of the page the person typed
	a, found, err := f.look(ctx, address, login, proxy)
	if other := otherName(u); err != nil && other != "" && noAnswer(ctx, err) {
		if a2, found2, err2 := f.look(ctx, other, login, proxy); err2 == nil {
			a, found, err = a2, found2, nil
		}
	}
	if found != nil {
		return found, nil
	}
	ctx, cancel := context.WithTimeout(ctx, searchTime)
	defer cancel()
	if err != nil {
		// Some sites keep their pages for browsers and their feed for readers. One that says "too many" is left alone.
		if refused := (statusError{}); errors.As(err, &refused) && refused.status != 429 && refused.status < 500 {
			if found := s.usual(ctx, refused.at, false); found != nil {
				return found, nil
			}
			if found := s.usual(ctx, refused.at, true); found != nil {
				return found, nil
			}
		}
		// An article taken away, or an address with a slip in it: the site is still there.
		if errors.Is(err, ErrNoFeed) && strings.Trim(u.Path, "/") != "" {
			if found := s.siteOf(ctx, u); found != nil {
				found.Gone = true
				return found, nil
			}
		}
		return nil, err
	}
	return s.site(ctx, a)
}

// accountPage is where the server of an account says its page is, often under another name than the account's; page when
// it does not say.
func (f *Fetcher) accountPage(ctx context.Context, page, asks string, proxy bool) string {
	if asks == "" {
		return page
	}
	a, err := f.Client.Get(ctx, outbound.Request{URL: asks, Accept: "application/jrd+json, application/json", Proxy: proxy, Limit: 1 << 20})
	if err != nil || a.Status != 200 {
		return page
	}
	return cmp.Or(feed.AccountPage(a.Body), page)
}

// search is one look for a site's feed: it asks for no address twice, and for a few in all.
type search struct {
	f     *Fetcher
	login *outbound.Login
	proxy bool
	mu    sync.Mutex
	asked map[string]bool
	// empty and silent are feeds to fall back on: one without articles yet, or with comments only, and one nobody wrote
	// in for years.
	empty, silent *Found
	// busy is a feed the page or the platform names, whose server cannot answer now.
	busy *Found
	// comments are the feeds of comments of the page, which no guess may take for the site's.
	comments []string
	// asks says that a feed the page names wants a name and a password.
	asks *LoginError
}

// try asks for address and gives back the feed there, if it has articles, or the answer when it is a page.
func (s *search) try(ctx context.Context, address string, named bool) (*Found, *outbound.Answer) {
	s.mu.Lock()
	if address == "" || s.asked[address] || !named && slices.Contains(s.comments, address) || len(s.asked) >= searchAsks {
		s.mu.Unlock()
		return nil, nil
	}
	s.asked[address] = true
	s.mu.Unlock()
	a, found, err := s.f.look(ctx, address, s.login, s.proxy)
	if asks := (*LoginError)(nil); named && errors.As(err, &asks) {
		s.asks = asks
	}
	if refused := (statusError{}); named && errors.As(err, &refused) && (refused.status == 429 || refused.status >= 500) && s.busy == nil {
		s.busy = &Found{URL: address, Proxy: s.proxy, Silent: true} // whoever asked names it
	}
	if err != nil || found == nil {
		return nil, a
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case len(found.Feed.Items) == 0 || found.Feed.OfComments():
		if named && s.empty == nil {
			s.empty = found
		}
		return nil, nil
	case !named && s.f.silent(found.Feed):
		if s.silent == nil {
			s.silent = found
		}
		return nil, nil
	}
	return found, nil
}

// silent says whether the newest article of a feed with dates is from years ago.
func (f *Fetcher) silent(parsed *feed.Feed) bool {
	var newest time.Time
	for _, it := range parsed.Items {
		if it.Published.After(newest) {
			newest = it.Published
		}
	}
	return !newest.IsZero() && f.Now().Sub(newest) > longSilent
}

// platform asks a well-known platform for the feed of the page at u.
func (s *search) platform(ctx context.Context, u *url.URL) *Found {
	if found, _ := s.try(ctx, feed.Known(u), true); found != nil {
		return found
	}
	if video := feed.Embed(u); video != "" {
		_, a := s.try(ctx, video, false)
		if a == nil {
			return nil
		}
		author, err := url.Parse(feed.Author(a.Body))
		if err != nil || author.Host == "" || feed.Embed(author) != "" {
			return nil
		}
		if found := s.platform(ctx, author); found != nil {
			return found
		}
		if _, page := s.try(ctx, author.String(), false); page != nil {
			if found := s.hinted(ctx, feed.Discover(page.Body, page.URL)); found != nil {
				return found
			}
			s.named(page)
		}
		return nil
	}
	if apple := feed.ApplePodcast(u); apple != "" {
		if _, a := s.try(ctx, apple, true); a != nil {
			found, _ := s.try(ctx, feed.PodcastFeed(a.Body), true)
			return found
		}
	}
	return nil
}

// site looks for the feed from a page of the site.
func (s *search) site(ctx context.Context, a *outbound.Answer) (*Found, error) {
	h := feed.Discover(a.Body, a.URL)
	if h.Moved != "" {
		found, page := s.try(ctx, h.Moved, true)
		if found != nil {
			return found, nil
		}
		if page != nil {
			a, h = page, feed.Discover(page.Body, page.URL)
		}
	}
	if found := s.hinted(ctx, h); found != nil {
		return found, nil
	}
	if s.asks != nil {
		return nil, s.asks
	}
	if s.busy != nil { // what the page names stands before what could be guessed
		s.named(a)
		return s.busy, nil
	}
	s.comments = h.Comments
	root := strings.Trim(a.URL.Path, "/") == ""
	if found := s.usual(ctx, a.URL, root); found != nil {
		return found, nil
	}
	if found, _ := s.try(ctx, feed.InPage(a.Body, a.URL), false); found != nil {
		return found, nil
	}
	if h.Article && !root { // whoever brings an article wants the site it is from, not the links beside it
		if found := s.siteOf(ctx, a.URL); found != nil {
			return found, nil
		}
	}
	lists, err := feed.Lists(a.Body, a.ContentType, a.URL)
	hasList := err == nil && len(lists) > 0
	switch {
	case root:
		for i, address := range h.Sections {
			if i == 2 {
				break
			}
			found, page := s.try(ctx, address, false)
			if found == nil && page != nil {
				if found = s.hinted(ctx, feed.Discover(page.Body, page.URL)); found == nil {
					found = s.usual(ctx, page.URL, false)
				}
			}
			if found != nil {
				return found, nil
			}
		}
	case !hasList: // the feed of the whole site is not that of a page with articles of its own
		if found := s.usual(ctx, a.URL, true); found != nil {
			return found, nil
		}
	}
	switch {
	case hasList:
		return pageFound(a.URL, s.proxy, lists), nil
	case s.empty != nil:
		return s.empty, nil
	case s.commented(ctx, h) != nil:
		return s.empty, nil
	case s.silent != nil:
		return s.silent, nil
	}
	return nil, ErrNoFeed
}

// siteOf is the feed of the site that an article is on: the one its first page names, or one at a usual address.
func (s *search) siteOf(ctx context.Context, article *url.URL) *Found {
	first := (&url.URL{Scheme: article.Scheme, Host: article.Host, Path: "/"}).String()
	found, page := s.try(ctx, first, false)
	if found == nil && page != nil {
		found = s.hinted(ctx, feed.Discover(page.Body, page.URL))
	}
	if found == nil {
		found = s.usual(ctx, article, true)
	}
	return found
}

// named gives the feed that does not answer now the name and the address of the page that names it.
func (s *search) named(page *outbound.Answer) {
	if s.busy != nil {
		s.busy.Title = titleOr(strings.TrimSuffix(feed.Discover(page.Body, page.URL).Title, " - YouTube"), page.URL)
		s.busy.SiteURL = page.URL.String()
	}
}

// commented falls back on the comments of a page that has nothing else: somebody may want to follow just them.
func (s *search) commented(ctx context.Context, h feed.Hints) *Found {
	if len(h.Comments) > 0 {
		s.try(ctx, h.Comments[0], true)
	}
	return s.empty
}

// hinted follows what a page says of its feeds. A link may lead to a page that lists many, by subject.
func (s *search) hinted(ctx context.Context, h feed.Hints) *Found {
	for i, address := range h.Named {
		if found, _ := s.try(ctx, address, true); found != nil {
			return found
		}
		if s.asks != nil {
			return nil
		}
		if i == 2 {
			break
		}
	}
	for i, address := range h.Linked {
		if i == 3 {
			break
		}
		found, page := s.try(ctx, address, false)
		if found == nil && page != nil {
			more := feed.Discover(page.Body, page.URL)
			if more.Whole == 0 && len(more.Named) == 0 && len(more.Linked) > 3 {
				continue // one for each subject, and none that stands for the site
			}
			for i, address := range append(more.Named, more.Linked...) {
				if found, _ = s.try(ctx, address, false); found != nil || i == 2 {
					break
				}
			}
		}
		if found != nil {
			return found
		}
	}
	return nil
}

// usual asks for the addresses where sites keep their feed, three at a time, and takes the first in their order.
func (s *search) usual(ctx context.Context, u *url.URL, root bool) *Found {
	addresses := feed.Usual(u, root)
	for len(addresses) > 0 {
		some := addresses[:min(3, len(addresses))]
		addresses = addresses[len(some):]
		all := make([]*Found, len(some))
		var wg sync.WaitGroup
		for i, address := range some {
			wg.Go(func() {
				_ = observe.Safely(func() error { all[i], _ = s.try(ctx, address, false); return nil })
			})
		}
		wg.Wait()
		for _, found := range all {
			if found != nil {
				return found
			}
		}
	}
	return nil
}

// noAnswer says whether err is a site that could not be reached, rather than one that answered or may not be asked.
func noAnswer(ctx context.Context, err error) bool {
	var status statusError
	var asks *LoginError
	return ctx.Err() == nil && !errors.As(err, &status) && !errors.As(err, &asks) && !errors.Is(err, ErrNoFeed) && !errors.Is(err, outbound.ErrRefused) &&
		!errors.Is(err, outbound.ErrTooLarge) && !errors.Is(err, outbound.ErrProxy)
}

// otherName is the address with "www." when it has none, and without it when it has: some sites answer to one only.
func otherName(u *url.URL) string {
	other := *u
	if rest, ok := strings.CutPrefix(u.Host, "www."); ok {
		other.Host = rest
	} else if strings.Count(u.Hostname(), ".") == 1 && strings.Trim(u.Hostname(), "0123456789.") != "" {
		other.Host = "www." + u.Host
	} else {
		return ""
	}
	return other.String()
}

// look asks for an address and reads the answer as a feed; found is nil when it is something else.
func (f *Fetcher) look(ctx context.Context, address string, login *outbound.Login, proxy bool) (a *outbound.Answer, found *Found, err error) {
	a, err = f.Client.Get(ctx, outbound.Request{URL: address, Accept: accept, Proxy: proxy, Login: login, Limit: feedLimit})
	if err != nil {
		return nil, nil, err
	}
	if err := asksLogin(a, login); err != nil {
		return nil, nil, err
	}
	switch {
	case a.Status == 404 || a.Status == 410:
		return nil, nil, ErrNoFeed
	case a.Status != 200:
		return nil, nil, statusError{a.Status, a.URL}
	}
	parsed, err := feed.Parse(a.Body, a.URL)
	if err != nil {
		return a, nil, nil //nolint:nilerr // not a feed: a page, for the caller to read
	}
	return a, &Found{URL: a.URL.String(), Title: titleOr(parsed.Title, a.URL), SiteURL: parsed.SiteURL, Feed: parsed, Proxy: proxy}, nil
}

func pageFound(at *url.URL, proxy bool, lists []feed.List) *Found {
	first := lists[0]
	return &Found{URL: at.String(), Title: titleOr(first.Feed.Title, at), SiteURL: at.String(), Feed: first.Feed, Proxy: proxy, List: first.Path, Lists: lists}
}

func titleOr(title string, u *url.URL) string {
	if title != "" {
		return title
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}
