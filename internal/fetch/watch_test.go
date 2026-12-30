package fetch

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/feed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// watching follows a part of the page at / of a site the test writes, and gives a way to look at it again.
func watching(t *testing.T, body, part string) (*aPage, *store.Store, func() error, func() *store.Source) {
	t.Helper()
	p, f, st, now := newPage(t)
	f.LookWait = time.Nanosecond
	p.write("/", body)
	src, err := st.SubscribePage(t.Context(), p.URL+"/", "", "", "", store.Way{Watch: part}, *now)
	if err != nil {
		t.Fatal(err)
	}
	source := func() *store.Source {
		t.Helper()
		got, err := st.Source(t.Context(), src.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	look := func() error {
		t.Helper()
		*now = now.Add(3 * time.Hour)
		return f.One(t.Context(), *source())
	}
	if err := look(); err != nil {
		t.Fatal(err)
	}
	if got := titles(t, st); len(got) != 0 {
		t.Fatalf("the first look is no change: %v", got)
	}
	return p, st, look, source
}

func must(t *testing.T, look func() error, st *store.Store, want ...string) {
	t.Helper()
	if err := look(); err != nil {
		t.Fatal(err)
	}
	if got := titles(t, st); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("articles %q, want %q", got, want)
	}
}

func terms(lines ...string) string {
	return "<title>Terms</title><main><h1>Terms of service</h1><p>You may use this service at home.</p><p>We keep your data for a year.</p><p>Write to us for any question.</p><p>" +
		strings.Join(lines, "</p><p>") + "</p></main>"
}

func TestAPriceThatChanges(t *testing.T) {
	price := func(n string) string {
		return `<title>Lamp</title><meta property="og:price:amount" content="` + n + `"><meta property="og:price:currency" content="EUR"><p>Now ` + n + `</p>`
	}
	p, st, look, source := watching(t, price("49.00"), feed.WatchPrice)
	if src := source(); !src.NextFetch.Equal(src.LastFetch.Add(store.PageEvery)) || src.Title != "Lamp" {
		t.Errorf("asked as often as a page: %+v", src)
	}
	p.write("/", price("49"))
	must(t, look, st)
	p.write("/", price("39.00"))
	must(t, look, st, "€49 → €39")
	must(t, look, st, "€49 → €39")
	p.write("/", price("49.00"))
	must(t, look, st, "€39 → €49", "€49 → €39")
	items, _ := st.Items(t.Context(), store.Query{Limit: 1})
	it, err := st.Item(t.Context(), items[0].ID)
	if err != nil || it.Content != "<p><del>€39</del> <ins>€49</ins></p>" || it.URL != p.URL+"/" || it.Page.When != store.PagesNever {
		t.Errorf("%+v %v", it, err)
	}
}

func TestWhatIsNoChange(t *testing.T) {
	n := 0
	noise := func(ago, views string) string {
		n++
		return terms("Written "+ago+" ago", views+" views", "98% of the "+views+" user reviews ("+views+") are good.", "Last updated: 3 March 2026, 14:0"+fmt.Sprint(n%10), "Our offices are in Turin.")
	}
	p, st, look, _ := watching(t, noise("3 minutes", "1,204"), feed.WatchPage)
	p.write("/", noise("5 hours", "1,377"))
	must(t, look, st)
	// The same lines in another order.
	p.write("/", terms("Our offices are in Turin.", "Written 6 hours ago", "98% of the 1,400 user reviews (1,400) are good.", "1,400 views"))
	must(t, look, st)
	p.write("/", terms("Our offices are in Milan.", "Written 7 hours ago", "98% of the 1,400 user reviews (1,400) are good.", "1,401 views"))
	must(t, look, st, "Our offices are in Turin. → Our offices are in Milan.")
}

func TestSomethingElseAtEachRequest(t *testing.T) {
	p, st, look, _ := watching(t, terms("Our offices are in Turin."), feed.WatchPage)
	p.each = func(n int) string {
		return terms("Our offices are in Turin.", fmt.Sprintf("Read also: story number %d of today", n))
	}
	must(t, look, st)
	must(t, look, st)
	p.each = func(n int) string {
		return terms("We moved to a new house.", fmt.Sprintf("Read also: story number %d of today", n))
	}
	must(t, look, st, "Our offices are in Turin. → We moved to a new house.")
}

func TestAPageOutOfOrder(t *testing.T) {
	good := terms("Our offices are in Turin.")
	p, st, look, _ := watching(t, good, feed.WatchPage)
	p.write("/", "<title>Hold on</title><p>We are checking your browser before you enter.</p>")
	must(t, look, st)
	p.write("/", good)
	must(t, look, st)
	// One that stays is told, at the second look.
	p.write("/", "<title>Closed</title><p>This service has ended. Thank you.</p>")
	must(t, look, st)
	must(t, look, st, "This service has ended. Thank you.")
}

func TestAPieceThatMovesOrGoes(t *testing.T) {
	p, st, look, source := watching(t, `<title>Lamp</title><main><p class="stock">Sold out</p><p>Other</p></main>`, "main > p.stock")
	p.write("/", `<title>Lamp</title><section><div><p>Other</p></div><div><b>Sold out</b></div></section>`)
	must(t, look, st)
	if source().Watch == "main > p.stock" {
		t.Error("the piece was not found again")
	}
	p.write("/", `<title>Lamp</title><section><div><p>Other</p></div></section>`)
	must(t, look, st)
	must(t, look, st, "− Sold out")
	must(t, look, st, "− Sold out")
	p.write("/", `<title>Lamp</title><section><div><p>Other</p></div><div><b>In stock</b></div></section>`)
	must(t, look, st, "In stock", "− Sold out")
}

func TestAWatchedPageThatFails(t *testing.T) {
	p, st, look, source := watching(t, terms("One"), feed.WatchPage)
	p.write("/", "")
	p.gone = true
	if err := look(); err == nil || source().Failures != 1 {
		t.Fatalf("%v %+v", err, source())
	}
	p.gone = false
	p.write("/", terms("One"))
	must(t, look, st)
	p.write("/", "<script>"+strings.Repeat("x", 10)+"</script>")
	must(t, look, st) // no text at all: in doubt
	if _, err := st.Watched(t.Context(), source().ID); errors.Is(err, store.ErrNotFound) {
		t.Fatal("what it said is lost")
	}
}

func TestAChangeIsEscaped(t *testing.T) {
	p, st, look, _ := watching(t, terms("One"), feed.WatchPage)
	p.write("/", terms("One", "&lt;img src=x onerror=alert(1)&gt; is a tag"))
	must(t, look, st, "<img src=x onerror=alert(1)> is a tag")
	items, _ := st.Items(t.Context(), store.Query{Limit: 1})
	if it, _ := st.Item(t.Context(), items[0].ID); strings.Contains(it.Content, "<img") {
		t.Errorf("a tag came through: %s", it.Content)
	}
}
