package feed

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
)

// Known is the feed that a well-known platform keeps for the page at u, from the address alone; empty when there is
// none to tell. Only platforms that do not name it in the page, or often refuse the page, are here: a site that names
// its feed needs no rule.
func Known(u *url.URL) string {
	host := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), "m."), "old.")
	path := "/" + strings.Trim(u.Path, "/")
	if host == "youtube.com" && path == "/playlist" && youtubeList.MatchString(u.Query().Get("list")) {
		return "https://www.youtube.com/feeds/videos.xml?playlist_id=" + u.Query().Get("list")
	}
	if at := newspapers[host+strings.TrimSuffix(path, "/")]; at != "" {
		return at
	}
	if name, ok := strings.CutSuffix(host, ".medium.com"); ok && name != "" {
		return "https://" + host + "/feed"
	}
	if m := timesSection.FindStringSubmatch(path); host == "nytimes.com" && m != nil {
		return "https://rss.nytimes.com/services/xml/rss/nyt/" + strings.ToUpper(m[1][:1]) + m[1][1:] + ".xml"
	}
	if tagPage.MatchString(path) { // Mastodon, on any server
		return "https://" + u.Host + path + ".rss"
	}
	for _, k := range known {
		if k.host == host {
			if m := k.path.FindStringSubmatchIndex(path); m != nil {
				return string(k.path.ExpandString(nil, k.feed, path, m))
			}
		}
	}
	return ""
}

var timesSection = regexp.MustCompile(`^/section/(arts|books|business|health|movies|politics|science|sports|technology|travel|world)$`)

var tagPage = regexp.MustCompile(`^/tags/\w+$`)

var youtubeList = regexp.MustCompile(`^[\w-]{10,60}$`)

var known = []struct {
	host string
	path *regexp.Regexp
	feed string
}{
	{"youtube.com", regexp.MustCompile(`^/channel/(UC[\w-]{22})(/.*)?$`), "https://www.youtube.com/feeds/videos.xml?channel_id=$1"},
	{"reddit.com", regexp.MustCompile(`^/(r|u|user)/([\w-]+)(/.*)?$`), "https://www.reddit.com/$1/$2/.rss"},
	{"github.com", regexp.MustCompile(`^/([\w.-]+)/([\w.-]+)(/releases)?$`), "https://github.com/$1/$2/releases.atom"},
	{"github.com", regexp.MustCompile(`^/([\w.-]+)/([\w.-]+)/(tags|commits)(/.*)?$`), "https://github.com/$1/$2/$3$4.atom"},
	{"github.com", regexp.MustCompile(`^/([\w.-]+)/([\w.-]+)/(?:releases|blob|tree|issues|pulls?|discussions|wiki|actions|security)(?:/.*)?$`), "https://github.com/$1/$2/releases.atom"},
	{"github.com", regexp.MustCompile(`^/([\w-]+)$`), "https://github.com/$1.atom"},
	{"codeberg.org", regexp.MustCompile(`^/([\w.-]+)/([\w.-]+)(?:/releases)?$`), "https://codeberg.org/$1/$2/releases.rss"},
	{"gitlab.com", regexp.MustCompile(`^/([\w.-]+(?:/[\w.-]+)+?)(?:/-/releases)?$`), "https://gitlab.com/$1/-/releases.atom"},
	{"medium.com", regexp.MustCompile(`^/(@?[\w.-]+)$`), "https://medium.com/feed/$1"},
	{"stackoverflow.com", regexp.MustCompile(`^/questions/tagged/([\w.+#-]+)$`), "https://stackoverflow.com/feeds/tag/$1"},
	{"store.steampowered.com", regexp.MustCompile(`^/(?:app|news/app)/(\d+)(/.*)?$`), "https://store.steampowered.com/feeds/news/app/$1"},
	{"steamcommunity.com", regexp.MustCompile(`^/(?:app|games)/(\d+)(/.*)?$`), "https://store.steampowered.com/feeds/news/app/$1"},
	{"substack.com", regexp.MustCompile(`^/@(\w+)$`), "https://$1.substack.com/feed"},
	{"dev.to", regexp.MustCompile(`^/t/(\w+)$`), "https://dev.to/feed/tag/$1"},
	{"dailymotion.com", regexp.MustCompile(`^/(\w[\w.-]*)$`), "https://www.dailymotion.com/rss/user/$1"},
	{"bbc.com", regexp.MustCompile(`^/news/(business|entertainment_and_arts|health|politics|science_and_environment|technology|uk|world)$`), "https://feeds.bbci.co.uk/news/$1/rss.xml"},
	{"bbc.co.uk", regexp.MustCompile(`^/news/(business|entertainment_and_arts|health|politics|science_and_environment|technology|uk|world)$`), "https://feeds.bbci.co.uk/news/$1/rss.xml"},
	{"spiegel.de", regexp.MustCompile(`^/([a-z]+(?:/[a-z]+)?)$`), "https://www.spiegel.de/$1/index.rss"},
	{"ansa.it", regexp.MustCompile(`^/sito/notizie/([a-z]+)(?:/[a-z]+\.shtml)?$`), "https://www.ansa.it/sito/notizie/$1/${1}_rss.xml"},
	{"ilpost.it", regexp.MustCompile(`^/(cultura|economia|internet|italia|libri|mondo|moda|politica|scienza|sport|tecnologia)$`), "https://www.ilpost.it/$1/feed/"},
	{"pypi.org", regexp.MustCompile(`^/project/([\w.-]+)$`), "https://pypi.org/rss/project/$1/releases.xml"},
	{"arxiv.org", regexp.MustCompile(`^/list/([\w.-]+)/\w+$`), "https://rss.arxiv.org/rss/$1"},
	{"vimeo.com", regexp.MustCompile(`^/(?:channels/)?([A-Za-z][\w-]*)$`), "https://vimeo.com/$1/videos/rss"},
	{"letterboxd.com", regexp.MustCompile(`^/(\w+)$`), "https://letterboxd.com/$1/rss/"},
	{"pinterest.com", regexp.MustCompile(`^/(\w+)$`), "https://www.pinterest.com/$1/feed.rss"},
	{"goodreads.com", regexp.MustCompile(`^/author/show/(\d+)[\w.-]*$`), "https://www.goodreads.com/author/show/$1?format=rss"},
}

// newspapers are widely read sites that keep a feed and do not name it where it can be found, or refuse the page that
// does. Each was asked on 2026-12-23; TestFindOnRealSites (internal/fetch) tells when one is gone.
var newspapers = map[string]string{
	"corriere.it/tecnologia":              "https://www.corriere.it/dynamic-feed/rss/section/Tecnologia.xml",
	"bloomberg.com":                       "https://feeds.bloomberg.com/news.rss",
	"corriere.it":                         "https://www.corriere.it/feed-hp/homepage.xml",
	"ec.europa.eu/commission/presscorner": "https://ec.europa.eu/commission/presscorner/api/rss",
	"economist.com":                       "https://www.economist.com/latest/rss.xml",
	"elpais.com":                          "https://feeds.elpais.com/mrss-s/pages/ep/site/elpais.com/portada",
	"espn.com":                            "https://www.espn.com/espn/rss/news",
	"ft.com":                              "https://www.ft.com/news-feed?format=rss",
	"gazzetta.it":                         "https://www.gazzetta.it/dynamic-feed/rss/section/last.xml",
	"heise.de":                            "https://www.heise.de/rss/heise-atom.xml",
	"lefigaro.fr":                         "https://www.lefigaro.fr/rss/figaro_actualites.xml",
	"lemonde.fr":                          "https://www.lemonde.fr/rss/une.xml",
	"nytimes.com":                         "https://rss.nytimes.com/services/xml/rss/nyt/HomePage.xml",
	"phys.org":                            "https://phys.org/rss-feed/",
	"postgresql.org":                      "https://www.postgresql.org/news.rss",
	"rainews.it":                          "https://www.rainews.it/rss/tutti",
	"repubblica.it":                       "https://www.repubblica.it/rss/homepage/rss2.0.xml",
	"science.org":                         "https://www.science.org/rss/news_current.xml",
	"stripe.com/blog":                     "https://stripe.com/blog/feed.rss",
	"tg24.sky.it":                         "https://tg24.sky.it/rss/tg24.xml",
	"theatlantic.com":                     "https://www.theatlantic.com/feed/all/",
	"thelancet.com":                       "https://www.thelancet.com/rssfeed/lancet_current.xml",
	"washingtonpost.com":                  "https://feeds.washingtonpost.com/rss/world",
	"wsj.com":                             "https://feeds.content.dowjones.io/public/rss/RSSWorldNews",
	"zeit.de":                             "https://newsfeed.zeit.de/index",
}

// ApplePodcast is where Apple tells the feed of the podcast at u, which its page never names; empty for other
// addresses. PodcastFeed reads the answer.
func ApplePodcast(u *url.URL) string {
	id := appleID
	switch strings.ToLower(u.Hostname()) {
	case "podcasts.apple.com", "itunes.apple.com":
	case "overcast.fm": // its pages are named by Apple's number
		id = overcastID
	default:
		return ""
	}
	if m := id.FindStringSubmatch(u.Path); m != nil {
		return "https://itunes.apple.com/lookup?entity=podcast&id=" + m[1]
	}
	return ""
}

var (
	appleID    = regexp.MustCompile(`/id(\d{5,12})$`)
	overcastID = regexp.MustCompile(`^/itunes(\d{5,12})(?:/|$)`)
)

// Account is the page of an account written as its network writes it, and where its server says which page is the right
// one, when it says: `@name@server` on Mastodon and what speaks with it, `@name.bsky.social` on Bluesky. Both are empty
// for anything else.
func Account(written string) (page, asks string) {
	if m := fediverse.FindStringSubmatch(written); m != nil {
		q := url.Values{"resource": {"acct:" + m[1] + "@" + m[2]}}
		return "https://" + m[2] + "/@" + m[1], "https://" + m[2] + "/.well-known/webfinger?" + q.Encode()
	}
	if m := bluesky.FindStringSubmatch(written); m != nil {
		return "https://bsky.app/profile/" + strings.ToLower(m[1]), ""
	}
	return "", ""
}

var (
	fediverse = regexp.MustCompile(`^@([\w.-]{1,64})@((?:[A-Za-z0-9-]{1,63}\.)+[A-Za-z][A-Za-z0-9-]{1,62})$`)
	bluesky   = regexp.MustCompile(`^@((?:[A-Za-z0-9-]{1,63}\.)+[A-Za-z][A-Za-z0-9-]{1,62})$`)
)

// AccountPage is the page of an account in its server's WebFinger answer (RFC 7033).
func AccountPage(answer []byte) string {
	var a struct {
		Links []struct {
			Rel  string `json:"rel"`
			Href string `json:"href"`
		} `json:"links"`
	}
	if json.Unmarshal(answer, &a) != nil {
		return ""
	}
	for _, l := range a.Links {
		if l.Rel == "http://webfinger.net/rel/profile-page" && strings.HasPrefix(l.Href, "https://") {
			return l.Href
		}
	}
	return ""
}

// PodcastFeed is the podcast's feed in Apple's answer.
func PodcastFeed(answer []byte) string {
	var a struct {
		Results []struct {
			FeedURL string `json:"feedUrl"`
		} `json:"results"`
	}
	if json.Unmarshal(answer, &a) != nil {
		return ""
	}
	for _, r := range a.Results {
		if r.FeedURL != "" {
			return r.FeedURL
		}
	}
	return ""
}

// InPage is the feed a page speaks of only in its data, for its scripts: the number SoundCloud builds the address from,
// or the address of a feed at a host of feeds, when there is just one, as on the page of a podcast.
func InPage(page []byte, u *url.URL) string {
	if strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") == "soundcloud.com" {
		if m := soundcloudUser.FindSubmatch(page); m != nil {
			return "https://feeds.soundcloud.com/users/soundcloud:users:" + string(m[1]) + "/sounds.rss"
		}
	}
	one := ""
	for _, m := range feedInData.FindAll(page, 50) {
		at := strings.TrimRight(strings.ReplaceAll(string(m), `\/`, "/"), "/")
		if one != "" && at != one {
			return ""
		}
		one = at
	}
	return one
}

var (
	soundcloudUser = regexp.MustCompile(`soundcloud:users:(\d{1,15})`)
	feedInData     = regexp.MustCompile(`https:(?:\\?/){2}(?:feeds?|rss)\.[a-z0-9.-]+(?:\\?/[\w.-]+)+`)
)

// Usual are the addresses where a site most often keeps a feed that it does not name: below the page at u, or at the
// root of its site.
func Usual(u *url.URL, root bool) []string {
	at := strings.TrimSuffix(u.Path, "/")
	if root {
		at = ""
	}
	paths := []string{"/feed/", "/feed", "/rss", "/rss.xml", "/feed.xml", "/feed.rss", "/atom.xml", "/index.xml"}
	all := make([]string, len(paths))
	for i, p := range paths {
		all[i] = (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: at + p}).String()
	}
	return all
}
