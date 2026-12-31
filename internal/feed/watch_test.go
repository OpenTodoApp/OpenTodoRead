package feed

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

const shop = `<html><head><title>Lamp | Shop</title>
<script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"Organization"},{"@type":"Product","name":"Lamp","offers":{"@type":"AggregateOffer","priceCurrency":"EUR","offers":[{"@type":"Offer","price":49.0}]}}]}</script></head>
<body><nav><a href="/">Home</a></nav><div class="cookie-banner">We use cookies</div>
<main id="product"><h1>Lamp</h1><p>A lamp of <b>br</b>ass.</p><div class="buy"><span class="price">€</span><span>49</span> <button>Add to cart</button></div>
<ul><li class="row">Delivery: 3 days</li><li class="row">Stock: <strong>Sold out</strong></li></ul><script>var x = 1</script><p hidden>Secret</p></main>
<footer>© Shop</footer></body></html>`

func watched(t *testing.T, body string) *Watched {
	t.Helper()
	at, _ := url.Parse("https://shop.test/lamp")
	w, err := ReadWatched([]byte(body), "text/html; charset=utf-8", at)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestWatchedPage(t *testing.T) {
	w := watched(t, shop)
	if w.Title != "Lamp | Shop" {
		t.Errorf("title %q", w.Title)
	}
	if got, want := w.Text(WatchPage), "Lamp\nA lamp of brass.\n€49 Add to cart\nDelivery: 3 days\nStock: Sold out"; got != want {
		t.Errorf("the page says %q, want %q", got, want)
	}
	parts := w.Parts()
	if len(parts) != 2 || parts[0] != (Part{WatchPrice, "€49"}) || parts[1].Watch != WatchPage {
		t.Errorf("parts %+v", parts)
	}
	if got := watched(t, `<div id="root"></div><script>app()</script>`).Parts(); len(got) != 0 {
		t.Errorf("a page made by a script: %+v", got)
	}
}

func TestPieces(t *testing.T) {
	w := watched(t, shop)
	found, err := w.Find("  sold OUT ")
	if err != nil || len(found) < 2 || found[0].Text != "Sold out" || found[1].Text != "Stock: Sold out" {
		t.Fatalf("%+v %v", found, err)
	}
	for _, p := range found {
		if err := CheckWatch(p.Watch); err != nil || w.Text(p.Watch) != p.Text {
			t.Errorf("%q leads to %q, want %q (%v)", p.Watch, w.Text(p.Watch), p.Text, err)
		}
	}
	if found[1].Watch != "main#product > ul > li.row (2)" {
		t.Errorf("the second row is %q", found[1].Watch)
	}
	if _, err := w.Find("out of this world"); err != ErrNoWords {
		t.Errorf("words that are not there: %v", err)
	}
	moved := watched(t, `<title>Lamp</title><section><p>New look</p><div><em>Sold out</em></div></section>`)
	if moved.Text(found[0].Watch) != "" || moved.Text(moved.Again("Sold out")) != "Sold out" || moved.Again("Sold") != "" {
		t.Errorf("the piece is found again as %q", moved.Again("Sold out"))
	}
	if got := watched(t, `<p>Sold out</p><p>Sold out</p>`).Again("Sold out"); got != "" {
		t.Errorf("one of two: %q", got)
	}
	for _, bad := range []string{"", "a:has(b)", "p (0)", "p\\", strings.Repeat("a > ", 200) + "a"} {
		if CheckWatch(bad) == nil {
			t.Errorf("%q names a part", bad)
		}
	}
}

// A page that means harm costs a bounded work: one that puts all it says in hundreds of elements, one in the other.
func TestDeepPages(t *testing.T) {
	deep := strings.Repeat("<div>", 480)
	for name, body := range map[string]string{
		"text":     deep + "<p>Sold out</p>" + strings.Repeat("a b ", 1<<20),
		"space":    deep + "<p>Sold out</p>" + strings.Repeat(" ", 4<<20),
		"elements": deep + "<p>Sold out</p>" + strings.Repeat("<i style='color:red'></i>", 150_000),
	} {
		w := watched(t, body)
		start := time.Now()
		found, err := w.Find("sold out")
		if err != nil || !strings.HasPrefix(found[0].Text, "Sold out") {
			t.Errorf("%s: %v", name, err)
		}
		if took := time.Since(start); took > 10*time.Second { // it was minutes
			t.Errorf("%s: %s", name, took)
		}
	}
	if got := watched(t, "<p>"+strings.Repeat("ab  ", maxWatchLine)+"</p>").Text("p"); len(got) > maxWatchLine {
		t.Errorf("a line of %d characters", len(got))
	}
}

func TestPrices(t *testing.T) {
	for body, want := range map[string]string{
		`<meta property="product:price:amount" content="1299.90"><meta property="product:price:currency" content="usd">`:                              "$1299.90",
		`<div itemprop="offers"><span itemprop="price" content="20.00">20 fr.</span><meta itemprop="priceCurrency" content="CHF"></div>`:              "20 CHF",
		`<span itemprop="price">1.299,00 €</span><meta itemprop="priceCurrency" content="EUR">`:                                                       "1.299,00 €",
		`<script type="application/ld+json">[{"@type":["Product","Thing"],"offers":[{"price":"0"},{"price":"12.5","priceCurrency":"GBP"}]}]</script>`: "£12.50",
		`<script type="application/ld+json">{broken</script><p>€10</p>`:                                                                               "",
		`<span itemprop="price">Call us</span>`: "",
	} {
		if got := watched(t, body).Text(WatchPrice); got != want {
			t.Errorf("%s: %q, want %q", body, got, want)
		}
	}
}
