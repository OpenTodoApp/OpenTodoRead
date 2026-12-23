package feed

import (
	"bytes"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Linked lists the feeds a web page seems to link to in its text, such as an "RSS" at its foot, for the sites that
// have a feed and do not name it where Discover looks: at most two.
func Linked(page []byte, base *url.URL) []string {
	p, err := readPage(page, "", base)
	if err != nil {
		return nil
	}
	var feeds []string
	for _, l := range p.links {
		u, err := url.Parse(l.url)
		if err != nil || u.Hostname() != base.Hostname() || len(feeds) == 2 || slices.Contains(feeds, l.url) {
			continue
		}
		if feedPath.MatchString(u.Path) || feedName.MatchString(attr(l.node, "aria-label")) || feedName.MatchString(attr(l.node, "title")) || feedName.MatchString(text(l.node)) {
			feeds = append(feeds, l.url)
		}
	}
	return feeds
}

var (
	feedPath = regexp.MustCompile(`(?i)/(rss|atom|feed|rss2|index)\.(xml|rss|atom|rdf|json)$|/(rss|atom|feed)/?$`)
	feedName = regexp.MustCompile(`(?i)^\W*((rss|atom)([ -]feed)?|feed[ -](rss|atom))\W*$`)
)

// Discover lists the feeds a web page names in <link rel="alternate">, in its order, and its title.
func Discover(page []byte, base *url.URL) (feeds []string, title string) {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil, ""
	}
	seen := map[string]bool{}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "title":
				if title == "" && n.FirstChild != nil {
					title = strings.TrimSpace(n.FirstChild.Data)
				}
			case "link":
				var rel, typ, href string
				for _, a := range n.Attr {
					switch strings.ToLower(a.Key) {
					case "rel":
						rel = strings.ToLower(a.Val)
					case "type":
						typ = strings.ToLower(strings.TrimSpace(a.Val))
					case "href":
						href = a.Val
					}
				}
				if strings.Contains(rel, "alternate") && (typ == "application/rss+xml" || typ == "application/atom+xml" ||
					typ == "application/feed+json" || typ == "application/json" || typ == "application/rdf+xml") {
					if u := resolve(base, href); u != "" && !seen[u] {
						seen[u] = true
						feeds = append(feeds, u)
					}
				}
			case "body":
				return // feeds are named in the head
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return feeds, title
}
