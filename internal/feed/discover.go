package feed

import (
	"bytes"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Hints is what a web page says of the feeds of its site, each in the page's order.
type Hints struct {
	Title string
	// Named are the feeds it names in <link rel="alternate">: first that of this part of the site, such as the one of a
	// category on the category's page. Comments are those of comments, which stand for no site.
	Named, Comments []string
	// Linked are the links that seem to lead to a feed, or to a page that lists some, such as an "RSS" at its foot. On
	// a page that lists many, those of the whole site come first: Whole is how many they are.
	Linked []string
	Whole  int
	// Moved is the address the page sends a browser to at once, as one that only chooses a language.
	Moved string
	// Article says that the page is one article, not where a site lists them.
	Article bool
	// Sections are the links to where the site publishes, such as "Blog" or "News".
	Sections []string
}

// Discover reads the hints of a web page.
func Discover(page []byte, base *url.URL) Hints {
	var h Hints
	// Read runs no scripts, so what a page says in <noscript> is for it.
	doc, err := html.ParseWithOptions(bytes.NewReader(page), html.ParseOptionEnableScripting(false))
	if err != nil {
		return h
	}
	var whole []string
	add := func(to *[]string, href string) {
		// feed: is how some sites tell a browser to open their feed in a reader.
		if rest, ok := strings.CutPrefix(strings.TrimSpace(href), "feed:"); ok {
			if href = rest; strings.HasPrefix(rest, "//") {
				href = "https:" + rest
			}
		}
		if u := resolve(base, href); u != "" && u != base.String() && !slices.Contains(*to, u) {
			*to = append(*to, u)
		}
	}
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "title":
			if h.Title == "" && n.FirstChild != nil {
				h.Title = strings.TrimSpace(n.FirstChild.Data)
			}
		case "meta":
			if p := strings.ToLower(attr(n, "property")); p == "article:published_time" || p == "og:type" && strings.EqualFold(attr(n, "content"), "article") {
				h.Article = true
			}
			if m := refresh.FindStringSubmatch(attr(n, "content")); m != nil && h.Moved == "" && strings.EqualFold(attr(n, "http-equiv"), "refresh") {
				if u := resolve(base, m[1]); u != base.String() {
					h.Moved = u
				}
			}
		case "link": // in the body too: a stray element in the head ends it early, for a browser and for this parser
			if !strings.Contains(strings.ToLower(attr(n, "rel")), "alternate") || !feedTypes[strings.ToLower(strings.TrimSpace(attr(n, "type")))] {
				continue
			}
			if commentFeed.MatchString(attr(n, "href")) || commentFeed.MatchString(attr(n, "title")) {
				add(&h.Comments, attr(n, "href"))
			} else {
				add(&h.Named, attr(n, "href"))
			}
		case "a", "area":
			href := attr(n, "href")
			u, err := base.Parse(strings.TrimSpace(href))
			if err != nil {
				continue
			}
			name := strings.TrimSpace(text(n))
			switch {
			case feedPath.MatchString(u.Path) && u.Hostname() == base.Hostname(),
				feedHost.MatchString(u.Hostname()), u.Scheme == "feed",
				feedName.MatchString(name), feedName.MatchString(attr(n, "aria-label")), feedName.MatchString(attr(n, "title")):
				if wholeSite.MatchString(name) || wholeSite.MatchString(u.Path) {
					add(&whole, href)
				} else {
					add(&h.Linked, href)
				}
			case u.Hostname() != "" && sameSite(u.Hostname(), base.Hostname()) && section.MatchString(name):
				add(&h.Sections, href)
			}
		}
	}
	if part := strings.Trim(base.Path, "/"); part != "" {
		slices.SortStableFunc(h.Named, func(a, b string) int { return ofPart(b, part) - ofPart(a, part) })
	}
	h.Linked, h.Whole = append(whole, h.Linked...), len(whole)
	return h
}

// ofPart is 1 when a feed's address lies under this part of the site, and 0 when it does not.
func ofPart(address, part string) int {
	u, err := url.Parse(address)
	if err != nil || !strings.HasPrefix(strings.Trim(u.Path, "/"), part) {
		return 0
	}
	return 1
}

var feedTypes = map[string]bool{"application/rss+xml": true, "application/atom+xml": true, "application/feed+json": true,
	"application/json": true, "application/rdf+xml": true}

var (
	// feedPath is a path that speaks of a feed: /feed/, /rss-feeds, /static/ansa_rss.html, /news.rss, /rss/sport.
	feedPath = regexp.MustCompile(`(?i)/([^/]*[_.-])?(rss|rss2|atom|feeds?)([_.-][^/]*)?/?$|/(rss|feeds)/|/index\.(xml|rdf)$`)
	feedHost = regexp.MustCompile(`(?i)^(feeds?|rss)\d*\.`)
	feedName = regexp.MustCompile(`(?i)^\W*((rss|atom)([ -]feeds?)?|feeds?([ -](rss|atom))?)\W*$`)
	// commentFeed is the feed of the comments that a blog names beside its own.
	commentFeed = regexp.MustCompile(`(?i)/comments?/|\bcomment(s|i|aires|arios)?\b`)
	refresh     = regexp.MustCompile(`(?i)^\s*[0-3]\s*[;,]\s*url\s*=\s*['"]?([^'"]+)`)
	wholeSite   = regexp.MustCompile(`(?i)\b(home ?page|home|copertina|prima pagina|portada|top ?stories|latest|ultim'?ora|ultime|all|main|news|notizie|tutt[ie])\b`)
	section     = regexp.MustCompile(`(?i)^\W*((the |our |il |il nostro )?(blog|news|newsroom|articles|articoli|notizie|novità|posts|writing|essays|magazine|journal|podcast|episodes))\W*$`)
)

// OfComments says whether a feed holds the comments of a page and not the site's articles, as WordPress names them.
func (f *Feed) OfComments() bool { return commentsTitle.MatchString(f.Title) }

var commentsTitle = regexp.MustCompile(`(?i)^\s*(comments (on|for)\b|commenti (a|su|per)\b|commentaires (sur|pour)\b|kommentare (zu|für)\b|comentarios en\b)`)

// sameSite says whether two hosts are of one site: the same, or one under the other, "www." apart.
func sameSite(a, b string) bool {
	a, b = strings.TrimPrefix(strings.ToLower(a), "www."), strings.TrimPrefix(strings.ToLower(b), "www.")
	return a == b || strings.HasSuffix(a, "."+b) || strings.HasSuffix(b, "."+a)
}

// Outward are the addresses that the text of a page links to on other sites, in its order: not those of its menus, its
// head and its foot.
func Outward(page []byte, base *url.URL) []string {
	doc, err := html.Parse(bytes.NewReader(page))
	if err != nil {
		return nil
	}
	var out []string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode || n.Data != "a" || inFurniture(n) {
			continue
		}
		u, err := base.Parse(strings.TrimSpace(attr(n, "href")))
		if err != nil || u.Scheme != "http" && u.Scheme != "https" || sameSite(u.Hostname(), base.Hostname()) {
			continue
		}
		u.Fragment = ""
		out = append(out, u.String())
	}
	return out
}
