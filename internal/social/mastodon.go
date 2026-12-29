package social

import (
	"cmp"
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
)

var mastodonFeed = regexp.MustCompile(`^/@([\w.-]{1,64})\.rss$`)

// MastodonName is the account whose feed is at u, as Mastodon writes the address; empty for another feed.
func MastodonName(u *url.URL) string {
	if m := mastodonFeed.FindStringSubmatch(u.Path); m != nil {
		return m[1]
	}
	return ""
}

func mastodonAPI(u *url.URL, path string, q url.Values) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/api/v1/accounts/" + path, RawQuery: q.Encode()}).String()
}

// MastodonWho is where the server of the feed at u says which number the account has.
func MastodonWho(u *url.URL) string {
	return mastodonAPI(u, "lookup", url.Values{"acct": {MastodonName(u)}})
}

var number = regexp.MustCompile(`^\w{1,40}$`)

// MastodonNumber reads the answer of MastodonWho.
func MastodonNumber(answer []byte) string {
	var a struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(answer, &a) != nil || !number.MatchString(a.ID) {
		return ""
	}
	return a.ID
}

// MastodonPosts is where to ask for the account's own posts: neither boosts nor what it answers to others.
func MastodonPosts(u *url.URL, id string) string {
	return mastodonAPI(u, id+"/statuses", url.Values{"exclude_replies": {"true"}, "exclude_reblogs": {"true"}, "limit": {"40"}})
}

// MastodonFollows is where to ask whom the account follows, eighty at a time. The next part is in the Link header.
func MastodonFollows(u *url.URL, id string) string {
	return mastodonAPI(u, id+"/following", url.Values{"limit": {"80"}})
}

type mastoAccount struct {
	Acct        string `json:"acct"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	URL         string `json:"url"`
}

type mastoStatus struct {
	ID          string       `json:"id"`
	URL         string       `json:"url"`
	URI         string       `json:"uri"`
	InReplyTo   string       `json:"in_reply_to_id"`
	CreatedAt   time.Time    `json:"created_at"`
	Sensitive   bool         `json:"sensitive"`
	Visibility  string       `json:"visibility"`
	Warning     string       `json:"spoiler_text"`
	Content     string       `json:"content"`
	Account     mastoAccount `json:"account"`
	Attachments []struct {
		Type        string `json:"type"`
		URL         string `json:"url"`
		Preview     string `json:"preview_url"`
		Description string `json:"description"`
	} `json:"media_attachments"`
	Card *struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Image       string `json:"image"`
	} `json:"card"`
	Poll *struct {
		Options []struct {
			Title string `json:"title"`
		} `json:"options"`
	} `json:"poll"`
	Quote *struct {
		Status *mastoStatus `json:"quoted_status"`
	} `json:"quote"`
}

// MastodonItems reads the posts of an account.
func MastodonItems(answer []byte) ([]feed.Item, error) {
	var all []mastoStatus
	if err := json.Unmarshal(answer, &all); err != nil {
		return nil, ErrNoAnswer
	}
	posts := make([]post, 0, len(all))
	// The feed names a post by its address, the network by a number.
	address := map[string]string{}
	for _, s := range all {
		address[s.ID] = cmp.Or(s.URL, s.URI)
	}
	for _, s := range all {
		if s.ID == "" || address[s.ID] == "" {
			continue
		}
		p := s.post(true)
		if s.InReplyTo != "" {
			p.parent = cmp.Or(address[s.InReplyTo], s.InReplyTo)
		}
		posts = append(posts, p)
	}
	return items(posts, true), nil
}

func (s mastoStatus) post(quotes bool) post {
	at := cmp.Or(s.URL, s.URI)
	words := s.Content
	if quotes && s.Quote != nil && s.Quote.Status != nil { // "RE: address", for who cannot show the quoted post
		words = quoteLine.ReplaceAllString(words, "")
	}
	p := post{id: at, url: at, name: s.Account.DisplayName, handle: cmp.Or(s.Account.Acct, s.Account.Username),
		text: html.UnescapeString(tag.ReplaceAllString(betweenParagraphs.Replace(words), "")), words: words, at: s.CreatedAt, warning: strings.TrimSpace(s.Warning)}
	if p.warning == "" && s.Sensitive {
		p.warning = sensitive
	}
	var b strings.Builder
	for _, a := range s.Attachments {
		switch a.Type {
		case "image":
			b.WriteString(picture(cmp.Or(a.URL, a.Preview), a.Description, ""))
		case "video", "gifv":
			b.WriteString(picture(a.Preview, a.Description, at))
		default: // sound, or a file the server does not know
			b.WriteString("<p>" + link(cmp.Or(a.URL, at), cmp.Or(a.Description, a.URL, at)) + "</p>")
		}
		if strings.TrimSpace(p.text) == "" {
			p.text = a.Description
		}
	}
	if s.Poll != nil {
		b.WriteString("<ul>")
		for _, o := range s.Poll.Options {
			b.WriteString("<li>" + html.EscapeString(o.Title) + "</li>")
		}
		b.WriteString("</ul>")
	}
	if s.Card != nil && len(s.Attachments) == 0 {
		b.WriteString(card(s.Card.URL, s.Card.Title, s.Card.Description, s.Card.Image))
	}
	if quotes && s.Quote != nil && s.Quote.Status != nil {
		b.WriteString(quoted(s.Quote.Status.post(false)))
	}
	p.media = b.String()
	return p
}

var (
	betweenParagraphs = strings.NewReplacer("</p>", " </p>", "<br", " <br")
	tag               = regexp.MustCompile(`<[^>]*>`)
	quoteLine         = regexp.MustCompile(`<p class="quote-inline">.*?</p>`)
)

// MastodonPeople reads the answer of MastodonFollows. left is how many have no feed that Read can tell from their
// address: accounts of networks that keep none.
func MastodonPeople(answer []byte) (people []Person, left int, err error) {
	var all []mastoAccount
	if json.Unmarshal(answer, &all) != nil || all == nil {
		return nil, 0, ErrNoAnswer
	}
	for _, a := range all {
		at, _ := url.Parse(a.URL)
		address := ""
		if at != nil && at.Scheme == "https" && at.Host != "" {
			address = feedOf(at)
		}
		if address == "" {
			left++
			continue
		}
		handle := a.Acct
		if !strings.Contains(handle, "@") {
			handle += "@" + at.Hostname()
		}
		people = append(people, Person{Name: cmp.Or(strings.TrimSpace(a.DisplayName), a.Username), Handle: "@" + handle, Feed: address, Page: a.URL})
	}
	return people, left, nil
}

var (
	mastodonPage = regexp.MustCompile(`^/@[\w.-]{1,64}$`)
	pixelfedPage = regexp.MustCompile(`^/([\w.-]{1,64})$`)
)

// feedOf is the feed of an account from its page: as Mastodon writes it, and Pixelfed.
func feedOf(page *url.URL) string {
	if m := pixelfedPage.FindStringSubmatch(page.Path); m != nil && strings.Contains(page.Host, "pixelfed") {
		return "https://" + page.Host + "/users/" + m[1] + ".atom"
	}
	if mastodonPage.MatchString(page.Path) {
		return "https://" + page.Host + page.Path + ".rss"
	}
	return ""
}
