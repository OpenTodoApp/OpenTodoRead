package feed

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

const newsPage = `<!doctype html><html><head><title>Harbour news</title><meta name="description" content="What moves at the quay"></head><body>
<header><nav class="menu"><ul><li><a href="/">Home</a></li><li><a href="/about">About us</a></li><li><a href="/boats">All the boats</a></li><li><a href="/contact">Contact</a></li></ul></nav></header>
<main><div class="cards">
<article class="post post-1 featured"><a href="/news/dredging"><img src="/1.jpg" alt=""></a><h2><a href="/news/dredging?utm_source=home#top">The dredging of the <em>north</em> channel starts</a></h2>
<time datetime="2026-12-20T08:00:00Z">20 Dec</time><p>For six weeks the ferries leave from the south quay, and the fishing boats go out an hour earlier.</p><a href="/news/dredging">Read more</a><a class="tag" href="/tag/works">Works</a></article>
<article class="post post-2"><a href="/news/auction"><img src="/2.jpg" alt=""></a><h2><a href="/news/auction">Who buys the fish at five in the morning</a></h2>
<span class="date">18 dicembre 2026</span><p>Short.</p><a href="/news/auction">Read more</a><a class="tag" href="/tag/fish">Fish</a></article>
<article class="post post-3"><a href="/news/2026/12/03/lights"><img src="/3.jpg" alt=""></a><h2><a href="/news/2026/12/03/lights">New lights on the breakwater</a></h2>
<a href="/news/2026/12/03/lights">Read more</a><a class="tag" href="/tag/safety">Safety</a></article>
</div></main>
<footer><a href="/privacy">Privacy</a> <a href="/terms">Terms of use</a> <a href="/jobs">Work with us</a> <a href="javascript:alert(1)">Cookies</a></footer></body></html>`

func at(t *testing.T, s string) *url.URL {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestListsOfAPage(t *testing.T) {
	base := at(t, "https://harbour.test/news")
	lists, err := Lists([]byte(newsPage), "text/html; charset=utf-8", base)
	if err != nil || len(lists) == 0 {
		t.Fatalf("%v %v", lists, err)
	}
	f := lists[0].Feed
	if f.Title != "Harbour news" || f.Description != "What moves at the quay" || f.SiteURL != base.String() || len(f.Items) != 3 {
		t.Fatalf("%+v", f)
	}
	first := f.Items[0]
	if first.Title != "The dredging of the north channel starts" || first.URL != "https://harbour.test/news/dredging" || first.GUID != first.URL ||
		first.Published.Format("2006-01-02") != "2026-12-20" || !strings.Contains(first.Content, "six weeks the ferries") {
		t.Errorf("the first article: %+v", first)
	}
	if d := f.Items[1].Published.Format("2006-01-02"); d != "2026-12-18" {
		t.Errorf("a date in words: %s", d)
	}
	if d := f.Items[2].Published.Format("2006-01-02"); d != "2026-12-03" {
		t.Errorf("a date in the address: %s", d)
	}
	for _, l := range lists {
		for _, it := range l.Feed.Items {
			if strings.Contains(it.URL, "about") || strings.Contains(it.URL, "terms") || !strings.HasPrefix(it.URL, "https://") {
				t.Errorf("%s proposes %s", l.Path, it.URL)
			}
		}
		// What is proposed is what following it reads.
		again, err := ParsePage([]byte(newsPage), "", base, l.Path)
		if err != nil || len(again.Items) != len(l.Feed.Items) || again.Items[0] != l.Feed.Items[0] {
			t.Errorf("%s reads %v %v", l.Path, again, err)
		}
	}
	// The path outlives a new article, one more class and another menu.
	changed := strings.NewReplacer(`<div class="cards">`, `<div class="cards wide"><article class="post post-4"><h2><a href="/news/storm">The storm that moved the buoys</a></h2></article>`,
		`class="menu"`, `class="menu-2"`).Replace(newsPage)
	if f, err := ParsePage([]byte(changed), "", base, lists[0].Path); err != nil || len(f.Items) != 4 || f.Items[0].Title != "The storm that moved the buoys" {
		t.Errorf("after a change: %+v %v", f, err)
	}
}

func TestAPageWithoutArticles(t *testing.T) {
	base := at(t, "https://harbour.test/login")
	for _, page := range []string{"", "<p>Hello</p>", `<div id="root"></div><script src="app.js"></script>`,
		`<nav><a href="/a">One</a><a href="/b">Two</a><a href="/c">Three</a><a href="/d">Four</a></nav>`, strings.Repeat("<div>", 5000)} {
		if lists, err := Lists([]byte(page), "", base); len(lists) != 0 {
			t.Errorf("%.40s: %v %v", page, lists, err)
		}
	}
	if _, err := ParsePage([]byte(newsPage), "", base, "h5 > a"); !errors.Is(err, ErrNoList) {
		t.Errorf("a list that is not there: %v", err)
	}
	for _, path := range []string{"", "a:has(b)", "a[", "> >", "a\\", strings.Repeat("a ", 200)} {
		if _, err := ParsePage([]byte(newsPage), "", base, path); !errors.Is(err, ErrPath) {
			t.Errorf("%q: %v", path, err)
		}
	}
}

func TestReadDate(t *testing.T) {
	for s, want := range map[string]string{"December 4, 2026": "2026-12-04", "Published Dec. 4th, 2026": "2026-12-04", "4 dicembre 2026": "2026-12-04",
		"2026-12-04": "2026-12-04", "4.12.2026": "2026-12-04", "1er août 2026": "", "14 août 2026": "2026-08-14", "3. Mai 2026": "2026-05-03",
		"5 de enero de 2026": "2026-01-05", "31 February 2026": "", "4/12/2026": "", "Version 3 of 2026": "", "Room 12, 2026": ""} {
		got := ""
		if d := readDate(s); !d.IsZero() {
			got = d.Format("2006-01-02")
		}
		if got != want {
			t.Errorf("%q is %q, want %q", s, got, want)
		}
	}
}

func TestLinkedFeeds(t *testing.T) {
	page := `<body><a href="/tag/feedback">Feedback</a><a href="https://other.test/rss.xml">RSS</a><a href="/novita/rss.xml">x</a><a href="/f">RSS feed</a><a href="/atom.xml">Atom</a></body>`
	got := Linked([]byte(page), at(t, "https://harbour.test/"))
	if strings.Join(got, " ") != "https://harbour.test/novita/rss.xml https://harbour.test/f" {
		t.Errorf("%v", got)
	}
}

func TestATitleIsNotItsLines(t *testing.T) {
	row := func(n, title, lines string) string {
		return `<li><div><a class="aQ_x9ZkT" href="/n/` + n + `">` + title + `</a></div><div><a href="/n/` + n + `"><p>` + lines + `</p></a></div></li>`
	}
	long := "What happened at the quay this week, told by those who were there when the crane moved."
	page := "<ul>" + row("1", "<p>The crane moves</p>", long) + row("2", "<h3>Ice on the slipway</h3>", long+" Again.") + row("3", "<p>A quiet night</p>", long+" Still.") + "</ul>"
	lists, err := Lists([]byte(page), "", at(t, "https://harbour.test/"))
	if err != nil || len(lists) != 1 {
		t.Fatalf("%v %v", lists, err)
	}
	for i, want := range []string{"The crane moves", "Ice on the slipway", "A quiet night"} {
		if it := lists[0].Feed.Items[i]; it.Title != want || !strings.Contains(it.Content, "told by those") {
			t.Errorf("%+v, want %q", it, want)
		}
	}
}
