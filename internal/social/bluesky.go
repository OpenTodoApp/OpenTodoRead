package social

import (
	"cmp"
	"encoding/json"
	"errors"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
)

// blueskyAPI is where Bluesky answers anybody, without an account.
const blueskyAPI = "https://public.api.bsky.app/xrpc/"

// ErrNoAnswer says that the network's answer is not one this package reads.
var ErrNoAnswer = errors.New("the network answered something else")

var (
	blueskyFeed   = regexp.MustCompile(`^/profile/([\w.:-]+)/rss/?$`)
	blueskyChosen = regexp.MustCompile(`^/profile/([\w.:-]+)/feed/([\w.~:-]+)/?$`)
)

// BlueskyActor is the account whose feed is at u; empty for another feed.
func BlueskyActor(u *url.URL) string {
	if strings.EqualFold(u.Hostname(), "bsky.app") {
		if m := blueskyFeed.FindStringSubmatch(u.Path); m != nil {
			return m[1]
		}
	}
	return ""
}

// BlueskyPosts is where to ask for the posts of the account whose feed is at u; empty for another feed.
func BlueskyPosts(u *url.URL) string {
	if a := BlueskyActor(u); a != "" {
		return blueskyAPI + "app.bsky.feed.getAuthorFeed?" + url.Values{"actor": {a}, "filter": {"posts_and_author_threads"}, "limit": {"60"}}.Encode()
	}
	return ""
}

// BlueskyChosen is where to ask for a feed that somebody made on Bluesky, whose page is at u: who keeps it, what it is
// (once who is known by their number) and its posts. Empty for another page.
func BlueskyChosen(u *url.URL) (actor, name string) {
	if strings.EqualFold(u.Hostname(), "bsky.app") {
		if m := blueskyChosen.FindStringSubmatch(u.Path); m != nil {
			return m[1], m[2]
		}
	}
	return "", ""
}

// BlueskyWho is where to ask which number an account's name stands for.
func BlueskyWho(actor string) string {
	return blueskyAPI + "com.atproto.identity.resolveHandle?" + url.Values{"handle": {actor}}.Encode()
}

// BlueskyNumber reads the answer of BlueskyWho.
func BlueskyNumber(answer []byte) string {
	var a struct {
		DID string `json:"did"`
	}
	_ = json.Unmarshal(answer, &a)
	return a.DID
}

// BlueskyChosenAsks are the addresses that say what a made feed is, and its posts.
func BlueskyChosenAsks(did, name string) (about, posts string) {
	at := "at://" + did + "/app.bsky.feed.generator/" + name
	return blueskyAPI + "app.bsky.feed.getFeedGenerator?" + url.Values{"feed": {at}}.Encode(),
		blueskyAPI + "app.bsky.feed.getFeed?" + url.Values{"feed": {at}, "limit": {"50"}}.Encode()
}

// BlueskyChosenAbout reads what a made feed is.
func BlueskyChosenAbout(answer []byte) (title, description, picture string) {
	var a struct {
		View struct {
			DisplayName, Description, Avatar string
		} `json:"view"`
	}
	_ = json.Unmarshal(answer, &a)
	return a.View.DisplayName, a.View.Description, a.View.Avatar
}

type bskyAuthor struct {
	DID         string `json:"did"`
	Handle      string `json:"handle"`
	DisplayName string `json:"displayName"`
}

type bskyRecord struct {
	Text      string      `json:"text"`
	CreatedAt time.Time   `json:"createdAt"`
	Facets    []bskyFacet `json:"facets"`
}

// bskyFacet makes a part of the text a link, a mention or a tag.
type bskyFacet struct {
	Index struct {
		ByteStart int `json:"byteStart"`
		ByteEnd   int `json:"byteEnd"`
	} `json:"index"`
	Features []struct {
		URI string `json:"uri"`
		DID string `json:"did"`
		Tag string `json:"tag"`
	} `json:"features"`
}

type bskyLabel struct {
	Val string `json:"val"`
}

type bskyPost struct {
	URI    string      `json:"uri"`
	Author bskyAuthor  `json:"author"`
	Record bskyRecord  `json:"record"`
	Embed  *bskyEmbed  `json:"embed"`
	Labels []bskyLabel `json:"labels"`
}

type bskyImage struct {
	Fullsize string `json:"fullsize"`
	Alt      string `json:"alt"`
}

type bskyEmbed struct {
	Images    []bskyImage `json:"images"`
	Items     []bskyImage `json:"items"` // a gallery's
	Playlist  string      `json:"playlist"`
	Thumbnail string      `json:"thumbnail"`
	Alt       string      `json:"alt"`
	External  *struct {
		URI, Title, Description, Thumb string
	} `json:"external"`
	Media *bskyEmbed `json:"media"`
	// Record is the quoted post, or holds it when the post has pictures too.
	Record *bskyQuoted `json:"record"`
}

type bskyQuoted struct {
	URI    string       `json:"uri"`
	Author bskyAuthor   `json:"author"`
	Value  *bskyRecord  `json:"value"`
	Embeds []*bskyEmbed `json:"embeds"`
	Labels []bskyLabel  `json:"labels"`
	Record *bskyQuoted  `json:"record"`
}

// BlueskyItems reads the posts of an answer, reposts left out: alone when all are of one account.
func BlueskyItems(answer []byte, alone bool) ([]feed.Item, error) {
	var a struct {
		Feed []struct {
			Post   bskyPost        `json:"post"`
			Reason json.RawMessage `json:"reason"`
			Reply  *struct {
				Parent bskyPost `json:"parent"`
			} `json:"reply"`
		} `json:"feed"`
	}
	if err := json.Unmarshal(answer, &a); err != nil || a.Feed == nil {
		return nil, ErrNoAnswer
	}
	var posts []post
	for _, f := range a.Feed {
		if len(f.Reason) > 0 && alone { // a repost, or the pinned post out of its place
			if !strings.Contains(string(f.Reason), "reasonPin") {
				continue
			}
		}
		p, ok := f.Post.post()
		if !ok || slices.ContainsFunc(posts, func(q post) bool { return q.id == p.id }) {
			continue
		}
		if f.Reply != nil {
			p.parent = f.Reply.Parent.URI
			if b, ok := f.Reply.Parent.post(); ok {
				p.before = &b
			}
		}
		posts = append(posts, p)
	}
	return items(posts, alone), nil
}

func (b bskyPost) post() (post, bool) {
	at := blueskyPage(b.URI)
	if at == "" {
		return post{}, false
	}
	p := post{id: b.URI, url: at, name: b.Author.DisplayName, handle: cmp.Or(b.Author.Handle, b.Author.DID),
		text: b.Record.Text, words: b.Record.html(), at: b.Record.CreatedAt, warning: warning(b.Labels)}
	if b.Author.Handle != "" { // as the network's own feed writes it
		p.url = strings.Replace(at, "/profile/"+b.Author.DID+"/", "/profile/"+b.Author.Handle+"/", 1)
	}
	p.media = b.Embed.html(p.url, true)
	if strings.TrimSpace(p.text) == "" {
		p.text = b.Embed.name()
	}
	return p, true
}

var postAt = regexp.MustCompile(`^at://(did:[\w.:%-]+)/app\.bsky\.feed\.post/([\w.~:-]+)$`)

func blueskyPage(uri string) string {
	if m := postAt.FindStringSubmatch(uri); m != nil {
		return "https://bsky.app/profile/" + m[1] + "/post/" + m[2]
	}
	return ""
}

// html is the text with its links, mentions and tags, whose places are counted in bytes.
func (r bskyRecord) html() string {
	facets := slices.Clone(r.Facets)
	slices.SortStableFunc(facets, func(a, b bskyFacet) int {
		return cmp.Compare(a.Index.ByteStart, b.Index.ByteStart)
	})
	var b strings.Builder
	last := 0
	for _, f := range facets {
		from, to := f.Index.ByteStart, f.Index.ByteEnd
		if from < last || to <= from || to > len(r.Text) || len(f.Features) == 0 {
			continue
		}
		address := ""
		switch x := f.Features[0]; {
		case x.URI != "":
			address = x.URI
		case x.DID != "":
			address = "https://bsky.app/profile/" + x.DID
		case x.Tag != "":
			address = "https://bsky.app/hashtag/" + url.PathEscape(x.Tag)
		default:
			continue
		}
		b.WriteString(html.EscapeString(r.Text[last:from]))
		b.WriteString(link(address, r.Text[from:to]))
		last = to
	}
	b.WriteString(html.EscapeString(r.Text[last:]))
	return paragraphs(b.String())
}

// html is what a post carries. A quoted post does not show what it quotes in turn.
func (e *bskyEmbed) html(at string, quotes bool) string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	for _, i := range append(slices.Clone(e.Images), e.Items...) {
		b.WriteString(picture(i.Fullsize, i.Alt, ""))
	}
	if e.Playlist != "" {
		b.WriteString(picture(e.Thumbnail, e.Alt, at))
	}
	if x := e.External; x != nil {
		b.WriteString(card(x.URI, x.Title, x.Description, x.Thumb))
	}
	b.WriteString(e.Media.html(at, false))
	if q := e.Record; q != nil && quotes {
		if q.Value == nil && q.Record != nil {
			q = q.Record
		}
		if page := blueskyPage(q.URI); page != "" && q.Value != nil {
			p := post{url: page, name: q.Author.DisplayName, handle: q.Author.Handle, words: q.Value.html(), warning: warning(q.Labels)}
			for _, in := range q.Embeds {
				p.media += in.html(page, false)
			}
			b.WriteString(quoted(p))
		}
	}
	return b.String()
}

// name is what to call a post without words.
func (e *bskyEmbed) name() string {
	if e == nil {
		return ""
	}
	names := []string{e.Alt}
	for _, i := range append(slices.Clone(e.Images), e.Items...) {
		names = append(names, i.Alt)
	}
	if e.External != nil {
		names = append(names, e.External.Title)
	}
	return cmp.Or(append(names, e.Media.name())...)
}

// The labels that Bluesky's own app covers a post for.
var covered = []string{"porn", "sexual", "nudity", "graphic-media", "gore", "sexual-figurative", "self-harm", "!warn"}

func warning(labels []bskyLabel) string {
	for _, l := range labels {
		if slices.Contains(covered, l.Val) {
			return cmp.Or(map[string]string{"!warn": sensitive, "porn": "Adult content", "sexual": "Sexual content",
				"nudity": "Nudity", "graphic-media": "Graphic media", "gore": "Graphic media",
				"sexual-figurative": "Sexual content", "self-harm": "Self-harm"}[l.Val], sensitive)
		}
	}
	return ""
}

const sensitive = "Sensitive content"

// BlueskyFollows is where to ask whom an account follows, a hundred at a time.
func BlueskyFollows(actor, after string) string {
	q := url.Values{"actor": {actor}, "limit": {"100"}}
	if after != "" {
		q.Set("cursor", after)
	}
	return blueskyAPI + "app.bsky.graph.getFollows?" + q.Encode()
}

// BlueskyPeople reads the answer of BlueskyFollows, and where the next part starts.
func BlueskyPeople(answer []byte) (people []Person, after string, err error) {
	var a struct {
		Follows []bskyAuthor `json:"follows"`
		Cursor  string       `json:"cursor"`
	}
	if json.Unmarshal(answer, &a) != nil || a.Follows == nil {
		return nil, "", ErrNoAnswer
	}
	for _, f := range a.Follows {
		if !strings.HasPrefix(f.DID, "did:") {
			continue
		}
		people = append(people, Person{Name: cmp.Or(strings.TrimSpace(f.DisplayName), f.Handle), Handle: "@" + f.Handle,
			Feed: "https://bsky.app/profile/" + f.DID + "/rss", Page: "https://bsky.app/profile/" + f.Handle})
	}
	return people, a.Cursor, nil
}
