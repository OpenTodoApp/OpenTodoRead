// Package content makes the HTML of a source safe to show: an allow-list of tags and attributes, links that open
// elsewhere without telling the source where from, and images that come through this server, so that no source learns
// who reads it and when.
package content

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	"golang.org/x/net/html"
)

// Signer signs image addresses, so that the image route is not an open proxy.
type Signer struct {
	Key []byte
	// Source, when set, is the source the images belong to, whose name and password they may need.
	Source string
}

// Of signs for the images of a source that is read with a name and a password.
func (s Signer) Of(source string) Signer { return Signer{Key: s.Key, Source: source} }

// Sign is the signature of an address, and of its source.
func (s Signer) Sign(u string) string {
	m := hmac.New(sha256.New, s.Key)
	m.Write([]byte(u))
	if s.Source != "" {
		m.Write([]byte("\n" + s.Source)) // no address holds a new line
	}
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:18])
}

// Valid says whether sig is the signature of u.
func (s Signer) Valid(u, sig string) bool { return hmac.Equal([]byte(s.Sign(u)), []byte(sig)) }

const imageRoute = "/api/v1/image"

// ImagePath is where the app asks for an image of a source.
func (s Signer) ImagePath(u string) string {
	path := imageRoute + "?u=" + url.QueryEscape(u) + "&s=" + s.Sign(u)
	if s.Source != "" {
		path += "&f=" + url.QueryEscape(s.Source)
	}
	return path
}

// Direct returns HTML that Clean made safe with its images at their own addresses again, for a reader that cannot ask
// this server for them.
func Direct(safe string) string {
	doc, err := html.Parse(strings.NewReader("<body>" + safe))
	if err != nil {
		return ""
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for i, a := range n.Attr {
			if a.Key != "src" && a.Key != largeKey {
				continue
			}
			if u, err := url.Parse(a.Val); err == nil && u.Path == imageRoute {
				n.Attr[i].Val = u.Query().Get("u")
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	var buf bytes.Buffer
	if body := find(doc, "body"); body != nil {
		for c := body.FirstChild; c != nil; c = c.NextSibling {
			_ = html.Render(&buf, c)
		}
	}
	return buf.String()
}

// viaImage is an address of ImagePath in HTML that Clean made safe.
var viaImage = regexp.MustCompile(`(src|poster|data-large)="/api/v1/image\?u=([^"&]*)&amp;s=([\w-]+)"`)

// Direct is HTML that Clean made safe with its images at their own addresses, for a reader that is not this app and
// cannot ask this server for them.
func (s Signer) Direct(safe string) string {
	return viaImage.ReplaceAllStringFunc(safe, func(attr string) string {
		m := viaImage.FindStringSubmatch(attr)
		u, err := url.QueryUnescape(m[2])
		if err != nil || !s.Valid(u, m[3]) || InFile.MatchString(u) {
			return m[1] + `=""`
		}
		return m[1] + `="` + html.EscapeString(u) + `"`
	})
}

var policy = func() *bluemonday.Policy {
	p := bluemonday.UGCPolicy()
	p.AllowElements("figure", "figcaption", "picture", "mark", "small", "sub", "sup", "details", "summary")
	p.AllowAttrs("datetime").OnElements("time")
	p.RequireNoReferrerOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowAttrs("data-language").Matching(regexp.MustCompile(`^[a-z0-9+#-]{1,20}$`)).OnElements("pre")
	p.AllowAttrs(largeKey).Matching(regexp.MustCompile(`^/api/v1/image\?`)).OnElements("img")
	p.AllowAttrs("data-gallery").Matching(regexp.MustCompile(`^$`)).OnElements("div")
	p.AllowNoAttrs().OnElements(mathElements...)
	p.AllowAttrs("display", "displaystyle", "scriptlevel", "mathvariant", "stretchy", "fence", "separator", "form", "lspace", "rspace",
		"accent", "accentunder", "linethickness", "columnalign", "rowalign", "columnspan", "rowspan", "largeop", "movablelimits", "symmetric",
		"minsize", "maxsize", "width", "height", "depth", "voffset").Matching(mathValue).OnElements(mathElements...)
	p.AllowAttrs("alttext").OnElements("math")
	return p
}()

// mathValue is a length, a word or a few of them: what the attributes of a formula are made of.
var mathValue = regexp.MustCompile(`^[\w.%+ -]{1,200}$`)

// MaxText is the most characters of plain text kept of an article, for search: the longest novels have three million.
const MaxText = 4_000_000

// toPlace is a link to a place of the same text, as CleanFile and placesIn write them.
var toPlace = regexp.MustCompile(`^#in-\d+$`)

// Clean returns the safe HTML of content, with relative addresses resolved against base and images through this
// server, and its plain text, up to MaxText characters.
func Clean(content string, base *url.URL, signer Signer) (safe, text string) {
	doc, err := html.Parse(strings.NewReader("<body>" + content))
	if err != nil {
		return "", ""
	}
	return clean(doc, base, signer)
}

// clean is Clean of a page already parsed, which it changes. A link to a place in the page itself (#in-1) stays one; those
// of a file CleanFile wrote.
func clean(doc *html.Node, base *url.URL, signer Signer) (safe, text string) {
	inFile := base != nil && InFile.MatchString(base.String())
	tidy(doc)
	if !inFile {
		placesIn(doc, base)
	}
	var plain strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode && plain.Len() < MaxText {
			plain.WriteString(n.Data)
			plain.WriteByte(' ')
		}
		if n.Type == html.ElementNode {
			kept := n.Attr[:0]
			for _, a := range n.Attr {
				switch {
				case a.Key == "srcset" || strings.HasPrefix(a.Key, "on") || a.Key == "style":
					continue // srcset would load images directly; scripts and styles are not shown
				case a.Key == "href" && toPlace.MatchString(a.Val):
				case a.Key == "href" || a.Key == "src" || a.Key == "poster" || a.Key == largeKey:
					u := absolute(base, a.Val)
					if u == "" {
						continue
					}
					if a.Key != "href" {
						u = signer.ImagePath(u)
					}
					a.Val = u
				}
				kept = append(kept, a)
			}
			n.Attr = kept
			if n.Data == "script" || n.Data == "style" || n.Data == "noscript" {
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	var buf bytes.Buffer
	if body := find(doc, "body"); body != nil {
		for c := body.FirstChild; c != nil; c = c.NextSibling {
			_ = html.Render(&buf, c)
		}
	}
	safe = strings.TrimSpace(policy.Sanitize(buf.String()))
	// The image route is relative: bluemonday keeps it, and the app's content policy allows only this server.
	return safe, Shorten(strings.Join(strings.Fields(plain.String()), " "), MaxText)
}

func find(n *html.Node, tag string) *html.Node {
	if n.Type == html.ElementNode && n.Data == tag {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, tag); f != nil {
			return f
		}
	}
	return nil
}

func absolute(base *url.URL, ref string) string {
	u, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return u.String()
	}
	return ""
}

// Shorten cuts s to at most max characters, at a space when there is one near the end.
func Shorten(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)[:max]
	if i := strings.LastIndexByte(string(r), ' '); i > max/2 {
		return string(r)[:i] + "…"
	}
	return string(r) + "…"
}

// Text is the plain text of HTML that Clean made safe, up to max characters, with block elements on their own lines.
func Text(safe string, max int) string {
	doc, err := html.Parse(strings.NewReader("<body>" + safe))
	if err != nil {
		return ""
	}
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if b.Len() > max*4 {
			return
		}
		switch {
		case n.Type == html.TextNode:
			b.WriteString(n.Data)
		case n.Type == html.ElementNode && blocks[n.Data]:
			b.WriteString("\n")
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	var lines []string
	for _, l := range strings.Split(b.String(), "\n") {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			lines = append(lines, l)
		}
	}
	return Shorten(strings.Join(lines, "\n"), max)
}

// smallest is the least width or height, in pixels, of a picture that stands for an article: a badge, an icon and the
// dot that counts readers are smaller.
const smallest = 120

// Picture is the address of the first picture in HTML that Clean made safe which can stand for the whole; empty when
// there is none. A picture that does not say its size counts; one behind a warning (<details>) does not.
func Picture(safe string) string {
	if !strings.Contains(safe, "<img") {
		return ""
	}
	z := html.NewTokenizer(strings.NewReader(safe))
	behind := 0
	for {
		switch z.Next() {
		case html.ErrorToken:
			return ""
		case html.EndTagToken:
			if t := z.Token(); t.Data == "details" {
				behind--
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			if t.Data == "details" {
				behind++
			}
			if t.Data != "img" || behind > 0 {
				continue
			}
			src, small := "", false
			for _, a := range t.Attr {
				switch a.Key {
				case "src":
					src = a.Val
				case "width", "height":
					n, err := strconv.Atoi(a.Val)
					small = small || (err == nil && n < smallest)
				}
			}
			if strings.HasPrefix(src, imageRoute+"?") && !small {
				return src
			}
		}
	}
}

var blocks = map[string]bool{"p": true, "div": true, "br": true, "li": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "blockquote": true, "pre": true, "tr": true, "section": true, "article": true}
