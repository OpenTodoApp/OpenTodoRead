package discover

import (
	"cmp"
	"context"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/fetch"
	"github.com/OpenTodoApp/OpenTodoRead/internal/observe"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

const (
	// Most is how many sites a search gives, and lookTime how long it may take in all.
	Most     = 12
	lookTime = 40 * time.Second
	// siteTime is how long one site may take to show its feed, atOnce how many are asked together and mostTried how
	// many in all.
	siteTime  = 10 * time.Second
	atOnce    = 12
	mostTried = 48
	// mostLists is how many of the pages found are read for the sites they recommend; one that links to fewer than
	// fewestLinks others is not such a page, and a list gives at most linksOfList.
	mostLists   = 8
	fewestLinks = 5
	linksOfList = 40
	// lately is how old the newest article of a site may be: Read proposes sites that are still written.
	lately = 120 * 24 * time.Hour
	// fewest is how many articles a site must have to be judged.
	fewest = 3
	// leastNear is how close to the subject a site that nobody recommends must be, by the built-in model. Measured on
	// six subjects (TestDiscoverOnTheWeb in internal/fetch): below it were the shops and the film news.
	leastNear = 0.1
)

// Site is one to follow: its feed, and the sites that recommend it.
type Site struct {
	*fetch.Found
	By []string
}

// Look is one search. Search asks the engine; Find looks for the feed of a site, and Page reads a page; Known says
// that a site is not to be proposed, as the person follows it or refused it.
type Look struct {
	Subject, Lang string
	Search        func(ctx context.Context, query string) ([]Result, error)
	Find          func(ctx context.Context, address string) (*fetch.Found, error)
	Page          func(ctx context.Context, address string) (*outbound.Answer, error)
	Known         func(address string) bool
	Now           time.Time
}

// candidate is a site that may be worth following: where to look for its feed, who recommends it, and its place, the
// higher the sooner it is looked at.
type candidate struct {
	address string
	by      []string
	place   float64
}

// Sites looks for sites about the subject and calls each with every one as soon as it is known, never two at once. The
// error is the engine's.
func (l Look) Sites(ctx context.Context, each func(Site)) error {
	ctx, cancel := context.WithTimeout(ctx, lookTime)
	defer cancel()
	all, err := l.candidates(ctx)
	if err != nil {
		return err
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	given, found := map[string]bool{}, 0
	next := make(chan *candidate)
	for range atOnce {
		wg.Go(func() {
			for c := range next {
				var site *Site
				_ = observe.Safely(func() error { site = l.try(ctx, c); return nil }) // a site Read trips on is not proposed
				if site == nil {
					continue
				}
				mu.Lock()
				if key := cmp.Or(SiteKey(site.URL), site.URL); found < Most && !given[key] && ctx.Err() == nil {
					given[key] = true
					each(*site)
					if found++; found == Most {
						cancel()
					}
				}
				mu.Unlock()
			}
		})
	}
feeding:
	for _, c := range all[:min(mostTried, len(all))] {
		select {
		case next <- c:
		case <-ctx.Done():
			break feeding
		}
	}
	close(next)
	wg.Wait()
	return nil
}

// lists are the words that find pages which recommend blogs, by language.
var lists = map[string]string{
	"en": "best %s blogs", "it": "migliori blog %s", "uk": "найкращі блоги %s", "ru": "лучшие блоги %s",
}

// candidates asks the engine twice, for blogs about the subject and for pages that recommend some, and puts the sites in
// order: those that more pages recommend first.
func (l Look) candidates(ctx context.Context) ([]*candidate, error) {
	asks := []string{l.Subject + " blog", strings.Replace(cmp.Or(lists[l.Lang], lists["en"]), "%s", l.Subject, 1)}
	results, errs := make([][]Result, len(asks)), make([]error, len(asks))
	var wg sync.WaitGroup
	for i, ask := range asks {
		wg.Go(func() { results[i], errs[i] = l.Search(ctx, ask) })
	}
	wg.Wait()
	if errs[0] != nil && errs[1] != nil {
		return nil, errs[0]
	}

	byKey := map[string]*candidate{}
	var all []*candidate
	add := func(address string, place float64, by string) {
		key := SiteKey(address)
		if key == "" || never(key) || l.Known(address) {
			return
		}
		c := byKey[key]
		if c == nil {
			c = &candidate{address: address}
			byKey[key] = c
			all = append(all, c)
		}
		if by != "" && slices.Contains(c.by, by) {
			return
		}
		c.place += place
		if by != "" {
			c.by = append(c.by, by)
		}
	}
	for i, r := range results[0] {
		add(r.URL, 1-float64(i)/perSearch, "")
	}
	// The pages of the second search are read: one that links to many sites recommends them, any other is a site itself.
	pages := slices.DeleteFunc(slices.Clone(results[1]), func(r Result) bool { key := SiteKey(r.URL); return key == "" || never(key) })
	pages = pages[:min(mostLists, len(pages))]
	links := make([][]string, len(pages))
	for i, p := range pages {
		wg.Go(func() {
			_ = observe.Safely(func() error { links[i] = l.recommended(ctx, p.URL); return nil })
		})
	}
	wg.Wait()
	for i, p := range pages {
		// A blog that links to others on its first page is a site to follow, not a list.
		if u, _ := url.Parse(p.URL); len(links[i]) < fewestLinks || strings.Trim(u.Path, "/") == "" {
			add(p.URL, 0.5-float64(i)/perSearch, "")
			continue
		}
		for n, address := range links[i] {
			add(address, 1-float64(n)/linksOfList, hostOf(p.URL))
		}
	}
	slices.SortStableFunc(all, func(a, b *candidate) int { return cmp.Compare(b.place, a.place) })
	return all, nil
}

// recommended are the other sites that the text of a page links to, in its order.
func (l Look) recommended(ctx context.Context, address string) []string {
	ctx, cancel := context.WithTimeout(ctx, siteTime)
	defer cancel()
	a, err := l.Page(ctx, address)
	if err != nil || a.Status != 200 {
		return nil
	}
	var out []string
	seen := map[string]bool{SiteKey(a.URL.String()): true}
	for _, link := range feed.Outward(a.Body, a.URL) {
		if key := SiteKey(link); key != "" && !seen[key] && !never(key) && len(out) < linksOfList {
			seen[key] = true
			out = append(out, link)
		}
	}
	return out
}

// try looks for the feed of a site and says whether it is one to propose.
func (l Look) try(ctx context.Context, c *candidate) *Site {
	ctx, cancel := context.WithTimeout(ctx, siteTime)
	defer cancel()
	found, err := l.Find(ctx, c.address)
	if u, _ := url.Parse(c.address); (err != nil || found.List != "") && u != nil && strings.Trim(u.Path, "/") != "" && !shared[hostOf(c.address)] && ctx.Err() == nil {
		u.Path, u.RawQuery, u.Fragment = "/", "", ""
		found, err = l.Find(ctx, u.String())
	}
	if err != nil || found.List != "" || found.Feed == nil || len(found.Feed.Items) < fewest || found.Feed.OfComments() || l.Known(found.URL) || l.Known(found.SiteURL) {
		return nil
	}
	var newest time.Time
	for _, it := range found.Feed.Items {
		if it.Published.After(newest) && !it.Published.After(l.Now.Add(48*time.Hour)) {
			newest = it.Published
		}
	}
	if l.Now.Sub(newest) > lately {
		return nil
	}
	// A search engine also finds what only shares a word with the subject; a page that recommends blogs about it does not.
	if len(c.by) == 0 && l.near(ctx, found) < leastNear {
		return nil
	}
	return &Site{Found: found, By: c.by}
}

// near is how close what a site writes is to the subject, by the model inside Read: nothing is sent anywhere.
func (l Look) near(ctx context.Context, found *fetch.Found) float32 {
	about := []string{found.Title, content.Shorten(feed.StripTags(found.Feed.Description), 300)}
	for _, it := range found.Feed.Items[:min(10, len(found.Feed.Items))] {
		about = append(about, it.Title)
	}
	v, err := embed.Builtin{}.Embed(ctx, []string{l.Subject, strings.Join(about, ". ")})
	if err != nil {
		return 0
	}
	var sum float32
	for i := range v[0] {
		sum += v[0][i] * v[1][i]
	}
	return sum
}

// hostOf is the host of an address, without "www.".
func hostOf(address string) string {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}

// SiteKey tells sites apart: by their host, and where many people write on one host, by the first part of the path. It is
// empty for what is not an address of one.
func SiteKey(address string) string {
	host := hostOf(address)
	if !shared[host] {
		return host
	}
	u, _ := url.Parse(address)
	first, _, _ := strings.Cut(strings.TrimPrefix(strings.Trim(u.Path, "/"), "feed/"), "/")
	if first == "" || first == "feed" || first == "feeds" {
		return ""
	}
	return host + "/" + strings.ToLower(first)
}

// Elsewhere says that an address is of no site to follow or to read an article on: a network, a shop, a dictionary.
func Elsewhere(address string) bool {
	key := SiteKey(address)
	return key == "" || never(key)
}

var shared = map[string]bool{"medium.com": true, "substack.com": true, "youtube.com": true, "dev.to": true, "blogs.com": true,
	"tumblr.com": true, "blog.giallozafferano.it": true, "sites.google.com": true, "github.com": true}

// elsewhere are places that are not sites to follow: networks, shops, dictionaries, encyclopedias, lists of blogs.
var elsewhere = regexp.MustCompile(`(^|\.)((facebook|instagram|twitter|x|linkedin|pinterest|reddit|quora|tiktok|threads|bsky|whatsapp|telegram|discord|twitch|spotify|` +
	`google|bing|yahoo|duckduckgo|microsoft|apple|github|youtube|vimeo|` +
	`amazon|ebay|etsy|walmart|aliexpress|bestbuy|vinted|` +
	`merriam-webster|dictionary|thefreedictionary|wordreference|britannica|treccani|geeksforgeeks|wikihow|indeed|coursera|udemy|` +
	`feedspot|feedly|inoreader|alltop|goodreads|patreon|paypal|ko-fi|gravatar|w3|creativecommons)\.[a-z.]+|` +
	`(t|wa|youtu|amzn|goo|bit)\.[a-z]{2}|(wikipedia|wikimedia|wiktionary|mozilla|wordpress|gnu)\.org|dictionary\.cambridge\.org|wordpress\.com)$`)

func never(key string) bool {
	host, _, _ := strings.Cut(key, "/")
	switch host {
	case "wordpress.com", "google.com":
		return true
	}
	if strings.HasSuffix(host, ".wordpress.com") {
		return false // somebody's blog
	}
	return elsewhere.MatchString(host)
}
