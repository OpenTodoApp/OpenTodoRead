package document

import (
	"archive/zip"
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// Chapter is an entry of the contents a book gives of itself. At is where it leads, as a link from the top of the book
// (/text/one.xhtml#p1), empty when it leads nowhere in it; Depth is how many entries it is under. Nothing in it is checked:
// content.CleanFile keeps those that lead to a place in the text.
type Chapter struct {
	Name  string
	Depth int
	At    string
}

// mostDeep bounds how far down a list is followed; what is shown is far less.
const mostDeep = 16

// chaptersOf reads a book's own list of chapters: the one of EPUB 3 (nav), or the older one (ncx).
func chaptersOf(z *zip.Reader, nav, older string) []Chapter {
	if nav != "" {
		if page, err := unpack(z, nav, 10<<20); err == nil {
			if doc, err := html.Parse(strings.NewReader("<body>" + bodyOf(string(page)))); err == nil {
				if all := navChapters(tocOf(doc), nav, 0); len(all) > 0 {
					return all
				}
			}
		}
	}
	var list struct {
		Points []navPoint `xml:"navMap>navPoint"`
	}
	if older == "" || readXML(z, older, &list) != nil {
		return nil
	}
	return ncxChapters(list.Points, older, 0)
}

// tocOf is the list of chapters of a page that may have others, as of its figures.
func tocOf(n *html.Node) *html.Node {
	if n.Type == html.ElementNode && n.Data == "nav" {
		for _, a := range n.Attr {
			if a.Key == "epub:type" {
				for _, kind := range strings.Fields(a.Val) {
					if kind == "toc" {
						return n
					}
				}
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if found := tocOf(c); found != nil {
			return found
		}
	}
	return nil
}

// navChapters reads the lists under n: each entry is a link, or only words above a list of its own.
func navChapters(n *html.Node, file string, depth int) []Chapter {
	if n == nil || depth > mostDeep {
		return nil
	}
	var all []Chapter
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if c.Data != "li" {
			if c.Data == "ol" || c.Data == "ul" {
				all = append(all, navChapters(c, file, depth)...)
			}
			continue
		}
		var name strings.Builder
		at := ""
		label(c, &name, &at)
		all = addChapter(all, Chapter{name.String(), depth, placeIn(file, at)}, func(under int) []Chapter { return navChapters(c, file, under) })
	}
	return all
}

// label reads the words of an entry and its first link, without the list under it.
func label(n *html.Node, name *strings.Builder, at *string) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case c.Type == html.TextNode:
			name.WriteString(c.Data)
		case c.Type != html.ElementNode || c.Data == "ol" || c.Data == "ul":
		default:
			for _, a := range c.Attr {
				if c.Data == "a" && a.Key == "href" && *at == "" {
					*at = a.Val
				}
			}
			label(c, name, at)
		}
	}
}

type navPoint struct {
	Label  string `xml:"navLabel>text"`
	Target struct {
		Src string `xml:"src,attr"`
	} `xml:"content"`
	Points []navPoint `xml:"navPoint"`
}

func ncxChapters(points []navPoint, file string, depth int) []Chapter {
	if depth > mostDeep {
		return nil
	}
	var all []Chapter
	for _, p := range points {
		all = addChapter(all, Chapter{p.Label, depth, placeIn(file, p.Target.Src)}, func(under int) []Chapter { return ncxChapters(p.Points, file, under) })
	}
	return all
}

// addChapter puts an entry and those under it at the end. One without a name leaves its place to those under it.
func addChapter(all []Chapter, c Chapter, under func(depth int) []Chapter) []Chapter {
	if c.Name = strings.Join(strings.Fields(c.Name), " "); c.Name == "" {
		return append(all, under(c.Depth)...)
	}
	return append(append(all, c), under(c.Depth+1)...)
}

// placeIn is a place in the book that a link of one of its files names; empty when it leads out of the book.
func placeIn(file, href string) string {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil || href == "" || u.Scheme != "" || u.Host != "" {
		return ""
	}
	to := (&url.URL{Path: "/" + file}).ResolveReference(u)
	return (&url.URL{Path: to.Path, Fragment: to.Fragment}).String()
}
