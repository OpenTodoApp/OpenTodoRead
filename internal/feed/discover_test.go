package feed

import (
	"slices"
	"strings"
	"testing"
)

func TestDiscover(t *testing.T) {
	const home = "https://harbour.test/"
	for name, c := range map[string]struct {
		page                    string
		named, linked, sections []string
		comments                []string
		whole                   int
		moved                   string
	}{
		"named in the head": {
			page: `<html><head><title> Blog </title><link rel="alternate" type="application/rss+xml" href="/rss.xml">
				<link rel="alternate" type="application/atom+xml" href="https://example.com/atom"><link rel="alternate" type="application/rss+xml" href="/rss.xml">
				<link rel="stylesheet" href="/s.css"><link rel="alternate" href="javascript:x" type="application/rss+xml"><link rel="alternate" hreflang="it" href="/it"></head>`,
			named: []string{home + "rss.xml", "https://example.com/atom"}},
		"named in the body, as YouTube does": {
			page:  `<body><div><link rel="alternate" type="application/rss+xml" href="/late.xml"></div></body>`,
			named: []string{home + "late.xml"}},
		"comments apart": {
			page: `<link rel="alternate" type="application/rss+xml" title="Quay » Comments Feed" href="/c"><link rel="alternate" type="application/rss+xml" href="/comments/feed/">
				<link rel="alternate" type="application/rss+xml" href="/feed/">`,
			named: []string{home + "feed/"}, comments: []string{home + "c", home + "comments/feed/"}},
		"linked": {
			page: `<a href="/tag/feedback">Feedback</a><a href="https://feeds.other.test/quay">x</a><a href="/novita/rss.xml">x</a><a href="/f">RSS feed</a>
				<a href="feed://harbour.test/g">x</a><a href="https://other.test/news.rss">partner</a><a href="/s" title="RSS"></a>`,
			linked: []string{"https://feeds.other.test/quay", home + "novita/rss.xml", home + "f", "https://harbour.test/g", home + "s"}},
		"a page that lists many": {
			page:   `<a href="/rss/sport.xml">Sport</a><a href="/rss/homepage.xml">Tutto</a><a href="/rss/cultura.xml">Cultura</a>`,
			linked: []string{home + "rss/homepage.xml", home + "rss/sport.xml", home + "rss/cultura.xml"}, whole: 1},
		"where it publishes": {
			page:     `<a href="/prices">Prices</a><a href="https://blog.harbour.test/">Blog</a><a href="/news">Our news</a><a href="https://other.test/">News</a>`,
			sections: []string{"https://blog.harbour.test/", home + "news"}},
		"only a language to choose": {
			page:  `<head><script>go()</script><noscript><meta http-equiv="refresh" content="0; url='/en/'"></noscript></head>`,
			moved: home + "en/"},
		"a page that reloads itself": {page: `<meta http-equiv="refresh" content="300; url=/">`},
	} {
		h := Discover([]byte(c.page), at(t, home))
		if !slices.Equal(h.Named, c.named) || !slices.Equal(h.Comments, c.comments) || !slices.Equal(h.Linked, c.linked) || !slices.Equal(h.Sections, c.sections) || h.Moved != c.moved || c.whole > 0 && h.Whole != c.whole {
			t.Errorf("%s: %+v", name, h)
		}
	}
	category := `<link rel="alternate" type="application/rss+xml" href="/latest.rss"><link rel="alternate" type="application/rss+xml" href="/c/news/8.rss">`
	if h := Discover([]byte(category), at(t, home+"c/news/8")); h.Named[0] != home+"c/news/8.rss" {
		t.Errorf("the feed of the category is not first: %v", h.Named)
	}
	if h := Discover([]byte("<title> Quay </title>"), at(t, home)); h.Title != "Quay" {
		t.Errorf("title %q", h.Title)
	}
}

func TestKnown(t *testing.T) {
	for address, want := range map[string]string{
		"https://www.youtube.com/channel/UCHnyfMqiRRG1u-2MsSQLbXA/videos":     "https://www.youtube.com/feeds/videos.xml?channel_id=UCHnyfMqiRRG1u-2MsSQLbXA",
		"https://m.youtube.com/playlist?list=PLZHQObOWTQDNU6R1_67000Dx_ZCJB3": "https://www.youtube.com/feeds/videos.xml?playlist_id=PLZHQObOWTQDNU6R1_67000Dx_ZCJB3",
		"https://www.youtube.com/playlist?list=x%26y":                         "",
		"https://www.youtube.com/@veritasium":                                 "", // its page names it
		"https://old.reddit.com/r/golang/comments/1a/x/":                      "https://www.reddit.com/r/golang/.rss",
		"https://karpathy.medium.com/software-2-0-a64152b37c35":               "https://karpathy.medium.com/feed",
		"https://github.com/golang/go/blob/master/README.md":                  "https://github.com/golang/go/releases.atom",
		"https://mastodon.social/tags/rss":                                    "https://mastodon.social/tags/rss.rss",
		"https://www.nytimes.com/section/technology":                          "https://rss.nytimes.com/services/xml/rss/nyt/Technology.xml",
		"https://www.ansa.it/sito/notizie/tecnologia/tecnologia.shtml":        "https://www.ansa.it/sito/notizie/tecnologia/tecnologia_rss.xml",
		"https://www.reddit.com/r/programming/":                               "https://www.reddit.com/r/programming/.rss",
		"https://github.com/golang/go":                                        "https://github.com/golang/go/releases.atom",
		"https://github.com/golang/go/commits/master":                         "https://github.com/golang/go/commits/master.atom",
		"https://github.com/torvalds":                                         "https://github.com/torvalds.atom",
		"https://gitlab.com/inkscape/inkscape":                                "https://gitlab.com/inkscape/inkscape/-/releases.atom",
		"https://medium.com/@ev":                                              "https://medium.com/feed/@ev",
		"https://stackoverflow.com/questions/tagged/go":                       "https://stackoverflow.com/feeds/tag/go",
		"https://store.steampowered.com/app/1245620/ELDEN_RING/":              "https://store.steampowered.com/feeds/news/app/1245620",
		"https://pypi.org/project/requests/":                                  "https://pypi.org/rss/project/requests/releases.xml",
		"https://arxiv.org/list/cs.CL/recent":                                 "https://rss.arxiv.org/rss/cs.CL",
		"https://vimeo.com/channels/staffpicks":                               "https://vimeo.com/staffpicks/videos/rss",
		"https://www.repubblica.it/":                                          "https://www.repubblica.it/rss/homepage/rss2.0.xml",
		"https://www.repubblica.it/sport/":                                    "",
		"https://stripe.com/blog":                                             "https://stripe.com/blog/feed.rss",
		"https://notgithub.com/golang/go":                                     "",
	} {
		if got := Known(at(t, address)); got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
}

func TestPodcastsThatDoNotNameTheirFeed(t *testing.T) {
	if got := ApplePodcast(at(t, "https://podcasts.apple.com/us/podcast/radiolab/id152249110")); got != "https://itunes.apple.com/lookup?entity=podcast&id=152249110" {
		t.Error(got)
	}
	if got := ApplePodcast(at(t, "https://harbour.test/podcast/id152249110")); got != "" {
		t.Error(got)
	}
	if got := PodcastFeed([]byte(`{"resultCount":1,"results":[{"feedUrl":"https://feeds.example.com/r"}]}`)); got != "https://feeds.example.com/r" {
		t.Error(got)
	}
	if got := PodcastFeed([]byte(`{"results":[]}`)) + PodcastFeed([]byte("<html>")); got != "" {
		t.Error(got)
	}
	for page, want := range map[string]string{
		`<script>{"rss":"https:\/\/feeds.transistor.fm\/acquired"}</script> https://feeds.transistor.fm/acquired`: "https://feeds.transistor.fm/acquired",
		`https://feeds.a.test/one https://feeds.a.test/two`:                                                       "", // not known which
		`https://feedback.a.test/one`:                                                                             "",
	} {
		if got := InPage([]byte(page), at(t, "https://harbour.test/")); got != want {
			t.Errorf("%s: %q", page, got)
		}
	}
	if got := InPage([]byte(`"soundcloud:users:6780821"`), at(t, "https://soundcloud.com/theverge")); got != "https://feeds.soundcloud.com/users/soundcloud:users:6780821/sounds.rss" {
		t.Error(got)
	}
}

func TestAccount(t *testing.T) {
	for written, want := range map[string][2]string{
		"@Gargron@mastodon.social": {"https://mastodon.social/@Gargron", "https://mastodon.social/.well-known/webfinger?resource=acct%3AGargron%40mastodon.social"},
		"@Ada.bsky.social":         {"https://bsky.app/profile/ada.bsky.social", ""},
		"ada@example.com":          {},
		"@ada":                     {},
		"@ada@localhost":           {},
		"@ada@10.0.0.1":            {},
		"@ada@example.com:8080":    {},
		"@ada@example.com/feed":    {},
		"https://@ada@example.com": {},
	} {
		if page, asks := Account(written); page != want[0] || asks != want[1] {
			t.Errorf("%s: %q, %q", written, page, asks)
		}
	}
}

func TestAccountPage(t *testing.T) {
	const page = `{"links":[{"rel":"self","href":"https://a.example/users/ada"},{"rel":"http://webfinger.net/rel/profile-page","href":"%s"}]}`
	for answer, want := range map[string]string{
		strings.Replace(page, "%s", "https://social.a.example/@ada", 1): "https://social.a.example/@ada",
		strings.Replace(page, "%s", "file:///etc/passwd", 1):            "",
		"<p>Not found</p>": "",
	} {
		if got := AccountPage([]byte(answer)); got != want {
			t.Errorf("%s: %q", answer, got)
		}
	}
}
