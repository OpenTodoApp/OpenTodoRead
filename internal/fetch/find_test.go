package fetch

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
)

// rss is a feed with one article, of the day the tests live in unless date says another.
func rss(title string, date time.Time) string {
	return fmt.Sprintf(`<rss version="2.0"><channel><title>%s</title><item><title>One</title><guid>1</guid><pubDate>%s</pubDate></item></channel></rss>`, title, date.Format(time.RFC1123Z))
}

func TestFindsTheFeed(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	fresh, old := rss("Quay", now.Add(-time.Hour)), rss("Old quay", now.AddDate(-2, 0, 0))
	const empty = `<rss version="2.0"><channel><title>Jobs</title></channel></rss>`
	const nothing = "<p>Nothing here</p>"
	named := func(paths ...string) (head string) {
		for _, p := range paths {
			head += `<link rel="alternate" type="application/rss+xml" href="` + p + `">`
		}
		return head
	}
	for name, c := range map[string]struct {
		pages map[string]string
		ask   string // the path of the address, "/" when empty
		want  string // the path found; "page" for the page itself, "none" for nothing
	}{
		"named":                                  {pages: map[string]string{"/": named("/a.xml"), "/a.xml": fresh}, want: "/a.xml"},
		"named second, the first is gone":        {pages: map[string]string{"/": named("/gone", "/a.xml"), "/a.xml": fresh}, want: "/a.xml"},
		"named and silent for years":             {pages: map[string]string{"/": named("/a.xml"), "/a.xml": old}, want: "/a.xml"},
		"not that of the comments":               {pages: map[string]string{"/": named("/home/x"), "/home/x": rss("Comments on: Home", now), "/feed/": fresh}, want: "/feed/"},
		"not one without articles":               {pages: map[string]string{"/": named("/jobs"), "/jobs": empty, "/rss.xml": fresh}, want: "/rss.xml"},
		"one without articles is all there is":   {pages: map[string]string{"/": named("/jobs"), "/jobs": empty}, want: "/jobs"},
		"at a usual address":                     {pages: map[string]string{"/": listing("h2", 5, 1), "/atom.xml": fresh}, want: "/atom.xml"},
		"on a page that lists the site's feeds":  {pages: map[string]string{"/": `<a href="/rss">RSS</a>`, "/rss": `<a href="/rss/sport.xml">Sport</a><a href="/rss/home.xml">Home</a>`, "/rss/sport.xml": rss("Sport", now), "/rss/home.xml": fresh}, want: "/rss/home.xml"},
		"a list by subject stands for no one":    {pages: map[string]string{"/": listing("h2", 5, 1) + `<a href="/rss">RSS</a>`, "/rss": `<a href="/rss/a">A</a><a href="/rss/b">B</a><a href="/rss/c">C</a><a href="/rss/d">D</a>`, "/rss/a": fresh}, want: "page"},
		"of the blog":                            {pages: map[string]string{"/": `<a href="/journal">Blog</a>`, "/journal": named("/journal/a.xml"), "/journal/a.xml": fresh}, want: "/journal/a.xml"},
		"usual, of the blog":                     {pages: map[string]string{"/": `<a href="/journal">Blog</a>`, "/journal": nothing, "/journal/feed.rss": fresh}, want: "/journal/feed.rss"},
		"behind a page that chooses a language":  {pages: map[string]string{"/": `<meta http-equiv="refresh" content="0; url=/en/">`, "/en/": named("/en/a.xml"), "/en/a.xml": fresh}, want: "/en/a.xml"},
		"below the page before the whole site's": {pages: map[string]string{"/show": listing("h2", 5, 1), "/show/feed": fresh, "/feed": rss("All", now)}, ask: "/show", want: "/show/feed"},
		"the page before the whole site's":       {pages: map[string]string{"/show": listing("h2", 5, 1), "/feed": fresh}, ask: "/show", want: "page"},
		"the whole site's when the page is bare": {pages: map[string]string{"/about": nothing, "/feed": fresh}, ask: "/about", want: "/feed"},
		"the page rather than a silent feed":     {pages: map[string]string{"/": listing("h2", 5, 1), "/feed": old}, want: "page"},
		"a silent feed rather than nothing":      {pages: map[string]string{"/": nothing, "/feed": old}, want: "/feed"},
		"the site of an article":                 {pages: map[string]string{"/2026/a": `<meta property="og:type" content="article">` + listing("h2", 5, 1), "/": named("/all.xml"), "/all.xml": fresh}, ask: "/2026/a", want: "/all.xml"},
		"not the comments below an article":      {pages: map[string]string{"/a/": `<link rel="alternate" type="application/rss+xml" title="Comments Feed" href="/a/feed/">`, "/a/feed/": rss("A – Quay", now), "/feed/": fresh}, ask: "/a/", want: "/feed/"},
		"comments when they are all there is":    {pages: map[string]string{"/a/": `<link rel="alternate" type="application/rss+xml" title="Comments Feed" href="/a/feed/">`, "/a/feed/": rss("Comments on: A", now)}, ask: "/a/", want: "/a/feed/"},
		"the site of a page that is gone":        {pages: map[string]string{"/": named("/all.xml"), "/all.xml": fresh}, ask: "/2020/gone", want: "/all.xml"},
		"nothing":                                {pages: map[string]string{"/": nothing}, want: "none"},
	} {
		t.Run(name, func(t *testing.T) {
			p, f, _, _ := newPage(t)
			for path, body := range c.pages {
				p.write(path, body)
			}
			found, err := f.Find(t.Context(), p.URL+c.ask, "", nil)
			got := "none"
			if err == nil {
				if got = strings.TrimPrefix(found.URL, p.URL); found.List != "" {
					got = "page"
				}
			} else if !errors.Is(err, ErrNoFeed) {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("found %s, want %s", got, c.want)
			}
		})
	}
}

// A site that keeps its pages for browsers may keep its feed for readers; one that says "too many" is left alone; and a
// site that names feeds without end is asked a few times.
func TestFindIsPolite(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var asks atomic.Int32
	var answer http.HandlerFunc
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asks.Add(1); answer(w, r) }))
	defer srv.Close()
	f := &Fetcher{Client: outbound.New("test", true), Now: func() time.Time { return now }}

	answer = func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/news/feed/" {
			_, _ = w.Write([]byte(rss("Quay", now)))
			return
		}
		w.WriteHeader(403)
	}
	if found, err := f.Find(t.Context(), srv.URL+"/news", "", nil); err != nil || !strings.HasSuffix(found.URL, "/news/feed/") {
		t.Errorf("%+v %v", found, err)
	}

	asks.Store(0)
	answer = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) }
	if _, err := f.Find(t.Context(), srv.URL, "", nil); err == nil || !strings.Contains(err.Error(), "429") || asks.Load() != 1 {
		t.Errorf("%d requests, %v", asks.Load(), err)
	}

	asks.Store(0)
	answer = func(w http.ResponseWriter, _ *http.Request) {
		for i := range 60 {
			fmt.Fprintf(w, `<link rel="alternate" type="application/rss+xml" href="/n%d"><a href="/rss/%d">RSS</a><a href="/s%d">Blog</a>`, i, i, i)
		}
	}
	if found, err := f.Find(t.Context(), srv.URL, "", nil); err == nil && found.List == "" || asks.Load() > searchAsks+1 {
		t.Errorf("%d requests, %v", asks.Load(), err)
	}
}

// A feed that cannot answer now is found all the same, without its articles; a network without feeds is not asked at all.
func TestFindAFeedThatDoesNotAnswerNow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			w.WriteHeader(503)
			return
		}
		_, _ = w.Write([]byte(`<title>Quay</title><link rel="alternate" type="application/rss+xml" href="/a.xml">`))
	}))
	defer srv.Close()
	f := &Fetcher{Client: outbound.New("test", true), Now: time.Now}
	if found, err := f.Find(t.Context(), srv.URL, "", nil); err != nil || !found.Silent || found.Feed != nil || found.Title != "Quay" || found.URL != srv.URL+"/a.xml" {
		t.Errorf("%+v %v", found, err)
	}
	var closed ClosedError
	if _, err := f.Find(t.Context(), "https://www.instagram.com/quay", "", nil); !errors.As(err, &closed) || closed.Network != "Instagram" {
		t.Errorf("%v", err)
	}
}

// A site that wants a name and a password is not searched: the person is asked for them.
func TestFindStopsWhereALoginIsAsked(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var asked atomic.Int32
	page := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		switch {
		case r.URL.Path == "/" && page != "":
			_, _ = w.Write([]byte(page))
		case r.URL.Path == "/feed/":
			_, _ = w.Write([]byte(rss("Public", now)))
		default:
			w.Header().Set("WWW-Authenticate", `Basic realm="quay"`)
			w.WriteHeader(401)
		}
	}))
	defer srv.Close()
	f := &Fetcher{Client: outbound.New("test", true), Now: func() time.Time { return now }}
	for name, c := range map[string]struct {
		page string
		asks int32
	}{"the address": {"", 1}, "the feed it names": {`<link rel="alternate" type="application/rss+xml" href="/private.xml">`, 2}} {
		page = c.page
		asked.Store(0)
		var asks *LoginError
		if found, err := f.Find(t.Context(), srv.URL+"/", "", nil); !errors.As(err, &asks) || asked.Load() != c.asks {
			t.Errorf("%s: %+v %v, %d requests", name, found, err, asked.Load())
		}
	}
}

func TestOtherName(t *testing.T) {
	for address, want := range map[string]string{
		"https://example.com/a": "https://www.example.com/a", "https://www.example.com/a": "https://example.com/a",
		"https://blog.example.com/": "", "http://127.0.0.1:80/": "", "http://localhost/": "",
	} {
		u, err := url.Parse(address)
		if got := otherName(u); err != nil || got != want {
			t.Errorf("%s: %q, want %q", address, got, want)
		}
	}
}

// The server of an account says where its page is; when it says nothing, the page is where most servers keep it.
func TestAccountPage(t *testing.T) {
	p, f, _, _ := newPage(t)
	p.write("/finger", `{"links":[{"rel":"http://webfinger.net/rel/profile-page","href":"https://social.example/@ada"}]}`)
	for asks, want := range map[string]string{"/finger": "https://social.example/@ada", "/gone": "https://example.com/@ada"} {
		if got := f.accountPage(t.Context(), "https://example.com/@ada", p.URL+asks, false); got != want {
			t.Errorf("%s: %s", asks, got)
		}
	}
}
