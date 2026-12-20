package feed

import (
	"bytes"
	"net/url"
	"strings"

	"golang.org/x/net/html"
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
