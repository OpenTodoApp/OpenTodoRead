package sitemap

import (
	"bytes"
	"compress/gzip"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestRead(t *testing.T) {
	const list = `<?xml version="1.0"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:image="http://www.google.com/schemas/sitemap-image/1.1">
<url><loc> https://a.example/one?x=1&amp;y=2 </loc><image:image><image:loc>https://a.example/p.png</image:loc></image:image></url>
<url><loc><![CDATA[https://a.example/two]]></loc></url></urlset>`
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	_, _ = w.Write([]byte(list))
	_ = w.Close()
	for _, body := range [][]byte{[]byte(list), z.Bytes(), []byte(list[:len(list)-9])} {
		pages, maps := Read(body, 1<<20)
		if strings.Join(pages, " ") != "https://a.example/one?x=1&y=2 https://a.example/two" || maps != nil {
			t.Fatalf("%q %q", pages, maps)
		}
	}
	if pages, _ := Read(z.Bytes(), 10); len(pages) != 0 {
		t.Fatalf("past the limit: %q", pages)
	}
	pages, maps := Read([]byte(`<sitemapindex><sitemap><loc>https://a.example/1.xml</loc></sitemap><sitemap><loc>https://a.example/2.xml</loc></sitemap></sitemapindex>`), 1<<20)
	if len(pages) != 0 || len(maps) != 2 {
		t.Fatalf("%q %q", pages, maps)
	}
	if pages, maps := Read([]byte("<html><body>no</body></html>"), 1<<20); pages != nil || maps != nil {
		t.Fatalf("%q %q", pages, maps)
	}
}

func TestLinks(t *testing.T) {
	got := Links([]byte(`<a href="/one">1</a> <A class=x HREF='two#part'>2</a> <a>no</a> <a href="mailto:a@b.c">m</a> <link href="/css"> <a href="http://b.example/3?a=1&amp;b=2">`), "https://a.example/blog/")
	if strings.Join(got, " ") != "https://a.example/one https://a.example/blog/two http://b.example/3?a=1&b=2" {
		t.Fatalf("%q", got)
	}
}

func TestRobots(t *testing.T) {
	r := ReadRobots([]byte("Sitemap: https://a.example/map.xml\nUser-agent: other\nDisallow: /\n\nUser-agent: a\nUser-agent: *\nDisallow: /private # not here\nAllow: /private/open\nDisallow: /*.pdf$\nDisallow: /*?s=\nCrawl-delay: 10\n"), "Reader")
	if len(r.Maps) != 1 || r.Delay != 10*time.Second {
		t.Fatalf("%+v", r)
	}
	for address, want := range map[string]bool{"/": true, "/a": true, "/private/x": false, "/private/open/x": true, "/x/y.pdf": false, "/x/y.pdf.html": true, "/a?s=1": false} {
		if u, _ := url.Parse("https://a.example" + address); r.Allows(u) != want {
			t.Errorf("%s: %v", address, !want)
		}
	}
	u, _ := url.Parse("https://a.example/a")
	if r := ReadRobots([]byte("User-agent: *\nDisallow:\n\nUser-agent: reader\nDisallow: /"), "Reader"); r.Allows(u) {
		t.Error("its own name")
	}
	if r := ReadRobots(nil, "Reader"); !r.Allows(u) || r.Delay != 0 {
		t.Error("none")
	}
}

// A site that means harm costs a bounded work: other readers' groups are not kept, and rules, maps and addresses end.
func TestBounds(t *testing.T) {
	var b strings.Builder
	for range 200_000 {
		b.WriteString("User-agent: other\n")
	}
	b.WriteString("User-agent: *\n")
	for range 200_000 {
		b.WriteString("Disallow: /*a*b\nSitemap: https://a.test/map.xml\n")
	}
	if r := ReadRobots([]byte(b.String()), "OpenTodoRead"); len(r.rules) != maxRules || len(r.Maps) != maxMaps {
		t.Fatalf("%d rules, %d maps", len(r.rules), len(r.Maps))
	}
	stars := ReadRobots([]byte("User-agent: *\n"+strings.Repeat("Disallow: /"+strings.Repeat("*a", 1000)+"b\n", maxRules)), "OpenTodoRead")
	size := 0
	for _, rule := range stars.rules {
		size += len(rule.path)
	}
	if size == 0 || size > maxRuled {
		t.Fatalf("rules of %d bytes", size)
	}
	long := "https://a.test/" + strings.Repeat("a", maxAddress)
	if pages, _ := Read([]byte("<urlset><url><loc>"+long+"</loc></url><url><loc>https://a.test/b</loc></url></urlset>"), 1<<20); len(pages) != 1 {
		t.Fatalf("pages %d", len(pages))
	}
	if got := Links([]byte(`<a href="`+long+`">x</a>`), "https://a.test/"); len(got) != 0 {
		t.Fatalf("links %d", len(got))
	}
}

func TestLike(t *testing.T) {
	for _, c := range []struct{ from, yes, no string }{
		{"https://a.example/2026/12/one https://a.example/2026/11/two https://other.example/x", "https://www.a.example/2009/01/old/", "https://a.example/about https://a.example/tag/2009/x https://b.example/2009/01/old"},
		{"https://a.example/2026/Dec/3/one/ https://a.example/2026/Nov/4/two/", "https://a.example/2003/Jun/4/old/", "https://a.example/tags/x/"},
		{"https://a.example/blog/one.html https://a.example/blog/two.html", "https://a.example/blog/v1.2.html", "https://a.example/blog/one https://a.example/shop/one.html https://a.example/blog/one.html?page=2"},
		{"https://a.example/go/1 https://a.example/rust/2 https://a.example/sql/3", "https://a.example/c/4", "https://a.example/c/d/4 https://a.example/"},
		{"https://a.example/p/1 https://a.example/p/2 https://a.example/p/3 https://a.example/book/x", "https://a.example/p/9", "https://a.example/book/y"},
		{"https://a.example/2026/12/one.html?utm_source=rss&utm_medium=rss https://a.example/2026/12/two.html", "https://a.example/2003/01/x.html", "https://a.example/2003/01/x.html?p=1"},
	} {
		a := Like(strings.Fields(c.from))
		for _, address := range strings.Fields(c.yes) {
			if u, _ := url.Parse(address); !a.Has(u) {
				t.Errorf("%s: not like %s", address, c.from)
			}
		}
		for _, address := range strings.Fields(c.no) {
			if u, _ := url.Parse(address); a.Has(u) {
				t.Errorf("%s: like %s", address, c.from)
			}
		}
	}
	if Like([]string{"https://a.example/", "nothing", "https://a.example/?p=3"}) != nil {
		t.Error("nothing to learn from")
	}
}
