package document

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

const nav = `<html xmlns:epub="http://www.idpf.org/2007/ops"><head><title/></head><body>
	<nav epub:type="landmarks"><ol><li><a href="text/two.xhtml">Start</a></li></ol></nav>
	<nav epub:type="toc" id="toc"><h1>Contents</h1><ol>
		<li><span>Part <i>one</i></span><ol><li><a href="text/two.xhtml#p1">The
			first</a></li><li><a href="text/one%20a.xhtml">Last &amp; least</a></li></ol></li>
		<li><a href="text/two.xhtml"><img src="x.png"/></a><ol><li><a href="#toc">Here</a></li></ol></li>
		<li><a href="https://example.org/text/two.xhtml">Away</a></li><li><a href="../../../etc/passwd">Up</a></li>
	</ol></nav></body></html>`

const ncx = `<?xml version="1.0"?><ncx xmlns="http://www.daisy.org/z3986/2005/ncx/"><navMap>
	<navPoint id="a"><navLabel><text>Part one</text></navLabel><content src="text/two.xhtml"/>
		<navPoint id="b"><navLabel><text> The  first </text></navLabel><content src="text/two.xhtml#p1"/></navPoint></navPoint>
	<navPoint id="c"><navLabel><text>Last</text></navLabel><content src="text/one%20a.xhtml"/></navPoint></navMap></ncx>`

func TestEPUBChapters(t *testing.T) {
	const item = `<item id="img"`
	newer, older := `<item id="nav" href="nav.xhtml" properties="scripted nav" media-type="application/xhtml+xml"/>`, `<item id="ncx" href="toc.ncx" media-type="application/x-dtbncx+xml"/>`
	fromNav := []Chapter{{"Part one", 0, ""}, {"The first", 1, "/OEBPS/text/two.xhtml#p1"}, {"Last & least", 1, "/OEBPS/text/one%20a.xhtml"},
		{"Here", 0, "/OEBPS/nav.xhtml#toc"}, {"Away", 0, ""}, {"Up", 0, "/etc/passwd"}}
	fromNCX := []Chapter{{"Part one", 0, "/OEBPS/text/two.xhtml"}, {"The first", 1, "/OEBPS/text/two.xhtml#p1"}, {"Last", 0, "/OEBPS/text/one%20a.xhtml"}}
	for name, c := range map[string]struct {
		items, nav, ncx string
		want            []Chapter
	}{
		"none":             {"", nav, ncx, nil},
		"the newer":        {older + newer, nav, ncx, fromNav},
		"the older":        {older, "", ncx, fromNCX},
		"an empty newer":   {newer + older, `<html><body><nav epub:type="toc"/></body></html>`, ncx, fromNCX},
		"both broken":      {newer + older, "<nav", "<ncx><navMap><navPoint>", nil},
		"files not there":  {newer + older, "", "", nil},
		"too deep to read": {older, "", "<ncx><navMap>" + strings.Repeat("<navPoint>", 200_000), nil},
	} {
		files := harbour()
		files["OEBPS/book.opf"] = strings.Replace(files["OEBPS/book.opf"], item, c.items+item, 1)
		if c.nav != "" {
			files["OEBPS/nav.xhtml"] = c.nav
		}
		if c.ncx != "" {
			files["OEBPS/toc.ncx"] = c.ncx
		}
		file := book(t, files)
		d, err := Read(EPUB, bytes.NewReader(file), int64(len(file)))
		if err != nil {
			t.Fatal(name, err)
		}
		if !slices.Equal(d.Chapters, c.want) {
			t.Errorf("%s: %+v", name, d.Chapters)
		}
	}
}
