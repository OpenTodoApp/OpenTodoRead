package fetch

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// entries are posts from, from+1… up to n, the newest first: post 0 is the newest, one a day.
func entries(from, n int) string {
	var b strings.Builder
	for i := from; i < from+n; i++ {
		fmt.Fprintf(&b, "<item><guid>p%d</guid><title>Post %d</title><pubDate>%s</pubDate></item>", i, i,
			time.Unix(1_800_000_000, 0).AddDate(0, 0, -i-1).UTC().Format(time.RFC1123Z))
	}
	return b.String()
}

func pageOf(links, items string) string {
	return `<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom"><channel><title>B</title>` + links + items + `</channel></rss>`
}

// wanting follows address, fetches it once and wants its archive. read goes through all of it, a day at a time.
func wanting(t *testing.T, address string) (f *Fetcher, st *store.Store, src *store.Source, read func() store.ArchiveView) {
	t.Helper()
	f, st, src, now := fixture(t, address)
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	clock := now
	f.Now = func() time.Time { return clock }
	if err := st.WantArchive(t.Context(), src.ID, true, clock); err != nil {
		t.Fatal(err)
	}
	return f, st, src, func() store.ArchiveView {
		t.Helper()
		for range 200 {
			if _, err := f.archives(t.Context()); err != nil {
				t.Fatal(err)
			}
			all, err := st.Archives(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if v := all[src.ID]; v.State != store.ArchiveReading {
				return v
			}
			clock = clock.Add(24 * time.Hour)
		}
		t.Fatal("the archive never ends")
		return store.ArchiveView{}
	}
}

func unread(t *testing.T, st *store.Store, now time.Time) int {
	t.Helper()
	n, err := st.CountItems(t.Context(), store.Query{Unread: true, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestTheWholeArchive(t *testing.T) {
	var base string
	page := func(r *http.Request, name string) int {
		n, err := strconv.Atoi(r.URL.Query().Get(name))
		if err != nil {
			return 1
		}
		return n
	}
	numbered := func(name string, last int, after func(w http.ResponseWriter)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			n := page(r, name)
			if n > last {
				after(w)
				return
			}
			_, _ = w.Write([]byte(pageOf("", entries((n-1)*10, 10))))
		}
	}
	missing := func(w http.ResponseWriter) { http.Error(w, "no", http.StatusNotFound) }
	for _, c := range []struct {
		name     string
		serve    http.HandlerFunc
		articles int
	}{
		{"named by the feed", func(w http.ResponseWriter, r *http.Request) {
			n, link := page(r, "start"), ""
			if n < 4 {
				link = fmt.Sprintf(`<atom:link rel="self" href="%s/feed"/><atom:link rel="next" href="%s/feed?start=%d"/>`, base, base, n+1)
			}
			_, _ = w.Write([]byte(pageOf(link, entries((n-1)*10, 10))))
		}, 40},
		{"an archive of documents", func(w http.ResponseWriter, r *http.Request) {
			n := page(r, "year")
			link := `<atom:link rel="next" href="/never"/>`
			if n < 3 {
				link += fmt.Sprintf(`<atom:link rel="prev-archive" href="?year=%d"/>`, n+1)
			} else {
				link = ""
			}
			_, _ = w.Write([]byte(pageOf(link, entries((n-1)*10, 10))))
		}, 30},
		{"JSON Feed", func(w http.ResponseWriter, r *http.Request) {
			n, next := page(r, "p"), ""
			if n < 3 {
				next = fmt.Sprintf(`"next_url":"%s/?p=%d",`, base, n+1)
			}
			_, _ = fmt.Fprintf(w, `{"version":"https://jsonfeed.org/version/1.1",%s"items":[{"id":"%d","title":"T","date_published":"2020-01-0%dT00:00:00Z"}]}`, next, n, 9-n)
		}, 3},
		{"WordPress", numbered("paged", 6, missing), 60},
		{"another number", numbered("page", 3, func(w http.ResponseWriter) { _, _ = w.Write([]byte(pageOf("", ""))) }), 30},
		{"a page that is no feed after the last", numbered("paged", 2, func(w http.ResponseWriter) { _, _ = w.Write([]byte("<html><body>Home</body></html>")) }), 20},
		{"the same whatever is asked", numbered("nothing", 1, missing), 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(c.serve)
			defer srv.Close()
			base = srv.URL
			f, st, src, read := wanting(t, srv.URL+"/feed")
			before := unread(t, st, f.Now())
			v := read()
			if v.State != store.ArchiveDone || v.Articles != c.articles || v.Error != "" {
				t.Fatalf("%+v, want %d", v, c.articles)
			}
			if now := unread(t, st, f.Now()); now != before {
				t.Fatalf("%d unread, before %d", now, before)
			}
			// The next fetch brings nothing back as new.
			src, _ = st.Source(t.Context(), src.ID)
			if err := f.One(t.Context(), *src); err != nil || unread(t, st, f.Now()) != before {
				t.Fatalf("after a fetch: %v, %d unread", err, unread(t, st, f.Now()))
			}
		})
	}
}

// A feed that has all of its articles on one page lost those beyond KeepItems: they come back, as read.
func TestTheArchiveOfALongFeed(t *testing.T) {
	const all = store.KeepItems + 120
	var more atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if more.Load() {
			_, _ = w.Write([]byte(pageOf("", "<item><guid>new</guid><title>New</title></item>"+entries(0, all))))
			return
		}
		_, _ = w.Write([]byte(pageOf("", entries(0, all))))
	}))
	defer srv.Close()
	f, st, src, read := wanting(t, srv.URL)
	more.Store(true) // written between the fetch and the archive: it is new, not old
	if v := read(); v.State != store.ArchiveDone || v.Articles != all {
		t.Fatalf("%+v", v)
	}
	if n := unread(t, st, f.Now()); n != store.KeepItems {
		t.Fatalf("%d unread", n)
	}
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	if n := unread(t, st, f.Now()); n != store.KeepItems+1 {
		t.Fatalf("%d unread after the fetch", n)
	}
	// Turned off, it is as before at the next fetch.
	if err := st.WantArchive(t.Context(), src.ID, false, f.Now()); err != nil {
		t.Fatal(err)
	}
	if err := f.One(t.Context(), *src); err != nil {
		t.Fatal(err)
	}
	if n, err := st.CountItems(t.Context(), store.Query{Now: f.Now()}); err != nil || n != store.KeepItems {
		t.Fatalf("%d left, %v", n, err)
	}
}

func TestAnArchiveIsPolite(t *testing.T) {
	var status atomic.Int32
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("paged"))
		if n > 2 && status.Load() != 200 {
			asked.Add(1)
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(int(status.Load()))
			return
		}
		if n > 4 {
			http.Error(w, "no", http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(pageOf("", entries(max(n-1, 0)*10, 10))))
	}))
	defer srv.Close()
	status.Store(429)
	f, st, src, _ := wanting(t, srv.URL)
	f.ArchivePause = 7 * time.Second
	clock := f.Now()
	f.Now = func() time.Time { return clock }
	pass := func() time.Duration {
		t.Helper()
		wait, err := f.archives(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return wait
	}
	for range 2 { // the feed, page 2
		if wait := pass(); wait != 7*time.Second {
			t.Fatalf("waits %v between two pages", wait)
		}
		clock = clock.Add(7 * time.Second)
	}
	if wait := pass(); wait != time.Hour || asked.Load() != 1 {
		t.Fatalf("waits %v, asked %d", wait, asked.Load())
	}
	// It goes on failing: it stops, says why, and what came in stays.
	status.Store(500)
	for range archiveTries - 1 {
		clock = clock.Add(MaxWait)
		pass()
	}
	all, err := st.Archives(t.Context())
	if v := all[src.ID]; err != nil || v.State != store.ArchiveStopped || v.Error != "the server answered 500" || v.Articles != 20 {
		t.Fatalf("%+v %v", v, err)
	}
	if n := asked.Load(); n != archiveTries {
		t.Fatalf("asked %d times", n)
	}
	// Wanted again, it goes on from there.
	status.Store(200)
	if err := st.WantArchive(t.Context(), src.ID, true, clock); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		pass()
		clock = clock.Add(time.Minute)
	}
	if all, err = st.Archives(t.Context()); err != nil || all[src.ID].State != store.ArchiveDone || all[src.ID].Articles != 40 {
		t.Fatalf("%+v %v", all, err)
	}
	// A disk without room stops it before it asks.
	f.Room = func() bool { return false }
	if err := st.WantArchive(t.Context(), src.ID, false, clock); err != nil {
		t.Fatal(err)
	}
	if err := st.WantArchive(t.Context(), src.ID, true, clock); err != nil {
		t.Fatal(err)
	}
	pass()
	if all, err = st.Archives(t.Context()); err != nil || all[src.ID].State != store.ArchiveStopped {
		t.Fatalf("%+v %v", all, err)
	}
}

// post is the page of an article.
func post(title, date string) string {
	return "<html><head><title>" + title + "</title></head><body><nav>Menu</nav><article><h1>" + title + "</h1>" + date +
		strings.Repeat("<p>"+title+" is a post with enough words to be called an article, and some more of them.</p>", 6) + "</article></body></html>"
}

func TestAnArchiveByTheMapOfTheSite(t *testing.T) {
	var asked sync.Map
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := asked.LoadOrStore(r.URL.Path, new(atomic.Int32))
		n.(*atomic.Int32).Add(1)
		link := func(paths ...string) string {
			var b strings.Builder
			for _, p := range paths {
				b.WriteString("<url><loc>" + srv.URL + p + "</loc></url>")
			}
			return "<urlset>" + b.String() + "</urlset>"
		}
		say := func(s string) { _, _ = w.Write([]byte(s)) }
		switch r.URL.Path {
		case "/feed":
			say(rssAt(srv.URL+"/2027/01/new-a/", 1))
		case "/robots.txt":
			say("User-agent: *\nDisallow: /2010/02/secret/\nCrawl-delay: 20\nSitemap: " + srv.URL + "/index.xml\nSitemap: https://elsewhere.example/map.xml")
		case "/index.xml":
			say("<sitemapindex><sitemap><loc>" + srv.URL + "/posts.xml</loc></sitemap><sitemap><loc>" + srv.URL + "/index.xml</loc></sitemap></sitemapindex>")
		case "/posts.xml":
			say(link("/2027/01/new-a", "/2015/05/marked/", "/2012/03/by-address/", "/2011/03/undated-folderless/", "/2010/02/secret/", "/2010/03/gone/", "/2010/04/home/", "/2010/05/moved/", "/2010/06/broken/", "/about/", "/tag/go/"))
		case "/2015/05/marked/":
			say(post("Marked", `<time datetime="2015-05-17T10:00:00Z">17 May</time>`))
		case "/2012/03/by-address/":
			say(post("By its address", ""))
		case "/2011/03/undated-folderless/":
			say("<html><head><title>Menu</title></head><body>Nothing</body></html>")
		case "/2010/04/home/":
			http.Redirect(w, r, "/", http.StatusFound)
		case "/2010/05/moved/":
			http.Redirect(w, r, "/2015/05/marked/", http.StatusFound)
		case "/2010/06/broken/":
			http.Error(w, "broken", http.StatusInternalServerError)
		case "/":
			say(post("Home", `<time datetime="2020-05-17T10:00:00Z">17 May</time>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	f, st, src, read := wanting(t, srv.URL+"/feed")
	if v := read(); v.State != store.ArchiveDone || v.Articles != 4 || v.Left != 0 || v.Oldest.UTC().Format("2006-01-02") != "2012-03-01" {
		t.Fatalf("%+v", v)
	}
	if n := unread(t, st, f.Now()); n != 2 {
		t.Fatalf("%d unread", n)
	}
	items, err := st.Items(t.Context(), store.Query{Now: f.Now()})
	if err != nil || items[2].Title != "Marked" || items[2].Read != true || !strings.Contains(items[2].Summary, "Marked is a post") {
		t.Fatalf("%+v %v", items, err)
	}
	for path, want := range map[string]int32{"/index.xml": 1, "/2010/02/secret/": 0, "/about/": 0, "/tag/go/": 0, "/2027/01/new-a": 0, "/2010/03/gone/": 1, "/2010/06/broken/": pageTries} {
		got := int32(0)
		if n, ok := asked.Load(path); ok {
			got = n.(*atomic.Int32).Load()
		}
		if got != want {
			t.Errorf("%s was asked %d times, want %d", path, got, want)
		}
	}
	if a, err := st.NextArchive(t.Context()); err == nil {
		t.Fatalf("still reading %+v of %s", a, src.ID)
	}
}

// rssAt is a feed with n posts at address and beside it.
func rssAt(address string, n int) string {
	var b strings.Builder
	for i := range n + 1 {
		fmt.Fprintf(&b, "<item><guid>new%d</guid><title>New %d</title><link>%s</link><pubDate>%s</pubDate></item>", i, i, strings.Replace(address, "new-a", "new-"+string(rune('a'+i)), 1),
			time.Unix(1_800_000_000, 0).AddDate(0, 0, -i-1).UTC().Format(time.RFC1123Z))
	}
	return pageOf("", b.String())
}

// A next page on a private address is refused as any other.
func TestAnArchiveStaysOffThePrivateNetwork(t *testing.T) {
	var asked atomic.Bool
	private := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked.Store(true) }))
	defer private.Close()
	f, st, src, now := fixture(t, private.URL)
	src.LastFetch, src.NextFetch = now, now.Add(time.Hour)
	if err := st.Fetched(t.Context(), src); err != nil {
		t.Fatal(err)
	}
	if err := st.WantArchive(t.Context(), src.ID, true, now); err != nil {
		t.Fatal(err)
	}
	f.Client = outbound.New("test", false)
	if _, err := f.archives(t.Context()); err != nil {
		t.Fatal(err)
	}
	all, err := st.Archives(t.Context())
	if err != nil || asked.Load() || !strings.Contains(all[src.ID].Error, "not allowed") {
		t.Fatalf("%+v %v, asked %v", all, err, asked.Load())
	}
}

func TestRunArchivesWakes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("paged"))
		if n > 3 {
			http.Error(w, "no", http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(pageOf("", entries(max(n-1, 0)*10, 10))))
	}))
	defer srv.Close()
	f, st, src, _ := wanting(t, srv.URL)
	began, then := time.Now(), f.Now()
	f.Now, f.ArchivePause = func() time.Time { return then.Add(time.Since(began)) }, time.Millisecond
	if err := st.WantArchive(t.Context(), src.ID, false, f.Now()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { defer close(ended); f.RunArchives(ctx) }()
	defer func() { cancel(); <-ended }()
	if err := st.WantArchive(ctx, src.ID, true, f.Now()); err != nil {
		t.Fatal(err)
	}
	f.WakeArchives()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		all, err := st.Archives(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if all[src.ID].State == store.ArchiveDone {
			if all[src.ID].Articles != 30 {
				t.Fatalf("%+v", all[src.ID])
			}
			return
		}
	}
	t.Fatal("not read")
}

// TestArchiveOnRealSites measures how many real blogs give older pages, a few pages each. By hand, as TestFindOnRealSites:
// OTR_SITES=sites go test ./internal/fetch -run ArchiveOnRealSites -v
func TestArchiveOnRealSites(t *testing.T) {
	want := os.Getenv("OTR_SITES")
	if want == "" {
		t.Skip("asks real sites: set OTR_SITES")
	}
	list, err := os.ReadFile("testdata/" + want + ".tsv")
	if err != nil {
		t.Fatal(err)
	}
	client := outbound.New("Mozilla/5.0 (compatible; FeedReader/1.0)", false)
	proxy := os.Getenv("OTR_SITES_PROXY")
	if proxy != "" {
		at, err := outbound.ParseProxy(proxy)
		if err != nil {
			t.Fatal(err)
		}
		client.Through(at)
		client.Lookup = func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("1.1.1.1")}, nil
		}
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var lines []string
	free := make(chan struct{}, 24)
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		kind, address, ok := strings.Cut(line, "\t")
		if !ok || kind != "blog" {
			continue
		}
		wg.Go(func() {
			free <- struct{}{}
			defer func() { <-free }()
			ctx, cancel := context.WithTimeout(t.Context(), 50*time.Second)
			defer cancel()
			f, st, _, _ := fixture(t, "http://unused.example")
			f.Client, f.Now, f.ArchivePause = client, time.Now, time.Second
			say := func(s string, args ...any) {
				mu.Lock()
				defer mu.Unlock()
				lines = append(lines, fmt.Sprintf(s, args...)+"\t"+address)
			}
			found, err := f.find(ctx, address, "", nil, proxy != "")
			if err != nil || found.List != "" {
				say("NOFEED")
				return
			}
			src, err := st.Subscribe(ctx, found.URL, "", "", "", time.Now())
			if err != nil {
				t.Error(err)
				return
			}
			if err := st.ChooseProxy(ctx, src.ID, proxy != "", time.Now()); err != nil {
				t.Error(err)
				return
			}
			src, _ = st.Source(ctx, src.ID)
			if err := f.One(ctx, *src); err != nil {
				say("FAILS %v", err)
				return
			}
			_ = st.WantArchive(ctx, src.ID, true, time.Now())
			for {
				a, err := st.NextArchive(ctx)
				if err != nil {
					v, _ := st.Archives(ctx)
					say("END\t%s\t%d articles since %s", v[src.ID].State, v[src.ID].Articles, v[src.ID].Oldest.Format("2006-01"))
					return
				}
				if a.Way != byMap && a.Pages >= 4 || a.Pages >= 7 || a.Failures > 0 {
					v, _ := st.Archives(ctx)
					say("MORE\tway %d\tpage %d\t+%d\t%d left\t%s", a.Way, a.Pages, a.Added, v[src.ID].Left, a.Error)
					return
				}
				time.Sleep(time.Until(a.NextAt))
				if err := f.archive(ctx, a); err != nil {
					v, _ := st.Archives(t.Context())
					say("SLOW\tway %d\tpage %d\t+%d\t%d left", a.Way, a.Pages, a.Added, v[src.ID].Left)
					return
				}
			}
		})
	}
	wg.Wait()
	slices.Sort(lines)
	for _, l := range lines {
		fmt.Println(l)
	}
}
