package content

import (
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// What a page draws with its own styles and scripts is put in plain HTML before both are taken away: its formulas, its
// code, its videos, the pictures it loads later, and the marks beside its headings.

// tidy changes a page already parsed. Once more on the same page it finds nothing to do.
func tidy(doc *html.Node) {
	// Inside first: what is put in place of an element is made of what was tidied in it.
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			walk(c)
			if c.Type == html.ElementNode {
				tidyElement(c)
			}
			c = next
		}
	}
	for n := range doc.Descendants() {
		bound(n)
	}
	walk(doc)
}

const (
	mostAttributes = 100  // of one element
	longestClass   = 2000 // characters of its classes
)

// bound leaves out what no page needs: what is in an element is told by the classes around it, so that they are read
// again for each of them.
func bound(n *html.Node) {
	n.Attr = n.Attr[:min(len(n.Attr), mostAttributes)]
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "class" && len(a.Val) > longestClass })
}

func tidyElement(n *html.Node) {
	if slices.Contains([]string{"div", "ul", "ol", "figure", "section"}, n.Data) && gallery.MatchString(attr(n, "class")) && !isGallery(n) {
		tidyGallery(n)
		return
	}
	switch n.Data {
	case "math":
		if !within(n, "math") { // one in another is tidied with it
			tidyMath(n)
		}
	case "script":
		if kind := attr(n, "type"); strings.HasPrefix(kind, "math/tex") {
			formula(n, rawText(n), strings.Contains(kind, "mode=display"))
		}
	case "mjx-container":
		if m := find(n, "math"); m != nil {
			if attr(n, "display") == "true" {
				setAttr(m, "display", "block")
			}
			replace(n, m)
		}
	case "span", "div":
		tidyBox(n)
	case "h1", "h2", "h3", "h4", "h5", "h6":
		tidyHeading(n)
	case "pre":
		tidyCode(n)
	case "table":
		// Code with its numbers in a column of their own.
		if p := find(n, "pre"); p != nil && numbered(n) {
			all := elements(n, "pre")
			replace(n, all[len(all)-1])
			return
		}
		tidyTable(n)
	case "img":
		tidyImage(n)
	case "iframe", "embed":
		tidyEmbed(n, firstOf(attr(n, "src"), attr(n, "data-src"), attr(n, "data-lazy-src")))
	case "lite-youtube":
		tidyEmbed(n, VideoPlayer(attr(n, "videoid")))
	case "button", "svg":
		// Their words say what to press, or name a drawing that is not shown.
		if find(n, "img") == nil && find(n, "p") == nil {
			remove(n)
		}
	}
}

// tidyBox puts a formula drawn by a script back to what it says, and takes away what only that script's page needs.
func tidyBox(n *html.Node) {
	switch {
	case hasClass(n, "katex"):
		if m := find(n, "math"); m != nil {
			replace(n, m)
		}
	case hasClass(n, "katex-display"):
		if m := find(n, "math"); m != nil {
			setAttr(m, "display", "block")
		}
	case hasClass(n, "mw-editsection"), hasClass(n, "MathJax_Preview"), hasClass(n, "MathJax_Display"),
		hasClass(n, "MathJax"), hasClass(n, "MathJax_SVG"), hasClass(n, "MathJax_CHTML"):
		if find(n, "math") == nil { // the formula itself is in the script beside it
			remove(n)
		}
	}
}

// mathElements are those of MathML Core that hold no HTML and do nothing when pressed.
var mathElements = []string{"math", "mi", "mn", "mo", "ms", "mspace", "mtext", "merror", "mfrac", "mpadded", "mphantom", "mroot", "mrow",
	"msqrt", "mstyle", "mmultiscripts", "mprescripts", "mover", "msub", "msubsup", "msup", "munder", "munderover", "mtable", "mtd", "mtr"}

// tidyMath leaves of a formula only its own elements and their words: another language inside it could be read by a
// browser as something else.
func tidyMath(m *html.Node) {
	if attr(m, "alttext") == "" {
		for _, a := range elements(m, "annotation") {
			if strings.Contains(attr(a, "encoding"), "tex") {
				setAttr(m, "alttext", strings.TrimSpace(rawText(a)))
				break
			}
		}
	}
	// How the columns of a long formula stand, said of each cell by Wikipedia and of the table by the others.
	for _, table := range elements(m, "mtable") {
		if row := find(table, "mtr"); row != nil && attr(table, "columnalign") == "" {
			var all []string
			for c := row.FirstChild; c != nil; c = c.NextSibling {
				if said := cellAlign.FindStringSubmatch(attr(c, "class") + " " + attr(c, "columnalign") + " " + attr(c, "style")); said != nil {
					all = append(all, map[byte]string{'l': "left", 'r': "right", 'c': "center"}[said[1][0]])
				}
			}
			if len(all) > 0 {
				setAttr(table, "columnalign", strings.Join(all, " "))
			}
		}
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; {
			next := c.NextSibling
			if c.Type == html.ElementNode {
				switch {
				case c.Data == "annotation" || c.Data == "annotation-xml" || c.Data == "script" || c.Data == "style":
					n.RemoveChild(c)
				case slices.Contains(mathElements[1:], c.Data):
					walk(c)
				default: // what groups, such as semantics, gives way to what is in it
					walk(c)
					for g := c.FirstChild; g != nil; g = c.FirstChild {
						c.RemoveChild(g)
						n.InsertBefore(g, c)
					}
					n.RemoveChild(c)
				}
			}
			c = next
		}
	}
	walk(m)
}

// cellAlign is the side a cell of a formula stands at.
var cellAlign = regexp.MustCompile(`\b(?:text-align: ?|columnalign-)?(left|right|center|[lrc])\b`)

// longestTeX is the most characters of a formula in TeX that is the name of a picture.
const longestTeX = 4000

// formula puts TeX in place of n, between the marks by which the app knows it and draws it.
func formula(n *html.Node, tex string, block bool) {
	tex = strings.TrimSpace(tex)
	if tex == "" || len(tex) > longestTeX {
		return
	}
	text := `\(` + tex + `\)`
	if block {
		text = `\[` + tex + `\]`
	}
	replace(n, &html.Node{Type: html.TextNode, Data: text})
}

// drawnTeX is the address of a picture of a formula, whose name is the formula.
var drawnTeX = regexp.MustCompile(`(?i)^(https?:)?//([\w.]+\.)?(wp|wordpress)\.com/latex\.php|^(https?:)?//latex\.codecogs\.com/|/media/math/render/`)

func tidyImage(n *html.Node) {
	alt := attr(n, "alt")
	if hasClass(n, "mwe-math-fallback-image-inline") || hasClass(n, "mwe-math-fallback-image-display") || hasClass(n, "latex") || drawnTeX.MatchString(attr(n, "src")) {
		if besideMath(n) { // the same, for browsers that had no MathML
			remove(n)
			return
		}
		if alt != "" {
			formula(n, alt, hasClass(n, "mwe-math-fallback-image-display"))
			return
		}
	}
	w, _ := strconv.Atoi(attr(n, "width"))
	h, _ := strconv.Atoi(attr(n, "height"))
	if w > 0 && w <= 2 || h > 0 && h <= 2 { // it only counts who opens the page
		remove(n)
		return
	}
	// The page offers sizes for each screen: the best for this one, not the one for the oldest. A picture it loads later has a
	// blank one in its place.
	if best := firstOf(largest(attr(n, "srcset")), largest(attr(n, "data-srcset")), largest(attr(n, "data-lazy-srcset"))); best != "" {
		setAttr(n, "src", best)
	} else if src := strings.TrimSpace(attr(n, "src")); src == "" || strings.HasPrefix(src, "data:") {
		if real := firstOf(attr(n, "data-src"), attr(n, "data-lazy-src"), attr(n, "data-original")); real != "" {
			setAttr(n, "src", real)
		}
	}
	to := larger(n)
	if to == "" || to == attr(n, "src") {
		return
	}
	// A thumbnail beside the words of an encyclopaedia is the picture of its place in a single column.
	if wikiThumb.MatchString(to) && w >= 150 && h > 0 && within(n, "figure") && !within(n, "table") {
		grow := min(float64(wikiScreen)/float64(w), 640/float64(h))
		if grow > 1 {
			setAttr(n, "width", strconv.Itoa(int(float64(w)*grow)))
			setAttr(n, "height", strconv.Itoa(int(float64(h)*grow)))
			setAttr(n, "src", to)
			return
		}
	}
	setAttr(n, largeKey, to)
}

// besideMath says whether a formula is right before or after a picture, in the same box. It looks no further: a page can
// have any number of pictures in one box.
func besideMath(n *html.Node) bool {
	before, after := n.PrevSibling, n.NextSibling
	for range 4 {
		if before != nil {
			if find(before, "math") != nil {
				return true
			}
			before = before.PrevSibling
		}
		if after != nil {
			if find(after, "math") != nil {
				return true
			}
			after = after.NextSibling
		}
	}
	return false
}

// largeKey is the attribute with a larger copy of a picture, for who looks at it alone.
const largeKey = "data-large"

// pictureFile is the address of a picture itself, not of a page about it.
var pictureFile = regexp.MustCompile(`(?i)\.(jpe?g|png|webp|gif|avif)$`)

// wikiThumb is the size in the address of a small copy Wikimedia makes of a picture.
var wikiThumb = regexp.MustCompile(`^((?:https?:)?//[\w.-]+\.wikimedia\.org/.*/thumb/.*/)(\d+)px-([^/]*)$`)

// larger is a larger copy of a picture: what it links to, or the size Wikimedia makes for a screen.
func larger(n *html.Node) string {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == "a" {
			if to := strings.TrimSpace(attr(p, "href")); pictureFile.MatchString(strings.Split(to, "?")[0]) && !strings.Contains(to, "/wiki/") {
				return to
			}
			break
		}
	}
	if m := wikiThumb.FindStringSubmatch(attr(n, "src")); m != nil {
		real, _ := strconv.Atoi(attr(n, "data-file-width"))
		shown, _ := strconv.Atoi(m[2])
		for _, size := range []int{wikiScreen, 960, 500} {
			if real > size && shown < size {
				return m[1] + strconv.Itoa(size) + "px-" + m[3]
			}
		}
	}
	return ""
}

// wikiScreen is the largest of the sizes Wikimedia makes that is asked for, in pixels.
const wikiScreen = 1280

// within says whether an element is in one with that tag.
func within(n *html.Node, tag string) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Data == tag {
			return true
		}
	}
	return false
}

// gallery is the class of a group of pictures in the ways sites say it.
var gallery = regexp.MustCompile(`(?i)(^|[\s_-])(gallery|galleries|photogrid|image-grid)([\s_-]|$)`)

// tidyGallery makes a group of pictures a plain row of figures, each with its words, whatever boxes the page had around
// them. It leaves alone a part of a page that only has the name: one with more words than pictures.
func tidyGallery(n *html.Node) {
	size := 0
	for range n.Descendants() {
		if size++; size > largestGallery {
			return
		}
	}
	all := elements(n, "img")
	if len(all) < 2 || len(all) > mostPictures || find(n, "table") != nil || slices.ContainsFunc(elements(n, "div"), isGallery) {
		return
	}
	// The part of each picture: the largest box around it alone.
	holds := map[*html.Node]int{}
	for _, img := range all {
		for p := img; p != nil && p != n; p = p.Parent {
			holds[p]++
		}
	}
	rest := len(shownText(n))
	parts, texts := make([]*html.Node, len(all)), make([]string, len(all))
	for i, img := range all {
		part := img
		for part.Parent != n && holds[part.Parent] == 1 {
			part = part.Parent
		}
		parts[i], texts[i] = part, shownText(part)
		if rest -= len(texts[i]); len(texts[i]) > mostWords {
			return
		}
	}
	if rest > mostWords {
		return
	}
	box := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div, Attr: []html.Attribute{{Key: "data-gallery"}}}
	for i, img := range all {
		f := &html.Node{Type: html.ElementNode, Data: "figure", DataAtom: atom.Figure}
		into := f
		for p := img.Parent; p != nil && p != n; p = p.Parent {
			if p.Data == "a" {
				into = &html.Node{Type: html.ElementNode, Data: "a", DataAtom: atom.A, Attr: p.Attr}
				f.AppendChild(into)
				break
			}
		}
		remove(img)
		into.AppendChild(img)
		if texts[i] != "" {
			c := &html.Node{Type: html.ElementNode, Data: "figcaption", DataAtom: atom.Figcaption}
			c.AppendChild(&html.Node{Type: html.TextNode, Data: texts[i]})
			f.AppendChild(c)
		}
		if parts[i] != img {
			remove(parts[i])
		}
		box.AppendChild(f)
	}
	if n.Data == "ul" || n.Data == "ol" {
		replace(n, box)
		return
	}
	n.AppendChild(box) // after what is said of all of them
}

const (
	mostPictures   = 300    // of one gallery
	mostWords      = 700    // characters, beside a picture of a gallery or around them all
	largestGallery = 20_000 // elements and texts in one
)

func isGallery(n *html.Node) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "data-gallery" })
}

// shownText is the text in n that a person sees, on one line.
func shownText(n *html.Node) string {
	var all []string
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			all = append(all, strings.Fields(n.Data)...)
		}
		if n.Data == "script" || n.Data == "style" || n.Data == "noscript" {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(all, " ")
}

// widest is the widest picture worth taking of those a page offers, in pixels: a screen with twice the dots.
const widest = 2400

// largest is the best picture of a srcset. Its addresses may have commas, so that it is read by its spaces.
func largest(srcset string) (best string) {
	most := 0.0
	fields := strings.Fields(srcset)
	for i, f := range fields {
		u := strings.Trim(f, ",")
		if u == "" || i > 0 && isSize(f) {
			continue
		}
		size := 1.0
		if i+1 < len(fields) && isSize(fields[i+1]) {
			s := strings.TrimRight(fields[i+1], ",")
			size, _ = strconv.ParseFloat(s[:len(s)-1], 64)
		}
		if size > most && size <= widest || best == "" {
			best, most = u, size
		}
	}
	return best
}

var size = regexp.MustCompile(`^[\d.]+[wx],?$`)

func isSize(s string) bool { return size.MatchString(s) }

// embeds are the sites whose embedded parts become a link, by the name of the site.
var embeds = map[string]string{"player.vimeo.com": "Vimeo", "codepen.io": "CodePen", "open.spotify.com": "Spotify",
	"w.soundcloud.com": "SoundCloud", "datawrapper.dwcdn.net": "Datawrapper", "www.dailymotion.com": "Dailymotion"}

// tidyEmbed puts a video as its still picture, which leads to it and which the app plays in its place, and another
// site's part as a link.
func tidyEmbed(n *html.Node, src string) {
	if strings.HasPrefix(src, "//") {
		src = "https:" + src
	}
	u, err := url.Parse(strings.TrimSpace(src))
	if err != nil {
		return
	}
	a := &html.Node{Type: html.ElementNode, Data: "a"}
	title := Line(attr(n, "title"), 200)
	if strings.EqualFold(u.Hostname(), "www.youtube-nocookie.com") {
		u.Host = "www.youtube.com"
	}
	if id := VideoID(u.String()); id != "" {
		a.Attr = []html.Attribute{{Key: "href", Val: VideoAddress(id)}}
		a.AppendChild(&html.Node{Type: html.ElementNode, Data: "img", Attr: []html.Attribute{
			{Key: "src", Val: VideoPicture(id)}, {Key: "alt", Val: firstOf(title, "YouTube")}, {Key: "width", Val: "480"}, {Key: "height", Val: "360"}}})
		f := &html.Node{Type: html.ElementNode, Data: "figure"}
		f.AppendChild(a)
		replace(n, f)
		return
	}
	name := embeds[strings.ToLower(u.Hostname())]
	if name == "" || u.Scheme != "https" && u.Scheme != "http" {
		return
	}
	if id, ok := strings.CutPrefix(u.Path, "/video/"); ok && name == "Vimeo" {
		u = &url.URL{Scheme: "https", Host: "vimeo.com", Path: "/" + id}
	}
	if title != "" {
		name += ": " + title
	}
	a.Attr = []html.Attribute{{Key: "href", Val: u.String()}}
	a.AppendChild(&html.Node{Type: html.TextNode, Data: name})
	p := &html.Node{Type: html.ElementNode, Data: "p"}
	p.AppendChild(a)
	replace(n, p)
}

// beside is what a link says that only gives the address of its heading.
var beside = regexp.MustCompile(`(?i)^(.{0,2}|permalink|anchor|(direct |copy )?link( to)?( this| the)?( heading| section)?( permalink)?)$`)

// tidyHeading takes the link to itself out of a heading: the sign beside it, or the link around all its words.
func tidyHeading(h *html.Node) {
	words := plainLine(h)
	for _, a := range elements(h, "a") {
		_, fragment, ok := strings.Cut(attr(a, "href"), "#")
		if !ok || fragment == "" {
			continue
		}
		said := plainLine(a)
		sign := beside.MatchString(said) && said != words && find(a, "img") == nil
		if !sign && said != words {
			continue
		}
		if id := attr(a, "id"); id != "" && attr(h, "id") == "" {
			setAttr(h, "id", id)
		}
		if !sign {
			for c := a.FirstChild; c != nil; c = a.FirstChild {
				a.RemoveChild(c)
				a.Parent.InsertBefore(c, a)
			}
		}
		remove(a)
	}
}

// language is how pages say in which language their code is written.
var language = regexp.MustCompile(`(?i)(?:^|\s)(?:language|lang|highlight-source|highlight-text|brush:?)[-\s]?([a-z0-9+#]{1,20})(?:\s|;|$)`)

// tidyCode says of a block of code which language it is in, and takes the numbers of its lines out of it.
func tidyCode(pre *html.Node) {
	said := attr(pre, "data-language")
	var near []*html.Node
	if c := find(pre, "code"); c != nil {
		near = append(near, c)
	}
	for n, up := pre, 0; n != nil && up < 4; n, up = n.Parent, up+1 {
		near = append(near, n)
	}
	for _, n := range near {
		if said == "" {
			said = firstOf(attr(n, "data-lang"), attr(n, "data-language"))
		}
		if m := language.FindStringSubmatch(attr(n, "class")); said == "" && m != nil {
			said = m[1]
		}
	}
	if said = strings.ToLower(said); said != "" && said != "lang" { // a blog's unfilled template
		setAttr(pre, "data-language", said)
	}
	for _, n := range elements(pre, "") {
		for _, c := range []string{"lineno", "linenos", "line-number", "line-numbers-rows", "lnt", "ln", "gutter"} {
			if hasClass(n, c) && strings.Trim(rawText(n), "0123456789 \n\t") == "" {
				remove(n)
				break
			}
		}
	}
}

// tidyTable takes away the rows and the columns with nothing in them, by which a page kept its parts apart.
func tidyTable(table *html.Node) {
	if len(elements(table, "table")) > 0 {
		return
	}
	var rows [][]*html.Node
	plain := true // no cell over more columns or rows: the third of each row is the third column
	for _, tr := range elements(table, "tr") {
		var cells []*html.Node
		full := false
		for _, c := range elements(tr, "") {
			if c.Data == "td" || c.Data == "th" {
				cells = append(cells, c)
				full = full || !empty(c)
				plain = plain && attr(c, "colspan") == "" && attr(c, "rowspan") == ""
			}
		}
		if full {
			rows = append(rows, cells)
		} else {
			remove(tr)
		}
	}
	if !plain || len(rows) == 0 {
		return
	}
	for i := range rows[0] {
		if slices.ContainsFunc(rows, func(r []*html.Node) bool { return len(r) != len(rows[0]) || !empty(r[i]) }) {
			continue
		}
		for _, r := range rows {
			remove(r[i])
		}
	}
}

// empty says whether nothing of n shows.
func empty(n *html.Node) bool {
	for c := range n.Descendants() {
		if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" ||
			c.Type == html.ElementNode && slices.Contains([]string{"img", "math", "iframe", "video", "audio", "picture", "input"}, c.Data) {
			return false
		}
	}
	return true
}

// numbered says whether a table is code beside the numbers of its lines: one row, whose first cell has only digits.
func numbered(table *html.Node) bool {
	rows, cells := elements(table, "tr"), elements(table, "td")
	if len(rows) != 1 || len(cells) != 2 || find(cells[1], "pre") == nil {
		return false
	}
	return strings.TrimFunc(rawText(cells[0]), func(r rune) bool { return unicode.IsSpace(r) || unicode.IsDigit(r) }) == ""
}

// placesIn gives the places of a page that its own links lead to ids that cannot be another's in the app, and makes those
// links stay in the text. Every other id goes.
func placesIn(doc *html.Node, base *url.URL) {
	places := map[string]*html.Node{}
	for _, n := range elements(doc, "") {
		for _, a := range n.Attr {
			if names(n.Data, a) && places[a.Val] == nil {
				places[a.Val] = n
			}
		}
	}
	here := ""
	if base != nil {
		page := *base
		page.Fragment, page.RawFragment = "", ""
		here = page.String()
	}
	ids := map[*html.Node]string{}
	for _, n := range elements(doc, "a") {
		for i, a := range n.Attr {
			if a.Key != "href" {
				continue
			}
			page, _, ok := strings.Cut(strings.TrimSpace(a.Val), "#")
			if !ok {
				continue
			}
			u, err := url.Parse(strings.TrimSpace(a.Val))
			if err != nil || u.Fragment == "" {
				continue
			}
			if base != nil && page != "" {
				page = base.ResolveReference(u).String()
				page, _, _ = strings.Cut(page, "#")
			}
			to := places[u.Fragment]
			if to == nil || page != "" && page != here {
				continue
			}
			if ids[to] == "" {
				ids[to] = "in-" + strconv.Itoa(len(ids)+1)
			}
			n.Attr[i].Val = "#" + ids[to]
		}
	}
	for _, n := range elements(doc, "") {
		n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Key == "id" || a.Key == "name" && n.Data == "a" })
		if id := ids[n]; id == "" {
			continue
		} else if dropped[n.Data] {
			n.InsertBefore(&html.Node{Type: html.ElementNode, Data: "a", Attr: []html.Attribute{{Key: "id", Val: id}}}, n.FirstChild)
		} else {
			setAttr(n, "id", id)
		}
	}
}

// elements are those inside n with a tag, or all of them, in their order.
func elements(n *html.Node, tag string) (all []*html.Node) {
	for c := range n.Descendants() {
		if c.Type == html.ElementNode && (tag == "" || c.Data == tag) {
			all = append(all, c)
		}
	}
	return all
}

func setAttr(n *html.Node, key, val string) {
	for i, a := range n.Attr {
		if a.Key == key {
			n.Attr[i].Val = val
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: val})
}

func hasClass(n *html.Node, class string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), class)
}

func remove(n *html.Node) {
	if n.Parent != nil {
		n.Parent.RemoveChild(n)
	}
}

// replace puts by, from wherever it is, in place of n.
func replace(n, by *html.Node) {
	if n.Parent == nil {
		return
	}
	remove(by)
	n.Parent.InsertBefore(by, n)
	n.Parent.RemoveChild(n)
}

func firstOf(all ...string) string {
	for _, s := range all {
		if s = strings.TrimSpace(s); s != "" && utf8.ValidString(s) {
			return s
		}
	}
	return ""
}

// plainLine is what n says, on one line.
func plainLine(n *html.Node) string { return strings.Join(strings.Fields(rawText(n)), " ") }
