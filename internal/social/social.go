// Package social reads what Bluesky and Mastodon say of an account in their own public answers, which hold more than
// the feed they write of it: threads, quotes, pictures, content warnings, and whom the account follows.
package social

import (
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
)

// post is one post of either network. HTML in it is built or received, never safe to show as it is.
type post struct {
	id, parent, url, name, handle string
	// text is the post in plain words, for its title.
	text string
	// words and media are HTML: what is written, and the pictures, links and quoted posts under it.
	words, media string
	// warning is what the author, or the network, puts before the post.
	warning string
	at      time.Time
	// before is the post this one answers, as the network gives it with the post.
	before *post
}

// longest is how long after a post the next one of its thread still belongs to it. What comes later is news of its
// own: added to an article read days ago, nobody would see it.
const longest = 24 * time.Hour

// items puts the posts of each thread together, under the first. alone says that all posts are of one account: then a
// continuation whose beginning is not here is left out, because its beginning came before.
func items(posts []post, alone bool) []feed.Item {
	posts = posts[:min(len(posts), mostPosts)]
	at := make(map[string]int, len(posts))
	for i, p := range posts {
		at[p.id] = i
	}
	// before is the post that i goes on from, in the same thread and by the same person.
	before := func(i int) (int, bool) {
		j, ok := at[posts[i].parent]
		return j, ok && j != i && posts[j].handle == posts[i].handle && posts[i].at.Sub(posts[j].at) < longest
	}
	next := map[int][]int{}
	var first []int
	for i := len(posts) - 1; i >= 0; i-- { // the network's order is newest first
		if j, ok := before(i); ok {
			next[j] = append(next[j], i)
		} else {
			first = append(first, i)
		}
	}
	var all []feed.Item
	for n := len(first) - 1; n >= 0; n-- {
		p := posts[first[n]]
		if p.parent != "" {
			j, here := at[p.parent]
			switch {
			case here:
				p.before = &posts[j]
			case alone:
				continue
			}
		}
		var b strings.Builder
		if p.before != nil {
			b.WriteString(quotedShort(*p.before))
		}
		thread(&b, posts, next, first[n], map[int]bool{})
		it := feed.Item{GUID: p.id, URL: p.url, Title: title(p), Content: b.String(), Published: p.at, Base: p.url}
		if !alone {
			it.Author = byline(p)
		}
		all = append(all, it)
	}
	return all
}

func thread(b *strings.Builder, posts []post, next map[int][]int, i int, seen map[int]bool) {
	if seen[i] {
		return
	}
	seen[i] = true
	b.WriteString(posts[i].body())
	for _, j := range next[i] {
		thread(b, posts, next, j, seen)
	}
}

func (p post) body() string {
	if p.warning == "" {
		return p.words + p.media
	}
	return "<details><summary>" + html.EscapeString(p.warning) + "</summary>" + p.words + p.media + "</details>"
}

// mostPosts is how many posts of one answer are read, the newest: more than either network is asked for.
const mostPosts = 200

// longestBefore is the most bytes of a post put above the one that answers it.
const longestBefore = 32 << 10

// quotedShort is quoted, or only the start of a post that is far longer than posts are: every post of a list may answer
// the same one, and the articles would become many times what the server sent.
func quotedShort(p post) string {
	if len(p.url)+len(p.name)+len(p.handle) > longestBefore {
		return ""
	}
	if len(p.words)+len(p.media)+len(p.warning) > longestBefore {
		p.text, p.warning = start(p.text), start(p.warning)
		p.words, p.media, p.warning = "<p>"+html.EscapeString(title(p))+"</p>", "", ""
	}
	return quoted(p)
}

// start is enough of a text for title.
func start(s string) string {
	return strings.ToValidUTF8(s[:min(len(s), 1<<10)], "")
}

func byline(p post) string {
	name := strings.TrimSpace(p.name)
	if name == "" || name == p.handle {
		return "@" + p.handle
	}
	return name + " (@" + p.handle + ")"
}

// title is the start of the post. One with a warning is named by the warning: the list does not say what it hides.
func title(p post) string {
	text := p.text
	if p.warning != "" {
		text = p.warning
	}
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return byline(p)
	}
	if r := []rune(text); len(r) > 80 {
		return string(r[:79]) + "…"
	}
	return text
}

// quoted is a post inside another one.
func quoted(p post) string {
	return "<blockquote><p>" + link(p.url, byline(p)) + "</p>" + p.body() + "</blockquote>"
}

func link(address, text string) string {
	return `<a href="` + html.EscapeString(address) + `">` + html.EscapeString(text) + `</a>`
}

// picture is a picture with its description. to is where a press on it leads: a video plays on its own page.
func picture(src, alt, to string) string {
	if src == "" {
		return ""
	}
	img := `<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(alt) + `">`
	if to != "" {
		img = `<a href="` + html.EscapeString(to) + `">` + img + `</a>`
	}
	return "<figure>" + img + "</figure>"
}

// card is a page the post links to.
func card(address, name, about, image string) string {
	if address == "" {
		return ""
	}
	if strings.TrimSpace(name) == "" {
		name = address
	}
	out := picture(image, "", address) + "<p>" + link(address, name)
	if about = strings.TrimSpace(about); about != "" {
		out += "<br>" + html.EscapeString(about)
	}
	return out + "</p>"
}

// paragraphs is plain text as HTML. in is text already escaped.
func paragraphs(in string) string {
	in = strings.TrimSpace(strings.ReplaceAll(in, "\r\n", "\n"))
	if in == "" {
		return ""
	}
	return "<p>" + strings.ReplaceAll(blankLines.ReplaceAllString(in, "</p><p>"), "\n", "<br>") + "</p>"
}

var blankLines = regexp.MustCompile(`\n\s*\n`)

// Person is an account that another one follows.
type Person struct {
	Name   string `json:"name"`
	Handle string `json:"handle"`
	// Feed is what Read follows.
	Feed string `json:"url"`
	Page string `json:"siteUrl"`
}

// Network is the name of the network whose account the feed at u is of, as Bluesky and Mastodon write its address;
// empty for any other feed. Other servers that speak with Mastodon write theirs the same way.
func Network(u *url.URL) string {
	switch {
	case BlueskyActor(u) != "":
		return "Bluesky"
	case MastodonName(u) != "":
		return "Mastodon"
	}
	return ""
}
