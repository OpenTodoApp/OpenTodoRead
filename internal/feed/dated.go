package feed

import (
	"bytes"
	"net/url"
	"regexp"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

var monthInPath = regexp.MustCompile(`/((?:19|20)\d\d)[/-](\d\d)/`)

// DateOf is when the article of a web page came out, for a page that does not say it to programs: by its address, by
// what the page shows first as a date or, at the last, by the month in its address. Zero when none says.
func DateOf(body []byte, contentType string, at *url.URL) time.Time {
	if m := dayInPath.FindStringSubmatch(at.Path + "/"); m != nil {
		if t := day(m[1], m[2], m[3]); !t.IsZero() {
			return t
		}
	}
	if r, err := charset.NewReader(bytes.NewReader(body), contentType); err == nil {
		if doc, err := html.Parse(r); err == nil {
			if t := dateIn(articleIn(doc), ""); !t.IsZero() {
				return t
			}
		}
	}
	if m := monthInPath.FindStringSubmatch(at.Path); m != nil {
		return day(m[1], m[2], "01")
	}
	return time.Time{}
}

// articleIn is the first article of a page, else its main part, else all of it.
func articleIn(doc *html.Node) *html.Node {
	for _, name := range []string{"article", "main", "body"} {
		for n := range doc.Descendants() {
			if n.Type == html.ElementNode && n.Data == name {
				return n
			}
		}
	}
	return doc
}
