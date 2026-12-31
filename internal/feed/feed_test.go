package feed

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

var base, _ = url.Parse("https://example.com/blog/feed.xml")

func TestRSS2(t *testing.T) {
	f, err := Parse([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:atom="http://www.w3.org/2005/Atom">
<channel><title>Ex &amp; Co</title><atom:link href="https://example.com/blog/feed.xml" rel="self"/><link>https://example.com/blog/</link>
<item><title>First</title><link>/blog/first</link><guid isPermaLink="false">a1</guid><pubDate>Sat, 19 Dec 2026 10:00:00 +0000</pubDate>
<description>short</description><content:encoded><![CDATA[<p>Long <b>text</b></p>]]></content:encoded><dc:creator>Ada</dc:creator>
<enclosure url="https://cdn.example.com/1.mp3" type="audio/mpeg" length="1"/><itunes:duration xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd">1:02:03</itunes:duration></item>
<item><description>&lt;p&gt;No title nor link here, only words.&lt;/p&gt;</description></item>
</channel></rss>`), base)
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Ex & Co" || f.SiteURL != "https://example.com/blog/" || len(f.Items) != 2 {
		t.Fatalf("%+v", f)
	}
	a := f.Items[0]
	if a.GUID != "a1" || a.URL != "https://example.com/blog/first" || a.Author != "Ada" || a.Content != "<p>Long <b>text</b></p>" ||
		!a.Published.Equal(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)) || a.EnclosureType != "audio/mpeg" || a.Seconds != 3723 {
		t.Fatalf("%+v", a)
	}
	b := f.Items[1]
	if b.Title != "No title nor link here, only words." || !strings.HasPrefix(b.GUID, "sha256:") {
		t.Fatalf("%+v", b)
	}
}

func TestSeconds(t *testing.T) {
	for d, want := range map[string]int{"3723": 3723, "62:03": 3723, "1:02:03": 3723, " 90.5 ": 90, "": 0, "about an hour": 0,
		"-5": 0, "NaN": 0, "1:2:3:4": 0, "1e99": 0, "600000:00:00": maxSeconds, "604800:00": maxSeconds} {
		if got := seconds(d); got != want {
			t.Errorf("%q: %d, want %d", d, got, want)
		}
	}
}

// An episode in Atom and in JSON Feed has its kind and its length too.
func TestEpisodesOfOtherFeeds(t *testing.T) {
	for _, body := range []string{
		`<feed xmlns="http://www.w3.org/2005/Atom"><entry><id>1</id><title>E</title><link rel="alternate" href="/e"/><link rel="enclosure" type="audio/ogg" href="/e.ogg"/></entry></feed>`,
		`{"version":"https://jsonfeed.org/version/1.1","title":"P","items":[{"id":"1","title":"E","attachments":[{"url":"/e.ogg","mime_type":"audio/ogg","duration_in_seconds":90}]}]}`,
	} {
		f, err := Parse([]byte(body), base)
		if err != nil {
			t.Fatal(err)
		}
		if e := f.Items[0]; e.EnclosureURL != "https://example.com/e.ogg" || e.EnclosureType != "audio/ogg" || (body[0] == '{' && e.Seconds != 90) {
			t.Errorf("%+v", e)
		}
	}
}

func TestAtom(t *testing.T) {
	f, err := Parse([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><title type="text">Atom</title>
<link rel="alternate" href="https://example.org/"/><link rel="self" href="https://example.org/atom"/>
<entry><id>tag:x,2026:1</id><title type="html">A &amp;lt;b&amp;gt;bold&amp;lt;/b&amp;gt; title</title><link href="https://example.org/1"/>
<updated>2026-12-18T08:00:00Z</updated><author><name>Bo</name></author>
<content type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml"><p>Hi</p></div></content></entry></feed>`), base)
	if err != nil {
		t.Fatal(err)
	}
	e := f.Items[0]
	if f.Title != "Atom" || f.SiteURL != "https://example.org/" || e.GUID != "tag:x,2026:1" || e.URL != "https://example.org/1" ||
		e.Author != "Bo" || !strings.Contains(e.Content, "<p>Hi</p>") || e.Title != "A bold title" || e.Published.Day() != 18 {
		t.Fatalf("%+v %+v", f, e)
	}
}

func TestRSS1AndCharset(t *testing.T) {
	f, err := Parse([]byte("<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n<rdf:RDF xmlns:rdf=\"http://www.w3.org/1999/02/22-rdf-syntax-ns#\" xmlns=\"http://purl.org/rss/1.0/\">"+
		"<channel><title>Caf\xe9</title><link>https://x.example/</link></channel>"+
		"<item rdf:about=\"https://x.example/1\"><title>Uno</title><link>https://x.example/1</link></item></rdf:RDF>"), base)
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Café" || len(f.Items) != 1 || f.Items[0].GUID != "https://x.example/1" {
		t.Fatalf("%+v", f)
	}
}

func TestJSONFeed(t *testing.T) {
	f, err := Parse([]byte(`{"version":"https://jsonfeed.org/version/1.1","title":"J","home_page_url":"https://j.example/",
"items":[{"id":42,"content_text":"one\n\ntwo","url":"https://j.example/42","date_published":"2026-12-01T00:00:00Z","authors":[{"name":"Cy"}]}]}`), base)
	if err != nil {
		t.Fatal(err)
	}
	it := f.Items[0]
	if it.GUID != "42" || it.Content != "<p>one</p><p>two</p>" || it.Author != "Cy" || it.Title != "one two" {
		t.Fatalf("%+v", it)
	}
}

func TestNotAFeed(t *testing.T) {
	for _, b := range []string{"<html><body>hi</body></html>", `{"a":1}`, "", "plain"} {
		if _, err := Parse([]byte(b), base); err != ErrNotAFeed {
			t.Errorf("%q: %v", b, err)
		}
	}
}

// Numeric ids stay apart: 1, 10 and 100 were all read as "1", and each new item replaced the first.
func TestJSONFeedNumericIDs(t *testing.T) {
	f, err := Parse([]byte(`{"version":"https://jsonfeed.org/version/1.1","items":[{"id":1,"title":"a"},{"id":10,"title":"b"},
		{"id":100,"title":"c"},{"id":2.5,"title":"d"},{"id":"x","title":"e"}]}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, it := range f.Items {
		got = append(got, it.GUID)
	}
	if strings.Join(got, ",") != "1,10,100,2.5,x" {
		t.Fatalf("ids %v", got)
	}
}

func TestAtomTextBaseAndZones(t *testing.T) {
	base, _ := url.Parse("https://site.example/feed.xml")
	f, err := Parse([]byte(`<feed xmlns="http://www.w3.org/2005/Atom" xml:base="https://blog.example/">
<title type="text">Fish &amp; chips</title>
<entry xml:base="posts/"><id>1</id><title>One</title><link href="one.html"/>
 <content type="text">2 &lt; 3 and &lt;b&gt;not bold&lt;/b&gt;</content><updated>2026-12-21T10:00:00Z</updated></entry>
<entry><id>2</id><title>Two</title><content type="html" xml:base="https://cdn.example/img/">&lt;img src="a.png"&gt;</content></entry>
<entry><id>3</id><title>Three</title><content src="https://blog.example/three" type="text/html"/></entry>
</feed>`), base)
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Fish & chips" {
		t.Errorf("title %q", f.Title)
	}
	one, two, three := f.Items[0], f.Items[1], f.Items[2]
	if one.URL != "https://blog.example/posts/one.html" || one.Content != "2 &lt; 3 and &lt;b&gt;not bold&lt;/b&gt;" {
		t.Errorf("text content and xml:base: %+v", one)
	}
	if two.Base != "https://cdn.example/img/" || two.Content != `<img src="a.png">` {
		t.Errorf("content's xml:base: %+v", two)
	}
	if three.URL != "https://blog.example/three" {
		t.Errorf("content src: %+v", three)
	}
	for in, want := range map[string]string{
		"Mon, 21 Dec 2026 10:00:00 EST": "2026-12-21T15:00:00Z",
		"Mon, 21 Dec 2026 10:00:00 PDT": "2026-12-21T17:00:00Z",
		"Mon, 21 Dec 2026 10:00:00 GMT": "2026-12-21T10:00:00Z",
		"Mon, 21 Dec 2026 10:00:00 CET": "2026-12-21T09:00:00Z",
		// A feed built from a page's own words (issue 323).
		`<span class="date-display-single">07.10.2026</span>`: "2026-10-07T00:00:00Z",
		"7.10.2026 - 18:30": "2026-10-07T18:30:00Z",
	} {
		if got := ParseTime(in).Format(time.RFC3339); got != want {
			t.Errorf("%s: %s, want %s", in, got, want)
		}
	}
}

// An episode's transcript is the file that says the most, in the podcast's language.
func TestTranscriptOfAnEpisode(t *testing.T) {
	tag := func(path, kind, more string) string {
		return `<podcast:transcript url="` + path + `" type="` + kind + `" ` + more + `/>`
	}
	for want, tags := range map[string]string{
		"https://example.com/e.vtt":  tag("/e.html", "text/html", "") + tag("/e.vtt", "text/vtt", "") + tag("/e.srt", "application/x-subrip", ""),
		"https://example.com/it.txt": tag("/en.vtt", "text/vtt", `language="en"`) + tag("/it.txt", "text/plain", `language="it"`),
		"https://example.com/en.vtt": tag("/en.vtt", "text/vtt", `language="en"`),
		"":                           tag("/e.pdf", "application/pdf", "") + tag("javascript:alert(1)", "text/vtt", ""),
	} {
		f, err := Parse([]byte(`<rss version="2.0" xmlns:podcast="https://podcastindex.org/namespace/1.0"><channel><title>P</title><language>it-IT</language><item><title>E</title>`+
			tags+`</item></channel></rss>`), base)
		if err != nil || f.Items[0].TranscriptURL != want {
			t.Errorf("%v: %q, want %q", err, f.Items[0].TranscriptURL, want)
		}
	}
}

func TestPictureOfAnItem(t *testing.T) {
	const rss = `<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>T</title><item><title>A</title>%s</item></channel></rss>`
	const atom = `<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/"><title>T</title><entry><id>1</id><title>A</title><content type="html">Words</content>%s</entry></feed>`
	for name, c := range map[string]struct{ feed, in, want string }{
		"none":                 {rss, "", ""},
		"a thumbnail":          {rss, `<media:thumbnail url="/a.jpg"/>`, "https://example.com/a.jpg"},
		"a content":            {rss, `<media:content url="https://example.com/a.jpg" medium="image"/>`, "https://example.com/a.jpg"},
		"not a film":           {rss, `<media:content url="https://example.com/a.mp4" medium="video"/>`, ""},
		"a film's thumbnail":   {rss, `<media:content url="https://example.com/a.mp4" type="video/mp4"><media:thumbnail url="https://example.com/a.jpg"/></media:content>`, "https://example.com/a.jpg"},
		"an enclosed picture":  {rss, `<enclosure url="https://example.com/a.jpg" type="image/jpeg"/>`, "https://example.com/a.jpg"},
		"an episode's":         {rss, `<itunes:image href="https://example.com/a.jpg"/>`, "https://example.com/a.jpg"},
		"a group, as YouTube":  {atom, `<media:group><media:thumbnail url="https://example.com/a.jpg"/></media:group>`, "https://example.com/a.jpg"},
		"Atom's words are not": {atom, `<media:content url="https://example.com/a.jpg" type="image/jpeg"/>`, "https://example.com/a.jpg"},
	} {
		f, err := Parse([]byte(strings.Replace(c.feed, "%s", c.in, 1)), base)
		if err != nil || len(f.Items) != 1 {
			t.Fatalf("%s: %v", name, err)
		}
		if got := f.Items[0].Picture; got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
		if c.feed == atom && f.Items[0].Content != "Words" {
			t.Errorf("%s: the text became %q", name, f.Items[0].Content)
		}
	}
	f, err := Parse([]byte(`{"version":"https://jsonfeed.org/version/1.1","title":"T","items":[{"id":"1","image":"/a.jpg"}]}`), base)
	if err != nil || f.Items[0].Picture != "https://example.com/a.jpg" {
		t.Errorf("JSON Feed: %v %+v", err, f)
	}
}

func TestPictureOfAFeed(t *testing.T) {
	for name, c := range map[string]struct{ body, want string }{
		"the podcast's cover before the site's logo": {`<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>P</title>
<image><url>https://p.example/small.png</url></image><itunes:image href="/cover.jpg"/></channel></rss>`, "/cover.jpg"},
		"the logo alone":  {`<rss><channel><title>P</title><image><url> https://p.example/small.png </url></image></channel></rss>`, "https://p.example/small.png"},
		"Atom":            {`<feed xmlns="http://www.w3.org/2005/Atom"><title>A</title><logo>/logo.png</logo></feed>`, "/logo.png"},
		"JSON Feed":       {`{"version":"https://jsonfeed.org/version/1.1","title":"J","icon":"/icon.png","items":[]}`, "/icon.png"},
		"none":            {`<rss><channel><title>P</title></channel></rss>`, ""},
		"not a web place": {`<rss><channel><title>P</title><image><url>javascript:alert(1)</url></image></channel></rss>`, ""},
	} {
		f, err := Parse([]byte(c.body), base)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := c.want
		if strings.HasPrefix(want, "/") {
			want = resolve(base, want)
		}
		if f.Picture != want {
			t.Errorf("%s: %q, not %q", name, f.Picture, want)
		}
	}
}
