package server

import (
	"context"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Care: with two hundred sources, a person needs to see which ones work, which they read, which they never open, and
// to change many at once. A source is in one care group at most, the first that fits: broken (its last fetch failed),
// quiet (nothing in 30 days), never (followed for a week, at least 3 articles in 30 days and none opened),
// noisy (followed for a week, at least 150 articles in 30 days, less than 10% opened and no less room given), loved (opened 2 or more and at
// least 40% of them, or given more room in the five).

func (s *Server) careRoutes() {
	s.handle("POST /api/v1/sources/bulk", signedIn, s.bulkSources)
	s.handle("POST /api/v1/sources/preview", signedIn, s.previewSource)
	s.loginRoutes()
	s.tidyRoutes()
}

const (
	careBroken = "broken"
	careQuiet  = "quiet"
	careNever  = "never"
	careNoisy  = "noisy"
	careLoved  = "loved"
)

// careSummary is the whole of what a person follows, in numbers.
type careSummary struct {
	All     int            `json:"all"`
	Folders int            `json:"folders"`
	Groups  map[string]int `json:"groups"`
	// Week is the last 7 days: articles that came in, articles opened, and how many sources gave 80% of those opened.
	Week struct {
		Articles int `json:"articles"`
		Opened   int `json:"opened"`
		Few      int `json:"few"`
	} `json:"week"`
}

func careOf(sub store.Subscription, st *store.SourceStats, weight int, now time.Time) string {
	switch {
	case sub.URL == store.SavedSourceURL, sub.URL == store.WebSourceURL: // one has what the person puts there, the other what their watchers find
		return ""
	case sub.Failures > 0:
		return careBroken
	case sub.Watch != "": // a page that does not change is well
		return ""
	case st.Last.IsZero() || now.Sub(st.Last) > 30*24*time.Hour:
		return careQuiet
	case st.Articles30 >= 3 && st.Opened30 == 0 && now.Sub(sub.Since) >= 7*24*time.Hour:
		return careNever
	case weight >= 0 && st.Articles30 >= 150 && float64(st.Opened30) < 0.1*float64(st.Articles30) && now.Sub(sub.Since) >= 7*24*time.Hour:
		return careNoisy
	case weight > 0 || st.Opened30 >= 2 && float64(st.Opened30) >= 0.4*float64(st.Articles30):
		return careLoved
	}
	return ""
}

// sourceList is every source the person follows with how it writes and how they read it, and the summary.
func (s *Server) sourceList(ctx context.Context) ([]sourceView, careSummary, error) {
	var sum careSummary
	subs, err := s.followed(ctx)
	if err != nil {
		return nil, sum, err
	}
	now := s.Now()
	stats, err := s.Store.SourceStats(ctx, now)
	if err != nil {
		return nil, sum, err
	}
	weights, err := s.Store.PickWeights(ctx)
	if err != nil {
		return nil, sum, err
	}
	archives, err := s.Store.Archives(ctx)
	if err != nil {
		return nil, sum, err
	}
	sum.Groups = map[string]int{careBroken: 0, careQuiet: 0, careNever: 0, careNoisy: 0, careLoved: 0}
	folders := map[string]bool{}
	var opens []int
	list := make([]sourceView, 0, len(subs))
	for _, sub := range subs {
		st := stats[sub.ID]
		if st == nil {
			st = &store.SourceStats{}
		}
		v := viewOf(sub)
		v.Weeks, v.OpenedWeeks = st.Weeks[:], st.Opened[:]
		v.Articles30, v.Opened30, v.Weight = st.Articles30, st.Opened30, weights[sub.ID].N
		if !st.Last.IsZero() {
			v.Last = st.Last.UTC().Format(time.RFC3339)
		}
		if a, ok := archives[sub.ID]; ok {
			v.Archive = archiveOf(a)
		}
		v.Care = careOf(sub, st, v.Weight, now)
		if v.Care != "" {
			sum.Groups[v.Care]++
		}
		if sub.Folder != "" {
			folders[strings.ToLower(sub.Folder)] = true
		}
		sum.Week.Articles += st.Weeks[store.Weeks-1]
		sum.Week.Opened += st.Opened[store.Weeks-1]
		opens = append(opens, st.Opened[store.Weeks-1])
		list = append(list, v)
	}
	sum.All, sum.Folders = len(list), len(folders)
	sort.Sort(sort.Reverse(sort.IntSlice(opens)))
	for got := 0; sum.Week.Few < len(opens) && float64(got) < 0.8*float64(sum.Week.Opened); sum.Week.Few++ {
		got += opens[sum.Week.Few]
	}
	return list, sum, nil
}

var (
	errBulk       = &failure{http.StatusBadRequest, "bulk", "Name from 1 to 500 sources, and one change: a folder, how often, a weight from -2 to 2, when its articles are read whole, through the proxy or not, whether it notifies, its whole archive or not, or unfollow."}
	errDemoNotify = &failure{http.StatusForbidden, "demo", "The public demo notifies no device."}
	errDemoChange = &failure{http.StatusForbidden, "demo", "The public demo does not change how sources are fetched."}
)

// bulkSources makes one change to many sources: their folder, how often they are fetched, their weight in the five,
// when their articles are read whole, whether they are read through the proxy, whether they notify, whether their whole archive is kept, or unfollows them. It answers with the list, as GET /api/v1/sources does.
func (s *Server) bulkSources(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in bulkChange
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.changeSources(r.Context(), in); err != nil {
		return err
	}
	return s.sources(w, r, v)
}

// bulkChange is one change to many sources.
type bulkChange struct {
	IDs    []string `json:"ids"`
	Folder *string  `json:"folder"`
	Every  *int     `json:"every"`
	Weight *int     `json:"weight"`
	Pages  *string  `json:"pages"`
	// TextService is the address of the person's own service for the whole text, with {url}; empty for none.
	TextService *string `json:"textService"`
	Proxy       *bool   `json:"proxy"`
	Notify      *bool   `json:"notify"`
	Archive     *bool   `json:"archive"`
	Unfollow    bool    `json:"unfollow"`
}

func (s *Server) changeSources(ctx context.Context, in bulkChange) error {
	changes := 0
	for _, set := range []bool{in.Folder != nil, in.Every != nil, in.Weight != nil, in.Pages != nil, in.TextService != nil, in.Proxy != nil, in.Notify != nil, in.Archive != nil, in.Unfollow} {
		if set {
			changes++
		}
	}
	if len(in.IDs) == 0 || len(in.IDs) > 500 || changes != 1 ||
		in.Folder != nil && utf8.RuneCountInString(*in.Folder) > 60 || in.Weight != nil && (*in.Weight < -2 || *in.Weight > 2) {
		return errBulk
	}
	var every time.Duration
	if in.Every != nil {
		if s.Demo {
			return errDemoChange
		}
		var err error
		if every, err = everyOf(*in.Every); err != nil {
			return err
		}
	}
	pages := ""
	if in.Pages != nil {
		if s.Demo {
			return errDemoChange
		}
		var err error
		if pages, err = pagesOf(*in.Pages); err != nil {
			return err
		}
	}
	if in.Proxy != nil {
		if s.Demo {
			return errDemoChange
		}
		if *in.Proxy && !s.Client.HasProxy() {
			return errNoProxy
		}
	}
	if in.TextService != nil && s.Demo {
		return errDemoChange
	}
	if in.Notify != nil && s.Demo {
		return errDemoNotify
	}
	if in.Archive != nil && s.Demo {
		return errDemoChange
	}
	for _, id := range in.IDs {
		if ok, err := s.Store.Follows(ctx, id); err != nil {
			return err
		} else if !ok {
			return errNotFound
		}
	}
	if in.TextService != nil {
		*in.TextService = strings.TrimSpace(*in.TextService)
		if *in.TextService != "" {
			if err := s.textService(ctx, *in.TextService, in.IDs); err != nil {
				return err
			}
		}
	}
	for _, id := range in.IDs {
		var err error
		switch {
		case in.Folder != nil:
			err = s.Store.MoveSubscription(ctx, id, *in.Folder)
		case in.Every != nil:
			err = s.Store.ChooseEvery(ctx, id, every)
		case in.Weight != nil:
			err = s.Store.SetPickWeight(ctx, id, *in.Weight, s.Now())
		case in.Pages != nil:
			err = s.Store.ChoosePages(ctx, id, pages)
		case in.TextService != nil:
			err = s.Store.ChooseTextService(ctx, id, *in.TextService)
		case in.Proxy != nil:
			err = s.Store.ChooseProxy(ctx, id, *in.Proxy, s.Now())
		case in.Notify != nil:
			err = s.Store.NotifySource(ctx, id, *in.Notify)
		case in.Archive != nil:
			err = s.Store.WantArchive(ctx, id, *in.Archive, s.Now())
		default:
			err = s.Store.Unsubscribe(ctx, id)
		}
		if err != nil {
			return err
		}
	}
	if in.Proxy != nil {
		s.Fetcher.Wake()
	}
	if in.Archive != nil && *in.Archive {
		s.Fetcher.WakeArchives()
	}
	if pages == store.PagesAlways || in.TextService != nil && *in.TextService != "" {
		s.wakePages()
	}
	return nil
}

// preview is what a source would bring before a person follows it.
type preview struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	SiteURL     string `json:"siteUrl"`
	Description string `json:"description,omitempty"`
	// Following says the person already follows it.
	Following bool `json:"following"`
	// Waiting says that its feed is there but does not answer now: it is without articles, and Read asks again once it is followed.
	Waiting bool `json:"waiting,omitempty"`
	// Proxy says that the site answers this server only through the owner's proxy.
	Proxy bool `json:"proxy,omitempty"`
	// PerDay is how many articles it writes a day, from the oldest in its feed to now; Minutes is how long they take to read.
	PerDay   float64          `json:"perDay"`
	Minutes  int              `json:"minutes"`
	Articles []previewArticle `json:"articles"`
	// Folder is where it would fit among the person's folders, with the sources there that write about the same.
	Folder string   `json:"folder,omitempty"`
	Alike  []string `json:"alike"`
	Cites  []cited  `json:"cites"`
	// Lists are, for a page without a feed, the parts of it that may be its articles, the most likely first; List is the
	// one that Articles come from, to follow it with.
	List string `json:"list,omitempty"`
	// Followed is the one the person follows already; it may not be on the page any more.
	Followed string        `json:"followed,omitempty"`
	Lists    []previewList `json:"lists,omitempty"`
	// Network is Bluesky or Mastodon when the source is an account there, which may follow others.
	Network string `json:"network,omitempty"`
	// Watch is, for a page looked at for what changes in it, the part proposed or the one watched already; Parts are what can
	// be watched of it, each with what it says now, the likeliest first.
	Watch string        `json:"watch,omitempty"`
	Parts []previewPart `json:"parts,omitempty"`
}

// previewPart is a part of a page that can be watched: page, price, or the path of a piece, and what it says now.
type previewPart struct {
	Watch string `json:"watch"`
	Text  string `json:"text"`
}

// previewed is what to preview: an address, with the list of a page without a feed or, to watch a page, watch with any of
// its parts and words to find a piece by.
type previewed struct {
	URL   string `json:"url"`
	List  string `json:"list"`
	Watch string `json:"watch"`
	Words string `json:"words"`
	Login *login `json:"login"`
}

// previewList is one list of links of a page without a feed. PerDay is 0 when the page gives no dates.
type previewList struct {
	List     string           `json:"list"`
	Count    int              `json:"count"`
	PerDay   float64          `json:"perDay"`
	Articles []previewArticle `json:"articles"`
}

type previewArticle struct {
	Title     string `json:"title"`
	URL       string `json:"url"`
	Published string `json:"published,omitempty"`
}

// cited is a site the source links to often: a source the person may want to follow too.
type cited struct {
	Site  string `json:"site"`
	Times int    `json:"times"`
}

// previewSource reads an address as add would, but follows nothing: what the source is, how much it writes, its last
// articles, the folder it would fit in and the sites it cites. Its text is data, never sent to an AI.
func (s *Server) previewSource(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in previewed
	if err := read(r, &in); err != nil {
		return err
	}
	if err := s.slow(r); err != nil {
		return err
	}
	p, err := s.preview(r.Context(), in)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"preview": p})
	return nil
}

func (s *Server) preview(ctx context.Context, in previewed) (*preview, error) {
	address, list := strings.TrimSpace(in.URL), strings.TrimSpace(in.List)
	in.Watch, in.Words = strings.TrimSpace(in.Watch), strings.TrimSpace(in.Words)
	if address == "" || len(address) > 2048 {
		return nil, errAddress
	}
	watching := in.Watch != "" || in.Words != ""
	if s.Demo && (watching || !demoAllows(address)) {
		return nil, errDemoURL
	}
	address, login, err := s.loginFor(ctx, address, in.Login)
	if err != nil {
		return nil, err
	}
	if watching {
		return s.previewWatched(ctx, address, in.Watch, in.Words, login)
	}
	found, err := s.Fetcher.Find(ctx, address, list, login)
	if err != nil {
		return nil, findError(err)
	}
	if s.Demo && !demoAllows(found.URL) {
		return nil, errDemoURL
	}
	p := preview{Network: networkOf(found.URL), URL: found.URL, Title: found.Title, SiteURL: found.SiteURL, Waiting: found.Silent, Proxy: found.Proxy, Articles: []previewArticle{}, Alike: []string{}, Cites: []cited{}}
	if found.Feed != nil {
		p.Description = content.Shorten(strings.TrimSpace(found.Feed.Description), 280)
	}
	if known, err := s.Store.SourceByURL(ctx, found.URL); err == nil {
		if p.Following, _ = s.Store.Follows(ctx, known.ID); p.Following {
			p.Followed = known.List
		}
		if i := slices.IndexFunc(found.Lists, func(l feed.List) bool { return l.Path == known.List }); i >= 0 && list == "" {
			found.List, found.Feed = known.List, found.Lists[i].Feed
		}
	}
	base, _ := url.Parse(found.URL)
	self := hostOf(found.SiteURL)
	if self == "" {
		self = hostOf(found.URL)
	}
	var texts []string
	words, counted := 0, 0
	sites := map[string]int{}
	if found.Feed != nil {
		for _, it := range found.Feed.Items {
			safe, text := content.Clean(it.Content, base, s.Signer)
			if n := len(strings.Fields(text)); n > 0 {
				words += n
				counted++
			}
			for site := range linkedSites(safe) {
				if site != self {
					sites[site]++
				}
			}
			texts = append(texts, it.Title+". "+content.Shorten(text, 600))
		}
		p.Articles, p.PerDay = latest(found.Feed), pace(found.Feed, s.Now())
	}
	p.List = found.List
	for _, l := range found.Lists {
		v := previewList{List: l.Path, Count: len(l.Feed.Items), Articles: latest(l.Feed)}
		if dated(l.Feed) {
			v.PerDay = pace(l.Feed, s.Now())
		}
		if l.Path == p.List {
			p.PerDay = v.PerDay
		}
		p.Lists = append(p.Lists, v)
	}
	if counted > 0 && p.List == "" { // a page has a line of each article, not its text
		p.Minutes = max(1, words/counted/230) // as the list says
	}
	for site, n := range sites {
		if n >= 2 {
			p.Cites = append(p.Cites, cited{site, n})
		}
	}
	sort.Slice(p.Cites, func(i, j int) bool {
		return p.Cites[i].Times > p.Cites[j].Times || p.Cites[i].Times == p.Cites[j].Times && p.Cites[i].Site < p.Cites[j].Site
	})
	p.Cites = p.Cites[:min(3, len(p.Cites))]
	p.Folder, p.Alike = s.fitFolder(ctx, texts)
	return &p, nil
}

// previewWatched is what can be watched of the page at address.
func (s *Server) previewWatched(ctx context.Context, address, watch, words string, login *outbound.Login) (*preview, error) {
	if watch != "" && feed.CheckWatch(watch) != nil || utf8.RuneCountInString(words) > 300 {
		return nil, errNoPiece
	}
	look, err := s.Fetcher.LookAt(ctx, address, login)
	if err != nil {
		return nil, findError(err)
	}
	p := &preview{URL: look.URL, Title: look.Title, SiteURL: look.URL, Articles: []previewArticle{}, Alike: []string{}, Cites: []cited{}}
	parts := look.Page.Parts()
	add := func(some ...feed.Part) { // before the others, once
		for _, part := range slices.Backward(some) {
			parts = slices.DeleteFunc(parts, func(o feed.Part) bool { return o.Watch == part.Watch })
			parts = slices.Insert(parts, 0, part)
		}
	}
	if known, err := s.Store.SourceByURL(ctx, look.URL); err == nil {
		if p.Following, _ = s.Store.Follows(ctx, known.ID); p.Following && known.Watch != "" {
			p.Followed = known.Watch
			if t := look.Page.Text(known.Watch); t != "" {
				add(feed.Part{Watch: known.Watch, Text: t})
			}
		}
	}
	if t := look.Page.Text(watch); watch != "" && watch != feed.WatchPage && t != "" {
		add(feed.Part{Watch: watch, Text: t})
	}
	if words != "" {
		found, err := look.Page.Find(words)
		if err != nil {
			return nil, findError(err)
		}
		add(found...)
	}
	if len(parts) == 0 {
		return nil, errPageSilent
	}
	p.Watch = parts[0].Watch
	for _, part := range parts {
		p.Parts = append(p.Parts, previewPart{part.Watch, content.Shorten(part.Text, 400)})
	}
	return p, nil
}

// latest are the first articles of a feed, as a preview shows them.
func latest(f *feed.Feed) []previewArticle {
	list := []previewArticle{}
	for _, it := range f.Items[:min(5, len(f.Items))] {
		a := previewArticle{Title: content.Shorten(it.Title, 200), URL: it.URL}
		if !it.Published.IsZero() {
			a.Published = it.Published.UTC().Format(time.RFC3339)
		}
		list = append(list, a)
	}
	return list
}

// pace is how many articles a day a feed has, from its oldest to now.
func pace(f *feed.Feed, now time.Time) float64 {
	if len(f.Items) == 0 {
		return 0
	}
	var oldest time.Time
	for _, it := range f.Items {
		if !it.Published.IsZero() && (oldest.IsZero() || it.Published.Before(oldest)) {
			oldest = it.Published
		}
	}
	days := 1.0
	if !oldest.IsZero() {
		days = max(1, now.Sub(oldest).Hours()/24)
	}
	return math.Round(float64(len(f.Items))/days*1000) / 1000
}

// dated says whether most articles have a date.
func dated(f *feed.Feed) bool {
	n := 0
	for _, it := range f.Items {
		if !it.Published.IsZero() {
			n++
		}
	}
	return n*2 > len(f.Items)
}

// fitFolder finds the folder of the person's sources that write most about the same things as texts, by the vectors
// of the articles of the last days; empty when nothing is close.
func (s *Server) fitFolder(ctx context.Context, texts []string) (string, []string) {
	if len(texts) == 0 {
		return "", []string{}
	}
	e := s.embedder(ctx)
	if err := s.loadVectors(ctx, e.Name(), s.Now().Add(-vecDays*24*time.Hour)); err != nil {
		return "", []string{}
	}
	ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	vecs, err := e.Embed(ectx, texts[:min(10, len(texts))])
	if err != nil {
		return "", []string{}
	}
	var ids []int64
	for _, vec := range vecs {
		ids = append(ids, s.nearest(vec, e.Threshold(), 0, 5)...)
	}
	items, err := s.Store.ItemsByID(ctx, ids)
	if err != nil || len(items) == 0 {
		return "", []string{}
	}
	subs, err := s.Store.Subscriptions(ctx, s.Now())
	if err != nil {
		return "", []string{}
	}
	folderOf := map[string]string{}
	for _, sub := range subs {
		folderOf[sub.ID] = sub.Folder
	}
	votes, names := map[string]int{}, map[string][]string{}
	for _, it := range items {
		f, ok := folderOf[it.SourceID]
		if !ok || f == "" {
			continue
		}
		votes[f]++
		if !containsString(names[f], it.SourceName) {
			names[f] = append(names[f], it.SourceName)
		}
	}
	best := ""
	for f, n := range votes {
		if best == "" || n > votes[best] || n == votes[best] && f < best {
			best = f
		}
	}
	if best == "" {
		return "", []string{}
	}
	return best, names[best][:min(3, len(names[best]))]
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// hostOf is the host of an address without "www.", or empty.
func hostOf(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// linkedSites are the hosts that safe HTML links to, each once.
func linkedSites(safe string) map[string]bool {
	sites := map[string]bool{}
	for rest := safe; ; {
		i := strings.Index(rest, `href="`)
		if i < 0 {
			return sites
		}
		rest = rest[i+6:]
		j := strings.IndexByte(rest, '"')
		if j < 0 {
			return sites
		}
		if h := hostOf(rest[:j]); h != "" {
			sites[h] = true
		}
		rest = rest[j:]
	}
}
