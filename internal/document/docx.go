package document

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"html"
	"io"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// A Word document (.docx) is an archive with its text in word/document.xml: paragraphs (w:p) of runs (w:r) of the same
// look, each paragraph with the name of its style, which says whether it is a heading. What a reader needs is kept:
// headings, lists, tables, links, bold and italics, pictures, notes. How it is laid out on paper is not.

// node is an element of the document, with its children in order: WordprocessingML mixes text, breaks and pictures.
type node struct {
	name  string
	attrs map[string]string
	text  string
	in    []*node
}

// heading is what a document begins with, when it begins with one.
var heading = regexp.MustCompile(`(?s)\A(?:<a id="[^"]*"></a>)*<h([12])>(.*?)</h[12]>`)

// deepest is how deep the elements of a document go at most: tables in tables stop somewhere.
const deepest = 200

// mostNodes is how many elements a document has at most: each takes far more memory than it does in the file.
const mostNodes = 1_500_000

func readNodes(r io.Reader) (*node, error) {
	x := xml.NewDecoder(r)
	root := &node{}
	open := []*node{root}
	count := 0
	for {
		t, err := x.Token()
		if errors.Is(err, io.EOF) {
			return root, nil
		} else if err != nil {
			return nil, ErrBroken
		}
		top := open[len(open)-1]
		switch t := t.(type) {
		case xml.StartElement:
			n := &node{name: t.Name.Local}
			if len(t.Attr) > 0 {
				n.attrs = make(map[string]string, len(t.Attr))
			}
			for _, a := range t.Attr {
				n.attrs[a.Name.Local] = a.Value
			}
			if count++; len(open) > deepest || count > mostNodes {
				return nil, ErrBroken
			}
			top.in, open = append(top.in, n), append(open, n)
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			if top.name == "t" || top.name == "title" || top.name == "creator" {
				top.text += string(t)
			}
		}
	}
}

// at is the first element under n by this path of names; an empty one when there is none.
func (n *node) at(names ...string) *node {
	for _, name := range names {
		var next *node
		for _, c := range n.in {
			if c.name == name {
				next = c
				break
			}
		}
		if next == nil {
			return &node{}
		}
		n = next
	}
	return n
}

// find is the first element of this name anywhere under n; an empty one when there is none.
func (n *node) find(name string) *node {
	for _, c := range n.in {
		if c.name == name {
			return c
		}
		if f := c.find(name); f.name != "" {
			return f
		}
	}
	return &node{}
}

// on says whether a run has this look: the element alone turns it on, unless it says no.
func (n *node) on(look string) bool {
	x := n.at("rPr", look)
	v := x.attrs["val"]
	return x.name != "" && v != "0" && v != "false" && v != "none"
}

type word struct {
	z *zip.Reader
	// links are what the numbers of links and pictures stand for.
	links map[string]string
	// headings are the levels of the styles that are headings; the title of the document is 1.
	headings map[string]int
	// strong and em are the styles of characters that are bold and italic.
	strong, em map[string]bool
	// bullets are the lists whose items have a sign and not a number.
	bullets map[string]bool
	notes   map[string]*node
	// told are the notes in the text, in the order they are met.
	told []string
	left int
}

func readDOCX(f io.ReaderAt, size int64) (*Document, error) {
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, ErrBroken
	}
	open := func(name string) (*node, error) {
		raw, err := unpack(z, name, mostText)
		if err != nil {
			return &node{}, err
		}
		return readNodes(strings.NewReader(string(raw)))
	}
	doc, err := open("word/document.xml")
	if err != nil {
		return nil, ErrBroken
	}
	w := &word{z: z, links: map[string]string{}, headings: map[string]int{}, strong: map[string]bool{}, em: map[string]bool{}, bullets: map[string]bool{}, notes: map[string]*node{}, left: mostText}
	if rels, err := open("word/_rels/document.xml.rels"); err == nil {
		for _, r := range rels.at("Relationships").in {
			to := r.attrs["Target"]
			if r.attrs["TargetMode"] != "External" {
				to = "/" + strings.TrimPrefix(path.Join("/word", to), "/")
				if strings.HasPrefix(r.attrs["Target"], "/") {
					to = path.Clean(r.attrs["Target"])
				}
			}
			w.links[r.attrs["Id"]] = to
		}
	}
	if styles, err := open("word/styles.xml"); err == nil {
		w.readStyles(styles.at("styles"))
	}
	if lists, err := open("word/numbering.xml"); err == nil {
		w.readLists(lists.at("numbering"))
	}
	if notes, err := open("word/footnotes.xml"); err == nil {
		for _, n := range notes.at("footnotes").in {
			if n.attrs["type"] == "" {
				w.notes[n.attrs["id"]] = n
			}
		}
	}
	var b strings.Builder
	w.blocks(&b, doc.at("document", "body").in)
	w.writeNotes(&b)
	if strings.TrimSpace(b.String()) == "" {
		return nil, ErrBroken
	}
	d := &Document{Parts: []Part{{Name: "word/document.xml", HTML: b.String()}}}
	if core, err := open("docProps/core.xml"); err == nil {
		d.Title = strings.TrimSpace(core.find("title").text)
		d.Author = strings.TrimSpace(core.find("creator").text)
	}
	if m := heading.FindStringSubmatch(d.Parts[0].HTML); m != nil { // the title is not said twice
		if t := strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(m[2], ""))); t != "" && (m[1] == "1" || d.Title == "" || t == d.Title) {
			d.Title, d.Parts[0].HTML = t, d.Parts[0].HTML[len(m[0]):]
		}
	}
	return d, nil
}

func (w *word) readStyles(styles *node) {
	basedOn := map[string]string{}
	for _, s := range styles.in {
		id := s.attrs["styleId"]
		if s.name != "style" || id == "" {
			continue
		}
		if s.attrs["type"] == "character" {
			w.strong[id], w.em[id] = s.on("b"), s.on("i")
			continue
		}
		basedOn[id] = s.at("basedOn").attrs["val"]
		// The names of Word's own styles are in English whatever its language.
		name := strings.ToLower(s.at("name").attrs["val"])
		if name == "title" {
			w.headings[id] = 1
		} else if n, err := strconv.Atoi(strings.TrimPrefix(name, "heading ")); err == nil && strings.HasPrefix(name, "heading ") {
			w.headings[id] = min(n+1, 6)
		} else if l := s.at("pPr", "outlineLvl"); l.name != "" {
			if n, err := strconv.Atoi(l.attrs["val"]); err == nil && n < 9 {
				w.headings[id] = min(n+2, 6)
			}
		}
	}
	for id := range basedOn { // a person's own style, made from a heading
		at := id
		for range 10 {
			if h := w.headings[at]; h > 0 {
				w.headings[id] = h
				break
			}
			at = basedOn[at]
		}
	}
}

func (w *word) readLists(numbering *node) {
	bullet := map[string]bool{}
	for _, n := range numbering.in {
		switch n.name {
		case "abstractNum":
			for _, l := range n.in {
				if l.name == "lvl" && l.at("numFmt").attrs["val"] == "bullet" {
					bullet[n.attrs["abstractNumId"]+" "+l.attrs["ilvl"]] = true
				}
			}
		case "num":
			for level := range 9 {
				key := " " + strconv.Itoa(level)
				w.bullets[n.attrs["numId"]+key] = bullet[n.at("abstractNumId").attrs["val"]+key]
			}
		}
	}
}

// blocks writes paragraphs and tables. The items of a list are paragraphs that say so, one after the other.
func (w *word) blocks(b *strings.Builder, all []*node) {
	var lists []string // the lists open, one in the other
	closeTo := func(n int) {
		for len(lists) > n {
			b.WriteString("</li></" + lists[len(lists)-1] + ">")
			lists = lists[:len(lists)-1]
		}
	}
	for _, n := range all {
		switch n.name {
		case "p":
			var in strings.Builder
			w.runs(&in, n.in)
			text := in.String()
			list, level := n.at("pPr", "numPr", "numId").attrs["val"], n.at("pPr", "numPr", "ilvl").attrs["val"]
			style := n.at("pPr", "pStyle").attrs["val"]
			if h := w.headings[style]; h > 0 {
				closeTo(0)
				if strings.TrimSpace(text) != "" {
					b.WriteString("<h" + strconv.Itoa(h) + ">" + text + "</h" + strconv.Itoa(h) + ">")
				}
				continue
			}
			if list == "" || list == "0" {
				closeTo(0)
				if strings.TrimSpace(text) != "" {
					b.WriteString("<p>" + text + "</p>")
				}
				continue
			}
			depth, _ := strconv.Atoi(level)
			depth = max(0, min(depth, 8))
			kind := "ol"
			if w.bullets[list+" "+strconv.Itoa(depth)] {
				kind = "ul"
			}
			closeTo(depth + 1)
			if len(lists) == depth+1 {
				if lists[depth] == kind {
					b.WriteString("</li>")
				} else {
					closeTo(depth)
				}
			}
			for len(lists) <= depth {
				b.WriteString("<" + kind + ">")
				if lists = append(lists, kind); len(lists) <= depth { // an item deeper than the one before by two
					b.WriteString("<li>")
				}
			}
			b.WriteString("<li>" + text)
		case "tbl":
			closeTo(0)
			b.WriteString("<table>")
			for _, row := range n.in {
				if row.name != "tr" {
					continue
				}
				b.WriteString("<tr>")
				for _, cell := range row.in {
					if cell.name != "tc" {
						continue
					}
					span := ""
					if s, err := strconv.Atoi(cell.at("tcPr", "gridSpan").attrs["val"]); err == nil && s > 1 && s < 100 {
						span = ` colspan="` + strconv.Itoa(s) + `"`
					}
					kind := "td"
					if row.at("trPr", "tblHeader").name != "" {
						kind = "th"
					}
					b.WriteString("<" + kind + span + ">")
					w.blocks(b, cell.in)
					b.WriteString("</" + kind + ">")
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</table>")
		case "sdt": // a field to fill in, or a contents: what is in it
			closeTo(0)
			w.blocks(b, n.at("sdtContent").in)
		case "bookmarkStart": // a place may be named between two paragraphs
			w.runs(b, []*node{n})
		case "ins", "customXml", "smartTag":
			closeTo(0)
			w.blocks(b, n.in)
		}
	}
	closeTo(0)
}

// runs writes what is in a paragraph. What was deleted with changes tracked (w:del) is not there.
func (w *word) runs(b *strings.Builder, all []*node) {
	for _, n := range all {
		switch n.name {
		case "r":
			var in strings.Builder
			w.run(&in, n)
			if in.Len() == 0 || n.on("vanish") {
				continue
			}
			before, after := "", ""
			style := n.at("rPr", "rStyle").attrs["val"]
			for _, look := range [][2]string{{"b", "strong"}, {"i", "em"}, {"strike", "s"}} {
				if n.on(look[0]) || look[0] == "b" && w.strong[style] || look[0] == "i" && w.em[style] {
					before, after = before+"<"+look[1]+">", "</"+look[1]+">"+after
				}
			}
			switch n.at("rPr", "vertAlign").attrs["val"] {
			case "superscript":
				before, after = before+"<sup>", "</sup>"+after
			case "subscript":
				before, after = before+"<sub>", "</sub>"+after
			}
			b.WriteString(before + in.String() + after)
		case "hyperlink":
			to := w.links[n.attrs["id"]]
			if to == "" && n.attrs["anchor"] != "" {
				to = "#" + url.PathEscape(n.attrs["anchor"])
			}
			var in []*node
			for _, c := range n.in { // the name of a place is not inside a link
				if c.name == "bookmarkStart" {
					w.runs(b, []*node{c})
				} else {
					in = append(in, c)
				}
			}
			b.WriteString(`<a href="` + html.EscapeString(to) + `">`)
			w.runs(b, in)
			b.WriteString("</a>")
		case "bookmarkStart":
			if name := n.attrs["name"]; name != "" && name != "_GoBack" {
				b.WriteString(`<a id="` + html.EscapeString(name) + `"></a>`)
			}
		case "ins", "smartTag", "customXml", "fldSimple":
			w.runs(b, n.in)
		case "sdt":
			w.runs(b, n.at("sdtContent").in)
		}
	}
}

func (w *word) run(b *strings.Builder, r *node) {
	for _, n := range r.in {
		switch n.name {
		case "t":
			if w.left -= len(n.text); w.left > 0 {
				b.WriteString(html.EscapeString(n.text))
			}
		case "tab":
			b.WriteString(" ")
		case "br", "cr":
			if n.attrs["type"] == "" {
				b.WriteString("<br>")
			}
		case "noBreakHyphen":
			b.WriteString("‑")
		case "drawing", "pict":
			w.picture(b, n)
		case "AlternateContent":
			if c := n.find("drawing"); c.name != "" {
				w.picture(b, c)
			}
		case "footnoteReference":
			if id := n.attrs["id"]; w.notes[id] != nil {
				w.told = append(w.told, id)
				k := strconv.Itoa(len(w.told))
				b.WriteString(`<sup><a id="back-` + k + `" href="#note-` + k + `">` + k + `</a></sup>`)
			}
		}
	}
}

// picture writes a picture kept in the document, when a browser can show it: not the drawings of old Word (.emf, .wmf).
func (w *word) picture(b *strings.Builder, n *node) {
	to := w.links[n.find("blip").attrs["embed"]]
	if to == "" {
		to = w.links[n.find("imagedata").attrs["id"]]
	}
	switch strings.ToLower(path.Ext(to)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		b.WriteString(`<img src="` + html.EscapeString((&url.URL{Path: to}).EscapedPath()) + `" alt="` + html.EscapeString(n.find("docPr").attrs["descr"]) + `">`)
	}
}

func (w *word) writeNotes(b *strings.Builder) {
	if len(w.told) == 0 {
		return
	}
	b.WriteString("<hr><ol>")
	for i := 0; i < len(w.told); i++ {
		k := strconv.Itoa(i + 1)
		b.WriteString(`<li><a id="note-` + k + `"></a>`)
		w.blocks(b, w.notes[w.told[i]].in)
		b.WriteString(` <a href="#back-` + k + `">↩</a></li>`)
	}
	b.WriteString("</ol>")
}
