package feed

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// A page can also be followed for what changes in it (OpenSpec: sources, "Watching a page for changes"): all its text, the
// price it states, or one piece of it. Which is said by a word or by the path of the piece, as WatchPage and WatchPrice
// or "main div.stock > span (2)", the second that the path selects.
const (
	WatchPage  = "page"
	WatchPrice = "price"
)

var (
	// ErrNoText says that a page has no text to watch: scripts write it in the browser, or it is not a page.
	ErrNoText = errors.New("this page has no text without its scripts")
	// ErrNoWords says that the words looked for are not on the page.
	ErrNoWords = errors.New("these words are not on the page")
)

const (
	maxWatchLines = 2_000
	maxWatchLine  = 2_000            // characters
	maxWatchText  = 200_000          // bytes
	leastWatched  = 20               // characters of a page worth watching
	maxPieces     = 3                // offered for the words of a person
	maxPiece      = 2_000            // characters of a piece offered
	maxLooked     = 2 * maxPageNodes // nodes gone through to find a piece: a page may put all it has in elements one in the other
	maxUp         = 100              // elements around a piece looked at
	maxStyle      = 2_000            // bytes of an element's style that are looked at
)

// Part is what can be watched of a page: its name, as CheckWatch takes it, and what it says now, a line for each block.
type Part struct {
	Watch, Text string
}

// Watched is a page read for what it says.
type Watched struct {
	Title string
	doc   *html.Node
	at    *url.URL
}

// nth is the end of a path that says which of the elements it selects is meant.
var nth = regexp.MustCompile(`^(.+) \((\d{1,4})\)$`)

func pieceOf(watch string) (path string, n int) {
	if m := nth.FindStringSubmatch(watch); m != nil {
		n, _ = strconv.Atoi(m[2])
		return m[1], n
	}
	return watch, 1
}

// CheckWatch refuses what does not name a part of a page.
func CheckWatch(watch string) error {
	if watch == WatchPage || watch == WatchPrice {
		return nil
	}
	path, n := pieceOf(watch)
	if n < 1 {
		return ErrPath
	}
	return CheckPath(path)
}

// ReadWatched reads a web page, to watch it.
func ReadWatched(body []byte, contentType string, at *url.URL) (*Watched, error) {
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	w := &Watched{doc: doc, at: at}
	nodes := 0
	for n := range doc.Descendants() {
		if nodes++; nodes > maxPageNodes {
			return nil, ErrNoText
		}
		if w.Title == "" && n.Type == html.ElementNode && n.Data == "title" && !within(n, "svg") {
			w.Title = text(n)
		}
	}
	return w, nil
}

// Text is what a part of the page says now; empty when the part is not there.
func (w *Watched) Text(watch string) string {
	switch watch {
	case WatchPage:
		return w.whole()
	case WatchPrice:
		return w.price()
	}
	if n := w.piece(watch); n != nil {
		return said(n, false)
	}
	return ""
}

// leastMain is how much the element that a page calls its main one must say, in characters, to stand for the page.
const leastMain = 200

// whole is the page's own content: of its main element when it has one that says something.
func (w *Watched) whole() string {
	for n := range w.doc.Descendants() {
		if n.Type == html.ElementNode && (n.Data == "main" || attr(n, "role") == "main") {
			if t := said(n, true); utf8.RuneCountInString(t) >= leastMain {
				return t
			}
			break
		}
	}
	return said(w.doc, true)
}

func (w *Watched) piece(watch string) *html.Node {
	path, n := pieceOf(watch)
	if CheckPath(path) != nil {
		return nil
	}
	sel, err := cascadia.ParseGroup(path)
	if err != nil {
		return nil
	}
	for e := range w.doc.Descendants() {
		if e.Type == html.ElementNode && sel.Match(e) {
			if n--; n == 0 {
				return e
			}
		}
	}
	return nil
}

// Parts are what is offered of the page: its price, if it states one, and all its text.
func (w *Watched) Parts() []Part {
	var all []Part
	if p := w.price(); p != "" {
		all = append(all, Part{WatchPrice, p})
	}
	if t := w.Text(WatchPage); utf8.RuneCountInString(t) >= leastWatched {
		all = append(all, Part{WatchPage, t})
	}
	return all
}

// Find gives the smallest pieces of the page that have the words, the smallest first.
func (w *Watched) Find(words string) ([]Part, error) {
	want := flat(words)
	if want == "" {
		return nil, ErrNoWords
	}
	looked := 0
	has := func(n *html.Node) bool { return strings.Contains(flat(read(n, false, &looked)), want) }
	at := child(child(w.doc, "html"), "body")
	if at == nil || !has(at) {
		return nil, ErrNoWords
	}
down:
	for looked < maxLooked {
		for c := range at.ChildNodes() {
			if c.Type == html.ElementNode && has(c) {
				at = c
				continue down
			}
		}
		break
	}
	var all []Part
	whole := w.Text(WatchPage)
	up := 0
	for n := at; up < maxUp && n != nil && n.Type == html.ElementNode && n.Data != "body" && n.Data != "html" && len(all) < maxPieces; n, up = n.Parent, up+1 {
		t := said(n, false)
		if len(all) > 0 && (utf8.RuneCountInString(t) > maxPiece || t == whole) {
			break
		}
		if len(all) > 0 && all[len(all)-1].Text == t {
			continue
		}
		if name := w.nameOf(n); name != "" {
			all = append(all, Part{name, t})
		}
	}
	if len(all) == 0 {
		return nil, ErrNoWords
	}
	return all, nil
}

// Again is the name of the piece that says exactly was, for one that the page has moved; empty when none or several do.
func (w *Watched) Again(was string) string {
	if was == "" || utf8.RuneCountInString(was) < 3 {
		return ""
	}
	found, err := w.Find(was)
	if err != nil || found[0].Text != was {
		return ""
	}
	// Its words once in the whole page, or it may be another.
	if strings.Count(flat(said(w.doc, false)), flat(was)) != 1 {
		return ""
	}
	return found[0].Watch
}

// plainID is an id a person wrote, not one a build or a database made up.
var plainID = regexp.MustCompile(`^[a-zA-Z][a-zA-Z_-]*$`)

// nameOf is a path that leads to n, from the nearest element with an id of its own, and which of those it selects n is.
func (w *Watched) nameOf(n *html.Node) string {
	var steps []string
	for e := n; e != nil && e.Type == html.ElementNode && e.Data != "html"; e = e.Parent {
		if id := attr(e, "id"); plainID.MatchString(id) && !madeUp(id) && plain.MatchString(e.Data) {
			steps = append([]string{e.Data + "#" + id}, steps...)
			break
		}
		steps = append([]string{ownStep(e)}, steps...)
	}
	for len(steps) > 1 && len(strings.Join(steps, " > ")) > maxPath-10 {
		steps = steps[1:]
	}
	path := strings.Join(steps, " > ")
	if CheckPath(path) != nil {
		return ""
	}
	sel, err := cascadia.ParseGroup(path)
	if err != nil {
		return ""
	}
	i := 0
	for e := range w.doc.Descendants() {
		if e.Type != html.ElementNode || !sel.Match(e) {
			continue
		}
		if i++; e == n {
			break
		}
	}
	switch {
	case i == 1:
		return path
	case i > 1 && i < 10_000:
		return path + " (" + strconv.Itoa(i) + ")"
	}
	return ""
}

// ownStep names an element by its tag and its own classes: unlike step, which looks for what a list has in common.
func ownStep(n *html.Node) string {
	if !plain.MatchString(n.Data) {
		return "*"
	}
	return strings.Join(append([]string{n.Data}, classes(n)...), ".")
}

func child(n *html.Node, tag string) *html.Node {
	if n == nil {
		return nil
	}
	for c := range n.ChildNodes() {
		if c.Type == html.ElementNode && c.Data == tag {
			return c
		}
	}
	return nil
}

func flat(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

var (
	unsaid = map[string]bool{"script": true, "style": true, "noscript": true, "template": true, "svg": true, "iframe": true, "head": true,
		"canvas": true, "video": true, "audio": true, "object": true, "textarea": true, "select": true, "datalist": true, "math": true}
	// around are the parts of a page that are on every page of its site.
	around = map[string]bool{"nav": true, "footer": true, "dialog": true}
	inLine = map[string]bool{"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true, "cite": true, "code": true, "data": true, "del": true,
		"dfn": true, "em": true, "font": true, "i": true, "ins": true, "kbd": true, "label": true, "mark": true, "q": true, "s": true, "samp": true,
		"small": true, "span": true, "strong": true, "sub": true, "sup": true, "time": true, "u": true, "var": true, "wbr": true, "img": true}
	consent    = regexp.MustCompile(`(?i)(^|[-_ ])(cookies?|consent|gdpr)($|[-_ ])`)
	notDisplay = regexp.MustCompile(`(?i)(display\s*:\s*none|visibility\s*:\s*hidden)`)
)

// said is the text of n as a person reads it, a line for each block. Of a whole page, what is around its content on
// every page of the site, and what a screen reader is told to skip, are left out.
func said(n *html.Node, whole bool) string { return read(n, whole, new(int)) }

// read is said, and adds to looked how much it went through: a node, and one more for each hundred bytes of text.
func read(n *html.Node, whole bool, looked *int) string {
	var lines []string
	var b strings.Builder
	size, chars, space := 0, 0, false
	full := func() bool { return len(lines) >= maxWatchLines || size >= maxWatchText }
	write := func(text string) {
		for _, r := range text {
			switch {
			case chars >= maxWatchLine:
				return
			case unicode.IsSpace(r):
				space = chars > 0
				continue
			case space:
				b.WriteByte(' ')
				chars++
			}
			b.WriteRune(r)
			chars++
			space = false
		}
	}
	end := func() {
		if chars > 0 && !full() {
			size += b.Len()
			lines = append(lines, b.String())
		}
		b.Reset()
		chars, space = 0, false
	}
	var walk func(*html.Node)
	walk = func(e *html.Node) {
		for c := range e.ChildNodes() {
			if *looked++; full() {
				return
			}
			switch {
			case c.Type == html.TextNode:
				*looked += len(c.Data) / 100
				write(c.Data)
			case c.Type != html.ElementNode || unsaid[c.Data] || hidden(c) || whole && (around[c.Data] || apart(c)):
			case inLine[c.Data]:
				walk(c)
			case c.Data == "button" || c.Data == "input":
				write(" ")
				walk(c)
				write(" ")
			default:
				end()
				walk(c)
				end()
			}
		}
	}
	walk(n)
	end()
	return strings.Join(lines, "\n")
}

func hidden(n *html.Node) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool {
		return a.Key == "hidden" && a.Val != "until-found" || a.Key == "style" && notDisplay.MatchString(a.Val[:min(len(a.Val), maxStyle)])
	})
}

func apart(n *html.Node) bool {
	role := attr(n, "role")
	return attr(n, "aria-hidden") == "true" || role == "navigation" || role == "contentinfo" || role == "dialog" ||
		n.Data != "body" && consent.MatchString(attr(n, "class")+" "+attr(n, "id"))
}

// price is the price the page states for machines, as shops do for search engines: "€49.90".
func (w *Watched) price() string {
	meta := map[string]string{}
	var item, currency string
	for n := range w.doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "script":
			if strings.Contains(strings.ToLower(attr(n, "type")), "ld+json") && n.FirstChild != nil {
				if p := offered(n.FirstChild.Data); p != "" {
					return p
				}
			}
		case "meta":
			if name := firstOf(attr(n, "property"), attr(n, "name")); name != "" && meta[name] == "" {
				meta[name] = attr(n, "content")
			}
		}
		switch attr(n, "itemprop") {
		case "price", "lowPrice":
			if item == "" {
				item = firstOf(attr(n, "content"), text(n))
			}
		case "priceCurrency":
			if currency == "" {
				currency = firstOf(attr(n, "content"), text(n))
			}
		}
	}
	for _, name := range []string{"product:price", "og:price"} {
		if p := money(meta[name+":amount"], meta[name+":currency"]); p != "" {
			return p
		}
	}
	return money(item, currency)
}

// offered is the price of the product in a block of JSON-LD.
func offered(data string) string {
	if len(data) > 1<<20 {
		return ""
	}
	d := json.NewDecoder(strings.NewReader(data))
	d.UseNumber()
	var doc any
	if d.Decode(&doc) != nil {
		return ""
	}
	var product func(v any, depth int) string
	product = func(v any, depth int) string {
		if depth > 6 {
			return ""
		}
		switch v := v.(type) {
		case []any:
			for _, x := range v {
				if p := product(x, depth+1); p != "" {
					return p
				}
			}
		case map[string]any:
			if isA(v, "Product", "ProductGroup") {
				if p := offer(v["offers"], "", depth+1); p != "" {
					return p
				}
			}
			for _, k := range []string{"@graph", "mainEntity", "hasVariant", "itemListElement"} {
				if p := product(v[k], depth+1); p != "" {
					return p
				}
			}
		}
		return ""
	}
	return product(doc, 0)
}

func isA(v map[string]any, names ...string) bool {
	switch t := v["@type"].(type) {
	case string:
		return slices.Contains(names, t)
	case []any:
		return slices.ContainsFunc(t, func(x any) bool { s, _ := x.(string); return slices.Contains(names, s) })
	}
	return false
}

func offer(v any, currency string, depth int) string {
	if depth > 8 {
		return ""
	}
	switch v := v.(type) {
	case []any:
		for _, x := range v {
			if p := offer(x, currency, depth+1); p != "" {
				return p
			}
		}
	case map[string]any:
		if c := word(v["priceCurrency"]); c != "" {
			currency = c
		}
		for _, k := range []string{"price", "lowPrice"} {
			if p := money(word(v[k]), currency); p != "" {
				return p
			}
		}
		for _, k := range []string{"priceSpecification", "offers"} {
			if p := offer(v[k], currency, depth+1); p != "" {
				return p
			}
		}
	}
	return ""
}

func word(v any) string {
	switch v := v.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	}
	return ""
}

var (
	amount  = regexp.MustCompile(`^\d{1,12}(\.\d{1,6})?$`)
	aCode   = regexp.MustCompile(`^[A-Z]{3}$`)
	symbols = map[string]string{"EUR": "€", "USD": "$", "GBP": "£", "JPY": "¥", "INR": "₹", "UAH": "₴"}
)

// money writes a price the same way whenever it is the same: "49", "49.0" and "49.00" are one.
func money(n, currency string) string {
	n = strings.TrimSpace(n)
	if n == "" || utf8.RuneCountInString(n) > 40 || !strings.ContainsAny(n, "0123456789") {
		return ""
	}
	if amount.MatchString(n) {
		v, err := strconv.ParseFloat(n, 64)
		if err != nil || v == 0 {
			return ""
		}
		n = strings.TrimSuffix(strconv.FormatFloat(v, 'f', 2, 64), ".00")
	} else {
		n = strings.Join(strings.Fields(n), " ")
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	switch {
	case symbols[currency] != "" && !strings.Contains(n, symbols[currency]):
		return symbols[currency] + n
	case symbols[currency] == "" && aCode.MatchString(currency) && !strings.Contains(n, currency):
		return n + " " + currency
	}
	return n
}
