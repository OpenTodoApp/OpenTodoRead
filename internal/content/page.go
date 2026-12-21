package content

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// noise is what a page has around its article: never part of it.
var noise = map[string]bool{"script": true, "style": true, "noscript": true, "template": true, "nav": true,
	"header": true, "footer": true, "aside": true, "form": true, "button": true, "select": true, "svg": true,
	"iframe": true, "dialog": true, "menu": true, "figure": true}

// noiseRoles are the ARIA roles of the same.
var noiseRoles = map[string]bool{"navigation": true, "banner": true, "contentinfo": true, "complementary": true,
	"search": true, "dialog": true, "alertdialog": true}

// Page is the plain text of the article in a web page, up to max characters, with paragraphs on their own lines: the
// text of the element whose paragraphs say the most, without menus, headers, footers, forms and scripts. contentType
// is the page's Content-Type, for its character set. Empty when the page has no paragraph to speak of.
func Page(page []byte, contentType string, max int) string {
	r, err := charset.NewReader(bytes.NewReader(page), contentType)
	if err != nil {
		return ""
	}
	doc, err := html.Parse(r)
	if err != nil {
		return ""
	}
	// Each paragraph gives its length to the element that holds it, and half to the one above: the article is the
	// element that collects the most.
	score := map[*html.Node]int{}
	var best *html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if isNoise(n) {
			return
		}
		if n.Type == html.ElementNode && (n.Data == "p" || n.Data == "pre" || n.Data == "blockquote") && n.Parent != nil {
			if l := utf8.RuneCountInString(strings.Join(strings.Fields(textOf(n)), " ")); l >= 25 {
				score[n.Parent] += l
				if best == nil || score[n.Parent] > score[best] {
					best = n.Parent
				}
				if up := n.Parent.Parent; up != nil {
					score[up] += l / 2
					if score[up] > score[best] {
						best = up
					}
				}
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if best == nil {
		return ""
	}
	var b strings.Builder
	var write func(*html.Node)
	write = func(n *html.Node) {
		if b.Len() > max*4 || isNoise(n) {
			return
		}
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
		case n.Type == html.ElementNode && blocks[n.Data]:
			b.WriteString("\n")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			write(c)
		}
		if n.Type == html.ElementNode && blocks[n.Data] {
			b.WriteString("\n")
		}
	}
	write(best)
	var lines []string
	for _, l := range strings.Split(b.String(), "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	return Shorten(strings.Join(lines, "\n"), max)
}

// isNoise says whether n is something around the article, or hidden.
func isNoise(n *html.Node) bool {
	if n.Type == html.CommentNode {
		return true
	}
	if n.Type != html.ElementNode {
		return false
	}
	if noise[n.Data] {
		return true
	}
	for _, a := range n.Attr {
		switch {
		case a.Key == "hidden", a.Key == "aria-hidden" && a.Val == "true", a.Key == "role" && noiseRoles[a.Val]:
			return true
		}
	}
	return false
}

// textOf is all the text under n, scripts and styles left out.
func textOf(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if isNoise(n) {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return b.String()
}
