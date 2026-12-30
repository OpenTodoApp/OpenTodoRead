package fetch

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/outbound"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// aPage is a site whose pages the test writes.
type aPage struct {
	*httptest.Server
	mu    sync.Mutex
	pages map[string]string
	// each, when set, writes the n-th answer; gone answers 404.
	each  func(n int) string
	asked int
	gone  bool
}

func (p *aPage) write(path, body string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pages[path] = body
}

func newPage(t *testing.T) (*aPage, *Fetcher, *store.Store, *time.Time) {
	t.Helper()
	p := &aPage{pages: map[string]string{}}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.each != nil && !p.gone {
			p.asked++
			_, _ = w.Write([]byte(p.each(p.asked)))
			return
		}
		if body, ok := p.pages[r.URL.Path]; ok && !p.gone {
			_, _ = w.Write([]byte(body))
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(p.Close)
	st, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	now := time.Unix(1_800_000_000, 0)
	return p, &Fetcher{Store: st, Client: outbound.New("test", true), Signer: content.Signer{Key: []byte("k")}, Log: slog.New(slog.DiscardHandler),
		Now: func() time.Time { return now }}, st, &now
}

// listing is a page with the articles from..to, the newest first, without dates.
func listing(tag string, from, to int) string {
	var b strings.Builder
	b.WriteString("<title>Quay</title><main>")
	for i := from; i >= to; i-- {
		fmt.Fprintf(&b, `<%s class="entry"><a href="/story/%d">The story of the boat number %d</a></%s>`, tag, i, i, tag)
	}
	return b.String() + "</main>"
}

func titles(t *testing.T, st *store.Store) []string {
	t.Helper()
	items, err := st.Items(t.Context(), store.Query{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var all []string
	for _, it := range items {
		all = append(all, strings.TrimPrefix(it.Title, "The story of the boat number "))
	}
	return all
}

func TestAPageWithoutAFeedIsFollowed(t *testing.T) {
	p, f, st, now := newPage(t)
	p.write("/", listing("h2", 30, 1))
	found, err := f.Find(t.Context(), p.URL, "", nil)
	if err != nil || found.List == "" || len(found.Feed.Items) != 30 {
		t.Fatalf("%+v %v", found, err)
	}
	src, err := st.SubscribePage(t.Context(), found.URL, found.Title, found.SiteURL, "", store.Way{List: found.List}, *now)
	if err != nil {
		t.Fatal(err)
	}
	fetch := func() error {
		t.Helper()
		got, err := st.Source(t.Context(), src.ID)
		if err != nil {
			t.Fatal(err)
		}
		*now = now.Add(time.Hour)
		return f.One(t.Context(), *got)
	}
	// All the page ever published is not news: the ten at its top are, in its order.
	if err := fetch(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(titles(t, st), " "); got != "30 29 28 27 26 25 24 23 22 21" {
		t.Fatalf("at first: %s", got)
	}
	// Asked less often than a feed.
	got, _ := st.Source(t.Context(), src.ID)
	if !got.NextFetch.Equal(now.Add(store.PageEvery)) {
		t.Errorf("next at %s, now %s", got.NextFetch, *now)
	}
	p.write("/", listing("h2", 32, 3))
	if err := fetch(); err != nil {
		t.Fatal(err)
	}
	if got := titles(t, st); len(got) != 12 || got[0] != "32" || got[1] != "31" {
		t.Fatalf("two more: %v", got)
	}

	// The page changes shape: the list is found again by the articles already seen, and only the new one is new.
	p.write("/", `<ul><li><a href="/x">Our whole fleet of ferries</a><li><a href="/y">Tickets for the winter season</a><li><a href="/z">Where to park at the quay</a></ul>`+listing("section", 33, 4))
	if err := fetch(); err != nil {
		t.Fatal(err)
	}
	if got := titles(t, st); len(got) != 13 || got[0] != "33" {
		t.Fatalf("after a change of shape: %v", got)
	}
	got, _ = st.Source(t.Context(), src.ID)
	if got.List == found.List {
		t.Error("the list did not move")
	}

	// Nothing it knows is there: it fails with the reason, and brings nothing else in.
	p.write("/", `<ul><li><a href="/x">Our whole fleet of ferries</a><li><a href="/y">Tickets for the winter season</a><li><a href="/z">Where to park at the quay</a></ul>`)
	if err := fetch(); !errors.Is(err, feed.ErrNoList) {
		t.Fatalf("no list: %v", err)
	}
	got, _ = st.Source(t.Context(), src.ID)
	if got.Failures != 1 || !strings.Contains(got.LastError, "no longer on this page") || len(titles(t, st)) != 13 {
		t.Fatalf("%+v", got)
	}
}

func TestAFeedIsPreferredToThePage(t *testing.T) {
	p, f, _, _ := newPage(t)
	const rss = `<rss version="2.0"><channel><title>Quay</title><item><title>One</title><guid>1</guid></item></channel></rss>`
	p.write("/", listing("h2", 5, 1)+`<footer><a href="/novita/rss.xml">RSS</a></footer>`)
	p.write("/novita/rss.xml", rss)
	if found, err := f.Find(t.Context(), p.URL, "", nil); err != nil || found.List != "" || !strings.HasSuffix(found.URL, "/novita/rss.xml") {
		t.Fatalf("a feed linked in the text: %+v %v", found, err)
	}
	// A feed that is named and gone leaves the page.
	p.write("/", `<head><link rel="alternate" type="application/rss+xml" href="/gone.xml"></head>`+listing("h2", 5, 1))
	if found, err := f.Find(t.Context(), p.URL, "", nil); err != nil || found.List == "" {
		t.Fatalf("a feed that is gone: %+v %v", found, err)
	}
	p.write("/", "<p>Nothing here</p>")
	if _, err := f.Find(t.Context(), p.URL, "", nil); !errors.Is(err, ErrNoFeed) {
		t.Fatalf("nothing: %v", err)
	}
}
