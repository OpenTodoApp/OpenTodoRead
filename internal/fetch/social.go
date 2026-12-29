package fetch

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/social"
)

// answer is the body of a public answer of a network; nil when it gives none.
func (f *Fetcher) answer(ctx context.Context, address string, proxy bool) *outbound.Answer {
	if address == "" {
		return nil
	}
	a, err := f.Client.Get(ctx, outbound.Request{URL: address, Accept: "application/json", Proxy: proxy, Limit: feedLimit})
	if err != nil || a.Status != 200 {
		return nil
	}
	return a
}

// posts puts in a feed of Bluesky or Mastodon the posts as their network gives them: whole threads, quotes, pictures.
// Nothing older than the feed's own articles is added. A network that does not answer leaves the feed as it is.
func (f *Fetcher) posts(ctx context.Context, at *url.URL, parsed *feed.Feed, proxy bool) {
	var posts []feed.Item
	switch social.Network(at) {
	case "Bluesky":
		if a := f.answer(ctx, social.BlueskyPosts(at), proxy); a != nil {
			posts, _ = social.BlueskyItems(a.Body, true)
		}
	case "Mastodon":
		if who := f.answer(ctx, social.MastodonWho(at), proxy); who != nil {
			if id := social.MastodonNumber(who.Body); id != "" {
				if a := f.answer(ctx, social.MastodonPosts(at, id), proxy); a != nil {
					posts, _ = social.MastodonItems(a.Body)
				}
			}
		}
	}
	if len(posts) == 0 || len(parsed.Items) == 0 {
		return
	}
	var oldest time.Time
	for _, it := range parsed.Items {
		if oldest.IsZero() || !it.Published.IsZero() && it.Published.Before(oldest) {
			oldest = it.Published
		}
	}
	oldest = oldest.Truncate(time.Minute) // Bluesky's feed writes no seconds
	kept := posts[:0]
	for _, it := range posts {
		if !it.Published.Before(oldest) {
			kept = append(kept, it)
		}
	}
	if len(kept) > 0 {
		parsed.Items = kept
	}
}

// chosen reads a feed that somebody made on Bluesky, whose address is its page: the network writes no feed of it. It is
// nil for any other address.
func (f *Fetcher) chosen(ctx context.Context, address string, proxy bool) (*feed.Feed, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, nil //nolint:nilerr,nilnil // not such a page: the caller goes on, and says what is wrong
	}
	actor, name := social.BlueskyChosen(u)
	if actor == "" {
		return nil, nil //nolint:nilnil // as above
	}
	if !strings.HasPrefix(actor, "did:") {
		who := f.answer(ctx, social.BlueskyWho(actor), proxy)
		if who == nil {
			return nil, ErrNoFeed
		}
		if actor = social.BlueskyNumber(who.Body); actor == "" {
			return nil, ErrNoFeed
		}
	}
	about, posts := social.BlueskyChosenAsks(actor, name)
	a := f.answer(ctx, posts, proxy)
	if a == nil {
		return nil, ErrNoFeed
	}
	items, err := social.BlueskyItems(a.Body, false)
	if err != nil {
		return nil, err
	}
	made := &feed.Feed{SiteURL: address, Items: items}
	if a := f.answer(ctx, about, proxy); a != nil {
		made.Title, made.Description, made.Picture = social.BlueskyChosenAbout(a.Body)
	}
	return made, nil
}

// Follows are the accounts that a Bluesky or Mastodon account follows.
type Follows struct {
	Network string          `json:"network"`
	People  []social.Person `json:"people"`
	// Left are those of networks without a feed; More says that there are more than Read asks for.
	Left int  `json:"left"`
	More bool `json:"more"`
}

// ErrNoAccount says that the address is not of an account whose network tells whom it follows.
var ErrNoAccount = errors.New("not an account of Bluesky or Mastodon")

// ErrHidden says that the account does not show whom it follows.
var ErrHidden = errors.New("the account does not show whom it follows")

// mostPeople is how many accounts are asked for at most: it is thirteen questions on Mastodon.
const mostPeople = 1000

// Follows asks the network of an account whom it follows. address is written in any way that Find takes.
func (f *Fetcher) Follows(ctx context.Context, address string) (*Follows, error) {
	found, err := f.Find(ctx, address, "", nil)
	if err != nil {
		return nil, err
	}
	at, err := url.Parse(found.URL)
	if err != nil {
		return nil, ErrNoAccount
	}
	out := &Follows{Network: social.Network(at), People: []social.Person{}}
	switch out.Network {
	case "Bluesky":
		for after := ""; ; {
			a := f.answer(ctx, social.BlueskyFollows(social.BlueskyActor(at), after), found.Proxy)
			if a == nil {
				return nil, ErrNoAccount
			}
			people, next, err := social.BlueskyPeople(a.Body)
			if err != nil {
				return nil, err
			}
			out.People = append(out.People, people...)
			if next == "" || next == after || len(people) == 0 {
				break
			}
			if after = next; len(out.People) >= mostPeople {
				out.More = true
				break
			}
		}
	case "Mastodon":
		who := f.answer(ctx, social.MastodonWho(at), found.Proxy)
		if who == nil {
			return nil, ErrNoAccount
		}
		next := social.MastodonFollows(at, social.MastodonNumber(who.Body))
		for asked := map[string]bool{}; next != "" && !asked[next]; {
			// The next part is on the same server, or it is not the next part.
			if u, err := url.Parse(next); err != nil || u.Host != at.Host {
				break
			}
			if len(out.People) >= mostPeople {
				out.More = true
				break
			}
			asked[next] = true
			a := f.answer(ctx, next, found.Proxy)
			if a == nil {
				return nil, ErrNoAccount
			}
			people, left, err := social.MastodonPeople(a.Body)
			if err != nil {
				return nil, err
			}
			out.People, out.Left, next = append(out.People, people...), out.Left+left, a.Next
		}
	default:
		return nil, ErrNoAccount
	}
	if len(out.People) == 0 && out.Left == 0 {
		return nil, ErrHidden
	}
	return out, nil
}
