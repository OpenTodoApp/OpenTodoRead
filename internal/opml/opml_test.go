package opml

import (
	"testing"
	"time"
)

func TestRoundTrip(t *testing.T) {
	in := []Entry{{URL: "https://a.example/feed", Title: "A & B", SiteURL: "https://a.example/"},
		{URL: "https://go.dev/blog/feed.atom", Title: "Go", Folder: "Tech"}, {URL: "https://c.example/rss", Title: "C", Folder: "Tech"}}
	out, err := Write("Mine", "", in, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(out)
	if err != nil || len(got) != 3 || got[0] != in[0] || got[1] != in[1] || got[2] != in[2] {
		t.Fatalf("%v %v\n%s", got, err, out)
	}
}

func TestNestedAndDuplicates(t *testing.T) {
	got, err := Parse([]byte(`<?xml version="1.0"?><opml version="1.0"><head/><body>
<outline text="Tech"><outline text="Go"><outline text="Blog" xmlUrl="https://go.dev/blog/feed.atom"/></outline></outline>
<outline text="Dup" xmlUrl="https://go.dev/blog/feed.atom"/></body></opml>`))
	if err != nil || len(got) != 1 || got[0].Folder != "Tech / Go" || got[0].Title != "Blog" {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := Parse([]byte("<html/>")); err != ErrNotOPML {
		t.Fatal(err)
	}
}
