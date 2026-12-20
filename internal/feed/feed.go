// Package feed reads RSS (0.9x, 1.0 and 2.0), Atom and JSON Feed into one shape, and finds the feeds a web page names.
package feed

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"html"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
)

// Feed is what a source says about itself and its items.
type Feed struct {
	Title, SiteURL, Description string
	Items                       []Item
}

// Item is one article, episode or post.
type Item struct {
	// GUID tells this item from the others of the same feed, also when its address changes.
	GUID, URL, Title, Author string
	// Content is HTML as the feed gives it: not safe to show.
	Content   string
	Published time.Time
	// Enclosure is a file with the item, such as a podcast's episode.
	EnclosureURL, EnclosureType string
}

// ErrNotAFeed says that the body is not a feed this package reads.
var ErrNotAFeed = errors.New("not a feed")

// Parse reads body as a feed. base resolves relative addresses.
func Parse(body []byte, base *url.URL) (*Feed, error) {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")))
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return parseJSON(trimmed, base)
	}
	return parseXML(trimmed, base)
}

type xmlLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
	Text string `xml:",chardata"`
}

type xmlText struct {
	Type  string `xml:"type,attr"`
	Inner string `xml:",innerxml"`
	Text  string `xml:",chardata"`
}

// value is the text of an element: as HTML for Atom's xhtml, else its character data.
func (t xmlText) value() string {
	if t.Type == "xhtml" {
		return strings.TrimSpace(t.Inner)
	}
	return strings.TrimSpace(t.Text)
}

type xmlEntry struct {
	// RSS
	GUID        string    `xml:"guid"`
	Link        []xmlLink `xml:"link"`
	Title       xmlText   `xml:"title"`
	Description string    `xml:"description"`
	Encoded     string    `xml:"http://purl.org/rss/1.0/modules/content/ encoded"`
	PubDate     string    `xml:"pubDate"`
	DCDate      string    `xml:"http://purl.org/dc/elements/1.1/ date"`
	DCCreator   string    `xml:"http://purl.org/dc/elements/1.1/ creator"`
	Enclosure   struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"enclosure"`
	About string `xml:"http://www.w3.org/1999/02/22-rdf-syntax-ns# about,attr"`
	// Atom
	ID        string  `xml:"id"`
	Content   xmlText `xml:"content"`
	Summary   xmlText `xml:"summary"`
	Published string  `xml:"published"`
	Updated   string  `xml:"updated"`
	// RSS's author is text, Atom's has a name.
	Author []struct {
		Name string `xml:"name"`
		Text string `xml:",chardata"`
	} `xml:"author"`
}

func (e xmlEntry) author() string {
	if len(e.Author) == 0 {
		return ""
	}
	return firstOf(e.Author[0].Name, e.Author[0].Text)
}

type xmlFeed struct {
	XMLName xml.Name
	// RSS 2.0 has a channel with items; RSS 1.0 has items beside the channel; Atom has entries.
	Channel struct {
		Title       string     `xml:"title"`
		Link        []xmlLink  `xml:"link"`
		Description string     `xml:"description"`
		Items       []xmlEntry `xml:"item"`
	} `xml:"channel"`
	Items    []xmlEntry `xml:"item"`
	Title    xmlText    `xml:"title"`
	Subtitle xmlText    `xml:"subtitle"`
	Link     []xmlLink  `xml:"link"`
	Entries  []xmlEntry `xml:"entry"`
}

func parseXML(body []byte, base *url.URL) (*Feed, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict = false
	d.Entity = xml.HTMLEntity
	d.CharsetReader = charset.NewReaderLabel
	var x xmlFeed
	if err := d.Decode(&x); err != nil {
		return nil, ErrNotAFeed
	}
	f := &Feed{}
	switch strings.ToLower(x.XMLName.Local) {
	case "rss", "rdf":
		f.Title = clean(x.Channel.Title)
		f.SiteURL = resolve(base, rssLink(x.Channel.Link))
		f.Description = clean(x.Channel.Description)
		for _, e := range append(x.Channel.Items, x.Items...) {
			it := Item{URL: resolve(base, rssLink(e.Link)), Title: clean(e.Title.Text), Author: clean(firstOf(e.DCCreator, e.author())),
				Content: firstOf(e.Encoded, e.Description), Published: parseTime(firstOf(e.PubDate, e.DCDate)),
				EnclosureURL: resolve(base, e.Enclosure.URL), EnclosureType: e.Enclosure.Type}
			it.GUID = firstOf(strings.TrimSpace(e.GUID), e.About, it.URL)
			f.Items = append(f.Items, it)
		}
	case "feed":
		f.Title = clean(x.Title.value())
		f.SiteURL = resolve(base, atomLink(x.Link, "alternate"))
		f.Description = clean(x.Subtitle.value())
		for _, e := range x.Entries {
			it := Item{URL: resolve(base, atomLink(e.Link, "alternate")), Title: clean(e.Title.value()),
				Content: firstOf(e.Content.value(), e.Summary.value()), Published: parseTime(firstOf(e.Published, e.Updated))}
			it.Author = clean(e.author())
			if enc := atomLink(e.Link, "enclosure"); enc != "" {
				it.EnclosureURL = resolve(base, enc)
			}
			it.GUID = firstOf(strings.TrimSpace(e.ID), it.URL)
			f.Items = append(f.Items, it)
		}
	default:
		return nil, ErrNotAFeed
	}
	return finish(f), nil
}

type jsonFeed struct {
	Version     string `json:"version"`
	Title       string `json:"title"`
	HomePage    string `json:"home_page_url"`
	Description string `json:"description"`
	Items       []struct {
		ID            any    `json:"id"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		ContentHTML   string `json:"content_html"`
		ContentText   string `json:"content_text"`
		Summary       string `json:"summary"`
		DatePublished string `json:"date_published"`
		DateModified  string `json:"date_modified"`
		Authors       []struct {
			Name string `json:"name"`
		} `json:"authors"`
		Author *struct {
			Name string `json:"name"`
		} `json:"author"`
		Attachments []struct {
			URL      string `json:"url"`
			MimeType string `json:"mime_type"`
		} `json:"attachments"`
	} `json:"items"`
}

func parseJSON(body []byte, base *url.URL) (*Feed, error) {
	var j jsonFeed
	if err := json.Unmarshal(body, &j); err != nil || !strings.HasPrefix(j.Version, "https://jsonfeed.org/version/") {
		return nil, ErrNotAFeed
	}
	f := &Feed{Title: clean(j.Title), SiteURL: resolve(base, j.HomePage), Description: clean(j.Description)}
	for _, e := range j.Items {
		it := Item{URL: resolve(base, e.URL), Title: clean(e.Title), Published: parseTime(firstOf(e.DatePublished, e.DateModified))}
		switch {
		case e.ContentHTML != "":
			it.Content = e.ContentHTML
		case e.ContentText != "":
			it.Content = "<p>" + strings.ReplaceAll(html.EscapeString(e.ContentText), "\n\n", "</p><p>") + "</p>"
		default:
			it.Content = html.EscapeString(e.Summary)
		}
		if len(e.Authors) > 0 {
			it.Author = clean(e.Authors[0].Name)
		} else if e.Author != nil {
			it.Author = clean(e.Author.Name)
		}
		if len(e.Attachments) > 0 {
			it.EnclosureURL, it.EnclosureType = resolve(base, e.Attachments[0].URL), e.Attachments[0].MimeType
		}
		switch id := e.ID.(type) {
		case string:
			it.GUID = id
		case float64:
			it.GUID = strings.TrimSuffix(strings.TrimRight(json.Number(jsonNumber(id)).String(), "0"), ".")
		}
		it.GUID = firstOf(it.GUID, it.URL)
		f.Items = append(f.Items, it)
	}
	return finish(f), nil
}

func jsonNumber(f float64) string { b, _ := json.Marshal(f); return string(b) }

// finish gives every item a GUID, so that an item without id, link or title is still seen once.
func finish(f *Feed) *Feed {
	for i := range f.Items {
		it := &f.Items[i]
		if it.Title == "" {
			it.Title = summaryTitle(it.Content)
		}
		if it.GUID == "" {
			sum := sha256.Sum256([]byte(it.Title + "\x00" + it.Content))
			it.GUID = "sha256:" + hex.EncodeToString(sum[:12])
		}
	}
	return f
}

// summaryTitle is the start of the text, for posts without a title, as on social networks.
func summaryTitle(content string) string {
	text := strings.Join(strings.Fields(StripTags(content)), " ")
	if r := []rune(text); len(r) > 80 {
		return string(r[:79]) + "…"
	}
	return text
}

func rssLink(links []xmlLink) string {
	for _, l := range links {
		if l.Href == "" && strings.TrimSpace(l.Text) != "" {
			return strings.TrimSpace(l.Text) // RSS's own <link>, not an atom:link beside it
		}
	}
	return atomLink(links, "alternate")
}

func atomLink(links []xmlLink, rel string) string {
	for _, l := range links {
		r := l.Rel
		if r == "" {
			r = "alternate"
		}
		if r == rel && l.Href != "" {
			return l.Href
		}
	}
	return ""
}

func resolve(base *url.URL, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if base != nil {
		u = base.ResolveReference(u)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return u.String()
}

func firstOf(s ...string) string {
	for _, v := range s {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// clean is plain text from a title or name: tags out, entities read, spaces joined.
func clean(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(StripTags(html.UnescapeString(s)))), " ")
}

// StripTags removes what looks like a tag. It is for titles and summaries, never for safety.
func StripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>' && in:
			in = false
			b.WriteByte(' ')
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

var layouts = []string{time.RFC3339Nano, time.RFC3339, time.RFC1123Z, time.RFC1123, time.RFC850, time.ANSIC,
	"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST", "Mon, 02 Jan 2006 15:04 -0700", "2 Jan 2006 15:04:05 -0700",
	"Mon, 2 January 2006 15:04:05 MST", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04:05-0700", "2006-01-02"}

func parseTime(s string) time.Time {
	s = strings.TrimSpace(s)
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}
