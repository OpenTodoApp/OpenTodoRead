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
<enclosure url="https://cdn.example.com/1.mp3" type="audio/mpeg" length="1"/></item>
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
		!a.Published.Equal(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)) || a.EnclosureType != "audio/mpeg" {
		t.Fatalf("%+v", a)
	}
	b := f.Items[1]
	if b.Title != "No title nor link here, only words." || !strings.HasPrefix(b.GUID, "sha256:") {
		t.Fatalf("%+v", b)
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

func TestDiscover(t *testing.T) {
	feeds, title := Discover([]byte(`<html><head><title> Blog </title>
<link rel="alternate" type="application/rss+xml" href="/rss.xml"><link rel="alternate" type="application/atom+xml" href="https://example.com/atom">
<link rel="alternate" type="application/rss+xml" href="/rss.xml"><link rel="stylesheet" href="/s.css"><link rel="alternate" href="javascript:x" type="application/rss+xml"></head>
<body><link rel="alternate" type="application/rss+xml" href="/late.xml"></body></html>`), base)
	if title != "Blog" || strings.Join(feeds, " ") != "https://example.com/rss.xml https://example.com/atom" {
		t.Fatalf("%q %v", title, feeds)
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
