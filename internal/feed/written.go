package feed

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"
)

// Addresses are the addresses in what a person pasted or in a file: a message with links, a list, the bookmarks of a
// browser. They come in their order, each once, as they are written. One without https:// counts only on a line of nothing
// but addresses, as "node.js" in a sentence is none.
func Addresses(text []byte) []string {
	var out []string
	given := map[string]bool{}
	add := func(address string) {
		if address != "" && len(address) <= 2048 && !given[address] {
			given[address] = true
			out = append(out, address)
		}
	}
	if pageLink.Match(text) {
		if doc, err := html.Parse(bytes.NewReader(text)); err == nil {
			for n := range doc.Descendants() {
				if n.Type == html.ElementNode && n.Data == "a" {
					if href := strings.TrimSpace(attr(n, "href")); fullAddress.FindString(href) == href {
						add(href)
					}
				}
			}
			return out
		}
	}
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(bullet.ReplaceAllString(line, ""))
		words := strings.FieldsFunc(line, func(r rune) bool { return strings.ContainsRune(" \t,;|", r) })
		if len(words) > 0 && !slices.ContainsFunc(words, func(w string) bool { return !alone.MatchString(w) }) {
			for _, w := range words {
				add(w)
			}
			continue
		}
		for _, found := range fullAddress.FindAllString(line, -1) {
			add(withoutEnd(found))
		}
	}
	return out
}

// withoutEnd is an address without the punctuation of the sentence it closes.
func withoutEnd(address string) string {
	for {
		short := strings.TrimRight(address, ".,;:!?'*_")
		if strings.HasSuffix(short, ")") && strings.Count(short, ")") > strings.Count(short, "(") {
			short = strings.TrimSuffix(short, ")")
		}
		// In a table the next column follows a comma.
		if i := strings.LastIndexByte(short, ','); i > 0 && !strings.ContainsAny(short[i:], "/=&.") {
			short = short[:i]
		}
		if short == address {
			return address
		}
		address = short
	}
}

var (
	pageLink    = regexp.MustCompile(`(?i)<a\s[^>]*href\s*=`)
	fullAddress = regexp.MustCompile(`(?i)(?:(?:feed|rss|podcast|pcast|itpc):(?://)?(?:https?://)?|https?://)[^\s<>"\]|]+`)
	bullet      = regexp.MustCompile(`^\s*(?:[-*•–—>]|\d{1,3}[.)])\s+`)
	// alone is a word that is an address all the same: a site, an account of Mastodon or Bluesky, a community.
	alone = regexp.MustCompile(`(?i)^(?:(?:(?:feed|rss|podcast|pcast|itpc):(?://)?|https?://)\S+|(?:[a-z0-9-]{1,63}\.)+[a-z]{2,24}(?::\d+)?(?:/\S*)?|@[\w.-]+@(?:[\w-]+\.)+[a-z]{2,24}|@(?:[\w-]+\.)+[a-z]{2,24}|/?[ru]/[\w-]{2,40}/?)$`)
)
