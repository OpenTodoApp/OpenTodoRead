package feed

import (
	"bytes"
	"errors"
	"math"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"

	stdhtml "html"
)

// A site without a feed is followed by its page: the links of one of its lists are its articles (OpenSpec: sources,
// "Following a page without a feed"). Which links is said by a path, a small part of CSS such as
// "main article > h2 > a": Read proposes the lists it finds, best first, and the person chooses.

// List is a list of links on a page.
type List struct {
	// Path selects its links.
	Path string
	// Feed has them as articles, in the page's order.
	Feed *Feed
}

// ErrNoList says that a page has none of the links looked for.
var ErrNoList = errors.New("the list of articles is no longer on this page")

// ErrPath says that a path is not one ParsePage reads.
var ErrPath = errors.New("not the path of a list of links")

const (
	maxPageNodes = 200_000 // of a page: the longest archives have a few tens of thousands
	maxPageLinks = 5_000   // looked at in a page
	maxPageItems = 200     // articles taken from a page
	maxLists     = 8       // proposed for a page
	maxPath      = 300     // characters of a path
	fewestLinks  = 3       // that make a list
)

// CheckPath refuses a path that ParsePage would not read. Pseudo-classes are left out: they can make a page slow to read.
func CheckPath(path string) error {
	if path == "" || len(path) > maxPath || strings.ContainsAny(path, ":\\") {
		return ErrPath
	}
	if _, err := cascadia.ParseGroup(path); err != nil {
		return ErrPath
	}
	return nil
}

// ParsePage reads the links that path selects in a web page as the articles of a feed.
func ParsePage(body []byte, contentType string, base *url.URL, path string) (*Feed, error) {
	if err := CheckPath(path); err != nil {
		return nil, err
	}
	p, err := readPage(body, contentType, base)
	if err != nil {
		return nil, err
	}
	sel, err := cascadia.ParseGroup(path)
	if err != nil {
		return nil, ErrPath
	}
	f := p.feed(p.selected(sel))
	if len(f.Items) == 0 {
		return nil, ErrNoList
	}
	return f, nil
}

// Lists proposes the lists of links of a web page that may be its articles, the most likely first.
func Lists(body []byte, contentType string, base *url.URL) ([]List, error) {
	p, err := readPage(body, contentType, base)
	if err != nil {
		return nil, err
	}
	groups := map[string][]*link{}
	var order []string
	steps := map[*html.Node]string{}
	for _, l := range p.links {
		key := chain(l.node, steps)
		if groups[key] == nil {
			order = append(order, key)
		}
		groups[key] = append(groups[key], l)
	}
	type found struct {
		List
		score float64
	}
	best := map[string]int{} // by the addresses they lead to: an article's image, title and "Read more" are one list
	var all []found
	for _, key := range order {
		links := groups[key]
		addresses := map[string]bool{}
		for _, l := range links {
			addresses[l.url] = true
		}
		if len(addresses) < fewestLinks {
			continue
		}
		// What the path selects is what the person is shown, also where it takes in links that differ a little.
		path, links := p.pathOf(key)
		f := p.feed(links)
		if len(f.Items) < fewestLinks {
			continue
		}
		g := found{List{Path: path, Feed: f}, p.score(links, f)}
		names := make([]string, 0, len(f.Items))
		for _, it := range f.Items {
			names = append(names, it.URL)
		}
		slices.Sort(names)
		same := strings.Join(names, "\n")
		if i, ok := best[same]; !ok {
			best[same] = len(all)
			all = append(all, g)
		} else if g.score > all[i].score {
			all[i] = g
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	lists := make([]List, 0, maxLists)
	for _, g := range all[:min(maxLists, len(all))] {
		if g.score >= enough {
			lists = append(lists, g.List)
		}
	}
	return lists, nil
}

type link struct {
	node *html.Node
	url  string
}

type page struct {
	at, base           *url.URL // where it was found, and what its addresses are relative to
	title, description string
	links              []*link
}

func readPage(body []byte, contentType string, at *url.URL) (*page, error) {
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return nil, err
	}
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}
	p := &page{at: at, base: at}
	nodes := 0
	for n := range doc.Descendants() {
		if nodes++; nodes > maxPageNodes {
			break
		}
		if n.Type != html.ElementNode {
			continue
		}
		switch n.Data {
		case "base":
			p.base = rebase(at, attr(n, "href"))
		case "title":
			if p.title == "" && !within(n, "svg") {
				p.title = text(n)
			}
		case "meta":
			if strings.EqualFold(attr(n, "name"), "description") && p.description == "" {
				p.description = strings.Join(strings.Fields(attr(n, "content")), " ")
			}
		case "a":
			if u := p.address(attr(n, "href")); u != "" && len(p.links) < maxPageLinks {
				p.links = append(p.links, &link{n, u})
			}
		}
	}
	return p, nil
}

// address is where a link leads, without what only tells where it was found; empty when it leads to the page itself or
// to nothing Read could open.
func (p *page) address(href string) string {
	u, err := url.Parse(resolve(p.base, href))
	if err != nil || u.Host == "" || u.User != nil {
		return ""
	}
	u.Fragment, u.RawFragment = "", ""
	if strings.Contains(u.RawQuery, "utm_") {
		q := u.Query()
		for k := range q {
			if strings.HasPrefix(k, "utm_") {
				q.Del(k)
			}
		}
		u.RawQuery = q.Encode()
	}
	if u.Host == p.at.Host && strings.TrimSuffix(u.Path, "/") == strings.TrimSuffix(p.at.Path, "/") && u.RawQuery == p.at.RawQuery {
		return ""
	}
	return u.String()
}

// feed reads links as articles, each address once.
func (p *page) feed(links []*link) *Feed {
	f := &Feed{Title: p.title, Description: p.description, SiteURL: p.at.String()}
	records := recordsOf(links)
	at := map[string]int{}
	var headed []bool          // whether the title of each item is a heading
	common := map[string]int{} // how many links have the same words, such as "Read more"
	names := make([]string, len(links))
	for i, l := range links {
		names[i] = nameOf(l.node)
		common[names[i]]++
	}
	for i, l := range links {
		title, record := names[i], records[i]
		if title == "" || common[title] > 1 && common[title]*2 > len(links) {
			title = firstOf(headingIn(record), attr(l.node, "title"), attr(l.node, "aria-label"))
		}
		title = strings.Join(strings.Fields(title), " ")
		if utf8.RuneCountInString(title) < 2 {
			continue
		}
		if r := []rune(title); len(r) > 300 {
			title = string(r[:299]) + "…"
		}
		it := Item{GUID: l.url, URL: l.url, Title: title, Published: dateIn(record, l.url)}
		if s := summaryIn(record, title); s != "" {
			it.Content = "<p>" + stdhtml.EscapeString(s) + "</p>"
		}
		heading := headingIn(l.node) != ""
		if j, seen := at[l.url]; seen { // the same article twice, such as its title and its lines: a heading is the title
			if heading && !headed[j] {
				f.Items[j], headed[j] = it, true
			}
			continue
		}
		if len(f.Items) == maxPageItems {
			break
		}
		at[l.url] = len(f.Items)
		headed = append(headed, heading)
		f.Items = append(f.Items, it)
	}
	return f
}

// recordsOf finds, for each link, the element that holds what the page says of its article: the largest around it that
// holds no other article, as large for all as for the smallest.
func recordsOf(links []*link) []*html.Node {
	holds := map[*html.Node]string{}
	const many = "\x00"
	for _, l := range links {
		for n := l.node; n != nil && holds[n] != many; n = n.Parent {
			if u, ok := holds[n]; ok && u != l.url {
				holds[n] = many
			} else {
				holds[n] = l.url
			}
		}
	}
	// A link found after its ancestor was marked stops there: those above are marked already.
	up := math.MaxInt
	for _, l := range links {
		n := 0
		for e := l.node; e.Parent != nil && holds[e.Parent] != many && e.Parent.Data != "body"; e = e.Parent {
			n++
		}
		up = min(up, n)
	}
	records := make([]*html.Node, len(links))
	for i, l := range links {
		records[i] = l.node
		for range up {
			records[i] = records[i].Parent
		}
	}
	return records
}

// enough is the score under which a list is a menu or a few links in a text, not articles.
const enough = 6

var (
	notArticles = regexp.MustCompile(`(?i)/(tags?|categor(y|ies|ia|ie)|topics?|authors?|autori|people|login|signin|signup|register|privacy|terms|legal|about|contatti|contacts?|careers|jobs|page)(/|$)|[?&](page|p|offset|sort|filter)=`)
	furniture   = regexp.MustCompile(`(?i)(^|[-_ ])(nav|navbar|navigation|menu|footer|header|sidebar|breadcrumbs?|pagination|pager|social|share|cookie|tags?)($|[-_ ])`)
	titled      = regexp.MustCompile(`(?i)(title|headline|heading|titolo)`)
)

// score says how much a list looks like the articles of a site: words enough for headlines, dates, headings, addresses
// below the page's, and not in a menu.
func (p *page) score(links []*link, f *Feed) float64 {
	n := float64(len(f.Items))
	var words, dated, headed, below, off, about float64
	for _, it := range f.Items {
		words += math.Min(float64(len(strings.Fields(it.Title))), 12)
		if !it.Published.IsZero() {
			dated++
		}
		if it.Content != "" {
			about++
		}
		u, _ := url.Parse(it.URL)
		if u != nil {
			path := strings.TrimSuffix(p.at.Path, "/") + "/"
			switch {
			case strings.TrimPrefix(u.Host, "www.") != strings.TrimPrefix(p.at.Host, "www."):
				off++
			case path != "/" && strings.HasPrefix(u.Path, path):
				below++
			}
		}
		if notArticles.MatchString(it.URL) {
			off += 2
		}
	}
	furnished := 0.0
	for _, l := range links {
		if within(l.node, "h1", "h2", "h3", "h4") || headingIn(l.node) != "" {
			headed++
		}
		if inFurniture(l.node) {
			furnished++
		}
	}
	m := float64(len(links))
	s := math.Min(words/n, 8) + 3*dated/n + 2*headed/m + 2*below/n + about/n - 2*off/n - 8*furnished/m
	return s + 1.5*math.Min(math.Log2(n), 6)
}

func inFurniture(n *html.Node) bool {
	for ; n != nil && n.Data != "body"; n = n.Parent {
		switch n.Data {
		case "nav", "footer", "aside":
			return true
		case "article", "main":
			return false
		}
		if furniture.MatchString(attr(n, "class")+" "+attr(n, "id")) || attr(n, "role") == "navigation" {
			return true
		}
	}
	return false
}

// chain names the elements from the body to n, each by its tag and the classes it has as one of its kind: lists that
// look the same to the page's style have the same chain.
func chain(n *html.Node, known map[*html.Node]string) string {
	if n == nil || n.Type != html.ElementNode || n.Data == "html" {
		return ""
	}
	if s, ok := known[n]; ok {
		return s
	}
	s := step(n)
	if up := chain(n.Parent, known); up != "" {
		s = up + " > " + s
	}
	known[n] = s
	return s
}

func step(n *html.Node) string {
	if !plain.MatchString(n.Data) {
		return "*"
	}
	own := classes(n)
	if len(own) == 0 {
		return n.Data
	}
	// Among siblings of the same tag, a class that all have is of the kind, or else one that most have; the others are
	// of one of them (its number, its category, "featured").
	siblings, shared := 0, map[string]int{}
	if n.Parent != nil {
		for s := range n.Parent.ChildNodes() {
			if s.Type == html.ElementNode && s.Data == n.Data {
				siblings++
				for _, c := range classes(s) {
					shared[c]++
				}
			}
		}
	}
	if siblings > 1 {
		all := slices.DeleteFunc(slices.Clone(own), func(c string) bool { return shared[c] < siblings })
		most := slices.DeleteFunc(slices.Clone(own), func(c string) bool { return shared[c] < 2 || shared[c]*2 < siblings })
		if len(all) > 0 {
			own = all
		} else if len(most) > 0 {
			own = most
		} else if n.Data != "div" && n.Data != "section" {
			own = nil
		}
	}
	return strings.Join(append([]string{n.Data}, own...), ".")
}

var plain = regexp.MustCompile(`^[a-zA-Z][a-zA-Z-]*[a-zA-Z]$|^h[1-6]$|^[a-z]$`)

// classes are those of n that mean something and stay: not the ones a build makes up (x8Jq2), which change with it.
func classes(n *html.Node) []string {
	var all []string
	for _, c := range strings.Fields(attr(n, "class")) {
		if plain.MatchString(strings.ReplaceAll(c, "_", "-")) && !madeUp(c) && len(all) < 4 && !slices.Contains(all, c) {
			all = append(all, c)
		}
	}
	return all
}

func madeUp(class string) bool {
	for _, part := range strings.FieldsFunc(class, func(r rune) bool { return r == '-' || r == '_' }) {
		upper, lower := 0, 0
		for i, r := range part {
			if r >= 'A' && r <= 'Z' && i > 0 {
				upper++
			} else if r >= 'a' && r <= 'z' {
				lower++
			}
		}
		if upper >= 2 && lower > 0 {
			return true
		}
	}
	return false
}

func (p *page) selected(sel cascadia.SelectorGroup) []*link {
	var all []*link
	for _, l := range p.links {
		if sel.Match(l.node) {
			all = append(all, l)
		}
	}
	return all
}

// fewestSteps are the elements a path names at least: "a" alone would take in whatever the page adds.
const fewestSteps = 3

// pathOf is the end of the chain key that selects the same links as all of it, and those links. The page may change
// above it without the path noticing; when it changes below, the fetcher finds the list again.
func (p *page) pathOf(key string) (string, []*link) {
	steps := strings.Split(key, " > ")
	for len(steps) > 1 && len(strings.Join(steps, " > ")) > maxPath {
		steps = steps[1:]
	}
	whole, err := cascadia.ParseGroup(strings.Join(steps, " > "))
	if err != nil {
		return "", nil
	}
	links := p.selected(whole)
	for from := max(0, len(steps)-fewestSteps); from > 0; from-- {
		path := strings.Join(steps[from:], " > ")
		if sel, err := cascadia.ParseGroup(path); err == nil && len(p.selected(sel)) == len(links) { // never fewer: it asks for less
			return path, links
		}
	}
	return strings.Join(steps, " > "), links
}

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return strings.TrimSpace(a.Val)
		}
	}
	return ""
}

func within(n *html.Node, tags ...string) bool {
	for n = n.Parent; n != nil; n = n.Parent {
		if slices.Contains(tags, n.Data) {
			return true
		}
	}
	return false
}

// phrases are the pieces of text in n, one for each element that is not only a style of its words.
func phrases(n *html.Node) []phrase {
	var all []phrase
	var b strings.Builder
	end := func(in *html.Node) {
		if s := strings.Join(strings.Fields(b.String()), " "); s != "" {
			all = append(all, phrase{s, in})
		}
		b.Reset()
	}
	var walk func(*html.Node)
	walk = func(e *html.Node) {
		for c := range e.ChildNodes() {
			switch {
			case c.Type == html.TextNode:
				b.WriteString(c.Data)
			case c.Type != html.ElementNode:
			case c.Data == "script" || c.Data == "style" || c.Data == "svg" || c.Data == "noscript" || c.Data == "template" || c.Data == "button":
			case styles[c.Data]:
				walk(c)
			default:
				end(e)
				walk(c)
				end(c)
			}
		}
	}
	walk(n)
	end(n)
	return all
}

type phrase struct {
	text string
	in   *html.Node
}

var styles = map[string]bool{"em": true, "b": true, "strong": true, "i": true, "code": true, "sup": true, "sub": true, "mark": true, "u": true,
	"abbr": true, "wbr": true, "cite": true, "q": true, "font": true, "kbd": true, "var": true}

func text(n *html.Node) string {
	var all []string
	for _, p := range phrases(n) {
		all = append(all, p.text)
	}
	return strings.Join(all, " ")
}

func headingIn(n *html.Node) string {
	if len(n.Data) == 2 && n.Data[0] == 'h' && n.Data[1] >= '1' && n.Data[1] <= '6' {
		return text(n)
	}
	for c := range n.Descendants() {
		if c.Type == html.ElementNode && len(c.Data) == 2 && c.Data[0] == 'h' && c.Data[1] >= '1' && c.Data[1] <= '6' {
			if t := text(c); t != "" {
				return t
			}
		}
	}
	return ""
}

// nameOf is the title a link gives: its heading, or its words; of a card with a date, a category and a few lines, the
// words that read as a headline.
func nameOf(a *html.Node) string {
	if h := headingIn(a); h != "" {
		return h
	}
	all := slices.DeleteFunc(phrases(a), func(p phrase) bool { return p.in.Data == "time" || !readDate(p.text).IsZero() })
	for _, p := range all {
		for n := p.in; n != a && n != nil; n = n.Parent {
			if titled.MatchString(attr(n, "class")) {
				return p.text
			}
		}
	}
	long := ""
	for _, p := range all {
		if len(strings.Fields(p.text)) >= 4 {
			return p.text
		}
		if len(p.text) > len(long) {
			long = p.text
		}
	}
	return long
}

func summaryIn(record *html.Node, title string) string {
	long := ""
	for _, p := range phrases(record) {
		if n := utf8.RuneCountInString(p.text); n >= 50 && n > utf8.RuneCountInString(long) && p.text != title {
			long = p.text
		}
	}
	return long
}

func dateIn(record *html.Node, address string) time.Time {
	for c := range record.Descendants() {
		if c.Type == html.ElementNode && c.Data == "time" {
			if t := parseTime(attr(c, "datetime")); !t.IsZero() {
				return t
			}
		}
	}
	for _, p := range phrases(record) {
		if t := readDate(p.text); !t.IsZero() {
			return t
		}
	}
	if m := dayInPath.FindStringSubmatch(address); m != nil {
		return day(m[1], m[2], m[3])
	}
	return time.Time{}
}

var (
	dayInPath = regexp.MustCompile(`/(20\d\d)[/-](\d\d?)[/-](\d\d?)(?:[/-]|$)`)
	isoDay    = regexp.MustCompile(`\b((?:19|20)\d\d)-(\d\d)-(\d\d)\b`)
	dotDay    = regexp.MustCompile(`\b(\d\d?)\.(\d\d?)\.((?:19|20)\d\d)\b`)
	dayMonth  = regexp.MustCompile(`(?i)\b(\d{1,2})(?:st|nd|rd|th|º|°|\.)?\s+(?:de\s+)?(\p{L}{3,10})\.?,?\s+(?:de\s+|del\s+)?((?:19|20)\d\d)\b`)
	monthDay  = regexp.MustCompile(`(?i)\b(\p{L}{3,10})\.?\s+(\d{1,2})(?:st|nd|rd|th)?,?\s+((?:19|20)\d\d)\b`)
)

// readDate reads a date written for people, in a short text, in the languages Read's sources are mostly written in. A
// date such as 3/4/2026 is not read: it is two days.
func readDate(s string) time.Time {
	if len(s) > 80 {
		return time.Time{}
	}
	if m := isoDay.FindStringSubmatch(s); m != nil {
		return day(m[1], m[2], m[3])
	}
	if m := dotDay.FindStringSubmatch(s); m != nil {
		return day(m[3], m[2], m[1])
	}
	if m := monthDay.FindStringSubmatch(s); m != nil {
		if mo := monthNamed(m[1]); mo != "" {
			return day(m[3], mo, m[2])
		}
	}
	if m := dayMonth.FindStringSubmatch(s); m != nil {
		if mo := monthNamed(m[2]); mo != "" {
			return day(m[3], mo, m[1])
		}
	}
	return time.Time{}
}

func day(y, m, d string) time.Time {
	if len(m) == 1 {
		m = "0" + m
	}
	if len(d) == 1 {
		d = "0" + d
	}
	t, err := time.Parse("2006-01-02", y+"-"+m+"-"+d)
	if err != nil {
		return time.Time{}
	}
	return t
}

// months are the names of the months in English, Italian, French, German, Spanish and Portuguese, by how they begin.
var months = []struct{ number, starts string }{
	{"01", "jan gen ene janv"}, {"02", "feb fév fev"}, {"03", "mar mär"}, {"04", "apr avr abr"}, {"05", "may mag mai mayo"},
	{"06", "jun giu juin"}, {"07", "jul lug juil"}, {"08", "aug ago aoû aou"}, {"09", "sep set"}, {"10", "oct ott okt out"},
	{"11", "nov"}, {"12", "dec dic déc dez"},
}

func monthNamed(name string) string {
	name = strings.ToLower(name)
	for _, m := range months {
		for _, s := range strings.Fields(m.starts) {
			if strings.HasPrefix(name, s) {
				return m.number
			}
		}
	}
	return ""
}
