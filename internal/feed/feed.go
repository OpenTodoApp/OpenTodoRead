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
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html/charset"

	"github.com/OpenTodoApp/OpenTodoRead/internal/transcript"
)

// Feed is what a source says about itself and its items.
type Feed struct {
	Title, SiteURL, Description string
	// Picture is the address of the feed's own picture: a podcast's cover.
	Picture string
	// Next is the address of the page of the feed with the older items, when the feed names one (RFC 5005, JSON Feed's
	// next_url).
	Next  string
	Items []Item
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
	// Seconds is how long the episode lasts, when the feed says.
	Seconds int
	// TranscriptURL is a file with what is said in the episode, when the feed names one that transcript.Read reads.
	TranscriptURL string
	// Base is the address relative addresses in Content are read against, when the feed says (Atom's xml:base);
	// empty means the item's URL.
	Base string
	// Picture is the address of the picture the feed gives with the item, outside its content.
	Picture string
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
	Base  string `xml:"http://www.w3.org/XML/1998/namespace base,attr"`
	Src   string `xml:"src,attr"`
	Inner string `xml:",innerxml"`
	Text  string `xml:",chardata"`
}

// value is the text of an element as HTML: Atom's xhtml as it is written, its "text" escaped (it is plain text, and
// a < in it is a character, not a tag), anything else as its character data.
func (t xmlText) value() string {
	switch t.Type {
	case "xhtml":
		return strings.TrimSpace(t.Inner)
	case "text":
		return html.EscapeString(strings.TrimSpace(t.Text))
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
	Duration string `xml:"duration"` // itunes:duration, whose namespace is written in several ways
	// Podcasting 2.0's podcast:transcript, one for each kind of file and language.
	Transcripts []xmlTranscript `xml:"transcript"`
	About       string          `xml:"http://www.w3.org/1999/02/22-rdf-syntax-ns# about,attr"`
	// The pictures of Media RSS (media:thumbnail, media:group) and of an episode (itunes:image).
	Thumbnails []xmlImage `xml:"thumbnail"`
	Groups     []xmlGroup `xml:"group"`
	Images     []xmlImage `xml:"image"`
	// Atom
	Base      string       `xml:"http://www.w3.org/XML/1998/namespace base,attr"`
	ID        string       `xml:"id"`
	Contents  []xmlContent `xml:"content"`
	Summary   xmlText      `xml:"summary"`
	Published string       `xml:"published"`
	Updated   string       `xml:"updated"`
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

// xmlContent is Atom's content, or Media RSS's: another namespace, and a file with the item rather than its text.
type xmlContent struct {
	XMLName xml.Name
	xmlText
	URL        string     `xml:"url,attr"`
	Medium     string     `xml:"medium,attr"`
	Thumbnails []xmlImage `xml:"thumbnail"`
}

type xmlImage struct {
	URL  string `xml:"url,attr"`
	Href string `xml:"href,attr"` // iTunes's
}

type xmlGroup struct {
	Contents   []xmlContent `xml:"content"`
	Thumbnails []xmlImage   `xml:"thumbnail"`
}

const mediaRSS = "http://search.yahoo.com/mrss"

func (c xmlContent) media() bool { return strings.TrimSuffix(c.XMLName.Space, "/") == mediaRSS }

// text is the entry's own content.
func (e xmlEntry) text() xmlText {
	for _, c := range e.Contents {
		if !c.media() {
			return c.xmlText
		}
	}
	return xmlText{}
}

// picture is the picture the feed gives with the entry: Media RSS's, a file that is one, or the episode's own.
func (e xmlEntry) picture(base *url.URL) string {
	var urls []string
	from := func(contents []xmlContent, thumbnails []xmlImage) {
		for _, c := range contents {
			if c.media() && (c.Medium == "image" || strings.HasPrefix(c.Type, "image/")) {
				urls = append(urls, c.URL)
			}
		}
		for _, c := range contents {
			for _, t := range c.Thumbnails {
				urls = append(urls, t.URL)
			}
		}
		for _, t := range thumbnails {
			urls = append(urls, t.URL)
		}
	}
	from(e.Contents, e.Thumbnails)
	for _, g := range e.Groups {
		from(g.Contents, g.Thumbnails)
	}
	if strings.HasPrefix(e.Enclosure.Type, "image/") {
		urls = append(urls, e.Enclosure.URL)
	}
	for _, i := range e.Images {
		urls = append(urls, i.Href)
	}
	return resolve(base, firstOf(urls...))
}

type xmlTranscript struct {
	URL      string `xml:"url,attr"`
	Type     string `xml:"type,attr"`
	Language string `xml:"language,attr"`
}

// transcriptOf is the transcript to read among those of an episode: in the podcast's language, or in one the feed does
// not name, and then of the kind that says the most.
func transcriptOf(all []xmlTranscript, language string, base *url.URL) string {
	best, most := "", 0
	for _, t := range all {
		n := transcript.Rank(t.Type)
		if n == 0 {
			continue
		}
		if t.Language == "" || mainLanguage(t.Language) == mainLanguage(language) {
			n += 10
		}
		if at := resolve(base, t.URL); at != "" && n > most {
			best, most = at, n
		}
	}
	return best
}

// mainLanguage is en for en-US.
func mainLanguage(l string) string {
	l, _, _ = strings.Cut(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(l), "_", "-")), "-")
	return l
}

// feedLogo is the picture of a feed: iTunes's, large, in an attribute, or RSS's own, small, in an element.
type feedLogo struct {
	Href string `xml:"href,attr"`
	URL  string `xml:"url"`
}

// cover is the largest picture a feed is likely to have.
func cover(all []feedLogo) string {
	var urls []string
	for _, i := range all {
		urls = append(urls, i.Href)
	}
	for _, i := range all {
		urls = append(urls, strings.TrimSpace(i.URL))
	}
	return firstOf(urls...)
}

type xmlFeed struct {
	XMLName xml.Name
	// RSS 2.0 has a channel with items; RSS 1.0 has items beside the channel; Atom has entries.
	Channel struct {
		Title       string     `xml:"title"`
		Link        []xmlLink  `xml:"link"`
		Description string     `xml:"description"`
		Language    string     `xml:"language"`
		Images      []feedLogo `xml:"image"`
		Items       []xmlEntry `xml:"item"`
	} `xml:"channel"`
	Items    []xmlEntry `xml:"item"`
	Base     string     `xml:"http://www.w3.org/XML/1998/namespace base,attr"`
	Title    xmlText    `xml:"title"`
	Subtitle xmlText    `xml:"subtitle"`
	Logo     string     `xml:"logo"`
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
		f.Picture = resolve(base, cover(x.Channel.Images))
		f.Next = resolve(base, older(x.Channel.Link))
		for _, e := range append(x.Channel.Items, x.Items...) {
			it := Item{URL: resolve(base, rssLink(e.Link)), Title: clean(e.Title.Text), Author: clean(firstOf(e.DCCreator, e.author())),
				Content: firstOf(e.Encoded, e.Description), Published: ParseTime(firstOf(e.PubDate, e.DCDate)),
				EnclosureURL: resolve(base, e.Enclosure.URL), EnclosureType: e.Enclosure.Type, Seconds: seconds(e.Duration),
				TranscriptURL: transcriptOf(e.Transcripts, x.Channel.Language, base), Picture: e.picture(base)}
			it.GUID = firstOf(strings.TrimSpace(e.GUID), e.About, it.URL)
			f.Items = append(f.Items, it)
		}
	case "feed":
		// xml:base, on the feed, an entry or its content, says what relative addresses below it are relative to.
		base = rebase(base, x.Base)
		f.Title = clean(x.Title.value())
		f.SiteURL = resolve(base, atomLink(x.Link, "alternate"))
		f.Description = clean(x.Subtitle.value())
		f.Picture = resolve(base, strings.TrimSpace(x.Logo))
		f.Next = resolve(base, older(x.Link))
		for _, e := range x.Entries {
			entry := rebase(base, e.Base)
			body := e.text()
			it := Item{URL: resolve(entry, atomLink(e.Link, "alternate")), Title: clean(e.Title.value()),
				Content: firstOf(body.value(), e.Summary.value()), Published: ParseTime(firstOf(e.Published, e.Updated)), Picture: e.picture(entry)}
			if it.URL == "" && body.Src != "" { // content elsewhere: that is the article
				it.URL = resolve(entry, body.Src)
			}
			if c := rebase(entry, body.Base); c != base && c != nil {
				it.Base = c.String()
			}
			it.Author = clean(e.author())
			for _, l := range e.Link {
				if l.Rel == "enclosure" && l.Href != "" {
					it.EnclosureURL, it.EnclosureType, it.Seconds = resolve(entry, l.Href), l.Type, seconds(e.Duration)
					break
				}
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
	Icon        string `json:"icon"`
	Next        string `json:"next_url"`
	Items       []struct {
		ID            any    `json:"id"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		ContentHTML   string `json:"content_html"`
		ContentText   string `json:"content_text"`
		Summary       string `json:"summary"`
		Image         string `json:"image"`
		Banner        string `json:"banner_image"`
		DatePublished string `json:"date_published"`
		DateModified  string `json:"date_modified"`
		Authors       []struct {
			Name string `json:"name"`
		} `json:"authors"`
		Author *struct {
			Name string `json:"name"`
		} `json:"author"`
		Attachments []struct {
			URL      string  `json:"url"`
			MimeType string  `json:"mime_type"`
			Seconds  float64 `json:"duration_in_seconds"`
		} `json:"attachments"`
	} `json:"items"`
}

func parseJSON(body []byte, base *url.URL) (*Feed, error) {
	var j jsonFeed
	if err := json.Unmarshal(body, &j); err != nil || !strings.HasPrefix(j.Version, "https://jsonfeed.org/version/") {
		return nil, ErrNotAFeed
	}
	f := &Feed{Title: clean(j.Title), SiteURL: resolve(base, j.HomePage), Description: clean(j.Description), Picture: resolve(base, j.Icon), Next: resolve(base, j.Next)}
	for _, e := range j.Items {
		it := Item{URL: resolve(base, e.URL), Title: clean(e.Title), Published: ParseTime(firstOf(e.DatePublished, e.DateModified)), Picture: resolve(base, firstOf(e.Image, e.Banner))}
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
			it.Seconds = int(min(max(e.Attachments[0].Seconds, 0), maxSeconds))
		}
		switch id := e.ID.(type) {
		case string:
			it.GUID = id
		case float64:
			it.GUID = strconv.FormatFloat(id, 'f', -1, 64)
		}
		it.GUID = firstOf(it.GUID, it.URL)
		f.Items = append(f.Items, it)
	}
	return finish(f), nil
}

// maxSeconds is the longest an episode may say it lasts: a week.
const maxSeconds = 7 * 24 * 3600

// seconds reads how long an episode lasts: seconds, MM:SS or HH:MM:SS. 0 when it is none of them.
func seconds(d string) int {
	n := 0
	parts := strings.Split(strings.TrimSpace(d), ":")
	if len(parts) > 3 {
		return 0
	}
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil || !(v >= 0 && v <= maxSeconds) {
			return 0
		}
		n = n*60 + int(v)
	}
	return min(n, maxSeconds)
}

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

// older is where the older items are: the archive before this document, or the next page of a feed in pages.
func older(links []xmlLink) string {
	return firstOf(atomLink(links, "prev-archive"), atomLink(links, "next"))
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

// rebase is base with xml:base applied, when there is one that reads as an http(s) address.
func rebase(base *url.URL, xmlBase string) *url.URL {
	if r := resolve(base, xmlBase); r != "" {
		if u, err := url.Parse(r); err == nil {
			return u
		}
	}
	return base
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
	"Mon, 2 January 2006 15:04:05 MST", "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04:05-0700", "2006-01-02",
	"2.1.2006", "2.1.2006 15:04", "2.1.2006 - 15:04"}

// zones are the abbreviations feeds write for a time zone (RFC 822 names them), with their offset in hours. Go reads
// an abbreviation it does not know as UTC; these are corrected.
var zones = map[string]int{"UT": 0, "GMT": 0, "Z": 0, "EST": -5, "EDT": -4, "CST": -6, "CDT": -5, "MST": -7, "MDT": -6,
	"PST": -8, "PDT": -7, "CET": 1, "CEST": 2, "BST": 1, "IST": 5, "JST": 9, "AEST": 10, "AEDT": 11}

// ParseTime reads a moment written as feeds and programs write it; zero for anything else.
func ParseTime(s string) time.Time {
	if strings.Contains(s, "<") { // some sites write the markup of their page around it
		s = StripTags(s)
	}
	s = strings.TrimSpace(s)
	for _, l := range layouts {
		t, err := time.Parse(l, s)
		if err != nil {
			continue
		}
		if name, offset := t.Zone(); offset == 0 {
			if h, ok := zones[name]; ok && h != 0 {
				t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.FixedZone(name, h*3600))
			}
		}
		return t.UTC()
	}
	return time.Time{}
}
