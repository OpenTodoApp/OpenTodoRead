package document

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func book(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	put := func(name, text string) {
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err == nil {
			_, err = w.Write([]byte(text))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	put("mimetype", EPUB)
	for name, text := range files {
		put(name, text)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func harbour() map[string]string {
	return map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/book.opf"/></rootfiles></container>`,
		"OEBPS/book.opf": `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
			<dc:title>The Harbour</dc:title><dc:creator>Ada Reyes</dc:creator><dc:creator>Lin Park</dc:creator><meta name="cover" content="img"/></metadata>
			<manifest><item id="one" href="text/one%20a.xhtml" media-type="application/xhtml+xml"/><item id="two" href="text/two.xhtml" media-type="application/xhtml+xml"/>
			<item id="img" href="cover.png" media-type="image/png"/></manifest>
			<spine><itemref idref="two"/><itemref idref="gone"/><itemref idref="one"/></spine></package>`,
		"OEBPS/text/one a.xhtml": `<html><head><title>x</title></head><body><p>Last.</p></body></html>`,
		"OEBPS/text/two.xhtml":   `<html><head><title/></head><body class="a"><a id="p1"/><h1>First</h1><p>Before<br/>dawn.</p><script src="x.js"/><p>After.</p></body></html>`,
		"OEBPS/cover.png":        "\x89PNG picture",
	}
}

func TestEPUB(t *testing.T) {
	file := book(t, harbour())
	if k := Kind("anything.bin", file); k != EPUB {
		t.Fatalf("kind %q", k)
	}
	d, err := Read(EPUB, bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	if d.Title != "The Harbour" || d.Author != "Ada Reyes, Lin Park" || len(d.Parts) != 3 {
		t.Fatalf("read %+v", d)
	}
	if d.Parts[0].HTML != `<img src="/OEBPS/cover.png" alt="">` || d.Parts[1].Name != "OEBPS/text/two.xhtml" ||
		d.Parts[1].HTML != `<a id="p1"></a><h1>First</h1><p>Before<br/>dawn.</p><script src="x.js"></script><p>After.</p>` || d.Parts[2].HTML != "<p>Last.</p>" {
		t.Errorf("parts %+v", d.Parts)
	}
	if img, err := Image(EPUB, bytes.NewReader(file), int64(len(file)), "OEBPS/cover.png"); err != nil || string(img) != "\x89PNG picture" {
		t.Errorf("image %q %v", img, err)
	}
	for _, name := range []string{"../secret", "OEBPS/none.png", ""} {
		if img, err := Image(EPUB, bytes.NewReader(file), int64(len(file)), name); err == nil {
			t.Errorf("%q gave %q", name, img)
		}
	}
}

// Pages out of the book's order are given as such, and a page keeps the id of its body, which links go to.
func TestEPUBAside(t *testing.T) {
	files := harbour()
	files["OEBPS/book.opf"] = strings.Replace(files["OEBPS/book.opf"], `<itemref idref="two"/>`, `<itemref idref="two" linear="no"/>`, 1)
	files["OEBPS/text/one a.xhtml"] = `<html><body class="c" id='ch1'><p>Last.</p></body></html>`
	file := book(t, files)
	d, err := Read(EPUB, bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Parts) != 3 || d.Parts[0].Aside || !d.Parts[1].Aside || d.Parts[2].Aside || d.Parts[2].HTML != "<a id='ch1'></a><p>Last.</p>" {
		t.Errorf("parts %+v", d.Parts)
	}
	files["OEBPS/book.opf"] = strings.Replace(files["OEBPS/book.opf"], `<itemref idref="one"/>`, "", 1)
	file = book(t, files)
	if _, err := Read(EPUB, bytes.NewReader(file), int64(len(file))); !errors.Is(err, ErrBroken) {
		t.Errorf("nothing in its order: %v", err)
	}
}

func TestEPUBLocked(t *testing.T) {
	for method, want := range map[string]error{"http://www.w3.org/2001/04/xmlenc#aes128-cbc": ErrLocked, "http://www.idpf.org/2008/embedding": nil} {
		files := harbour()
		files["META-INF/encryption.xml"] = `<encryption xmlns:enc="http://www.w3.org/2001/04/xmlenc#"><enc:EncryptedData><enc:EncryptionMethod Algorithm="` + method + `"/></enc:EncryptedData></encryption>`
		file := book(t, files)
		if _, err := Read(EPUB, bytes.NewReader(file), int64(len(file))); !errors.Is(err, want) {
			t.Errorf("%s: %v", method, err)
		}
	}
}

func TestEPUBTooLong(t *testing.T) {
	files := harbour()
	files["OEBPS/text/two.xhtml"] = strings.Repeat("a", mostText+1)
	file := book(t, files)
	if _, err := Read(EPUB, bytes.NewReader(file), int64(len(file))); !errors.Is(err, ErrBroken) {
		t.Errorf("%v", err)
	}
}

func TestText(t *testing.T) {
	for _, c := range []struct{ name, in, title, author, html string }{
		{"a.md", "# The *Harbour*\n\nBoats & [tides](https://example.org).\n", "The Harbour", "", "<p>Boats &amp; <a href=\"https://example.org\">tides</a>.</p>\n"},
		{"a.md", "---\ntitle: \"Notes\"\nauthor: Ada\n---\n# One\n\nx\n", "Notes", "Ada", "<h1>One</h1>\n<p>x</p>\n"},
		{"a.markdown", "\ufeffNo title\r\n", "", "", "<p>No title</p>\n"},
		{"a.txt", "One <b>\nline\n\nTwo\n", "", "", "<p>One &lt;b&gt;\nline</p>\n<p>Two</p>\n"},
	} {
		d, err := Read(Kind(c.name, []byte(c.in)), strings.NewReader(c.in), int64(len(c.in)))
		if err != nil {
			t.Fatal(c.in, err)
		}
		if got := strings.TrimLeft(d.Parts[0].HTML, "\n"); d.Title != c.title || d.Author != c.author || got != c.html {
			t.Errorf("%q: %q by %q: %q", c.in, d.Title, d.Author, got)
		}
	}
}

func TestKind(t *testing.T) {
	for name, start := range map[string]string{"a.zip": "PK\x03\x04x", "a.exe": "MZ\x00", "a.md": "a\x00b", "a.csv": "a,b", "none": "text"} {
		if k := Kind(name, []byte(start)); k != "" {
			t.Errorf("%s is %s", name, k)
		}
	}
	if n := Name(`C:\books\The_Harbour.v2.epub`); n != "The Harbour.v2" {
		t.Errorf("name %q", n)
	}
}

// written is a PDF with these pages, each the operators that write it, in Courier (every letter 0.6 of its size wide), or in
// a composite font, G, whose letters are two bytes each and whose widths the library does not give, or in T, whose drawings have
// names that say nothing.
func written(pages ...string) []byte {
	var out bytes.Buffer
	var at []int
	object := func(body string) {
		at = append(at, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(at), body)
	}
	out.WriteString("%PDF-1.4\n")
	object("<< /Type /Catalog /Pages 2 0 R >>")
	kids := ""
	for i := range pages {
		kids += fmt.Sprintf("%d 0 R ", 4+2*i)
	}
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, len(pages)))
	object("<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding /FirstChar 32 /LastChar 126 /Widths [" + strings.Repeat("600 ", 95) + "] >>")
	for i, p := range pages {
		object(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F 3 0 R /G %d 0 R /T %d 0 R >> >> /Contents %d 0 R >>", 4+2*len(pages), 6+2*len(pages), 5+2*i))
		object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(p), p))
	}
	object(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /Composite /Encoding /Identity-H /ToUnicode %d 0 R >>", len(at)+2))
	letters := "1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n1 beginbfrange\n<0020> <007E> <0020>\nendbfrange"
	object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(letters), letters))
	object(fmt.Sprintf("<< /Type /Font /Subtype /Type3 /FontMatrix [.0005 0 0 -.0005 0 0] /FirstChar 1 /LastChar 66 /Widths [%s] /Encoding << /Differences [0 /g0 /g1 /g2 /A /B /g5 /g6] >> /ToUnicode %d 0 R >>", strings.Repeat("1000 ", 66), len(at)+2))
	letters = "1 begincodespacerange\n<00> <FF>\nendcodespacerange\n2 beginbfchar\n<01> <0054>\n<06> <FB01>\nendbfchar\n2 beginbfrange\n<02> <03> [<0069> <0064>]\n<04> <04> <0065>\nendbfrange\n1 beginbfchar\n<05> <0073>\nendbfchar"
	object(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(letters), letters))
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(at)+1)
	for _, o := range at {
		fmt.Fprintf(&out, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(at)+1, xref)
	return out.Bytes()
}

func write(size, x, y int, text string) string {
	return fmt.Sprintf("BT /F %d Tf %d %d Td (%s) Tj ET\n", size, x, y, text)
}

// composite writes in the font G, as the programs that make such files do.
func composite(size, x, y int, text string) string {
	hex := ""
	for _, c := range text {
		hex += fmt.Sprintf("%04X", c)
	}
	return fmt.Sprintf("BT /G %d Tf %d %d Td [<%s>] TJ ET\n", size, x, y, hex)
}

func TestPDFCompositeFont(t *testing.T) {
	alone := "" // each letter in its own place, the spaces too
	for i, c := range "A calm sea." {
		alone += composite(10, 72+6*i, 700, string(c))
	}
	for name, c := range map[string]struct{ page, want string }{
		"a word in two runs": {composite(10, 72, 700, "The har") + composite(10, 105, 700, "bour is ") + composite(10, 140, 700, "open."), "<p>The harbour is open.</p>\n"},
		"letters one by one": {alone, "<p>A calm sea.</p>\n"},
		"wide letters":       {composite(10, 72, 700, "MW") + composite(10, 90, 700, "M."), "<p>MWM.</p>\n"},
		"two columns":        {composite(10, 72, 700, "Boats.") + composite(10, 320, 700, "Tides."), "<p>Boats.</p>\n<p>Tides.</p>\n"},
		"then another font":  {composite(10, 72, 700, "The har") + write(10, 105, 700, "bour.") + write(10, 141, 700, "Open."), "<p>The harbour. Open.</p>\n"},
	} {
		file := written(c.page)
		d, err := Read(PDF, bytes.NewReader(file), int64(len(file)))
		if err != nil || len(d.Parts) != 1 {
			t.Errorf("%s: %+v %v", name, d, err)
		} else if d.Parts[0].HTML != c.want {
			t.Errorf("%s: %q", name, d.Parts[0].HTML)
		}
	}
}

// What a font says its letters are comes before the names of their drawings, which Chrome makes up for a variable font, and
// its widths are in its own unit.
func TestPDFLettersAFontSays(t *testing.T) {
	file := written("BT /T 10 Tf 72 700 Td (\\001\\002) Tj 11 0 Td [(\\003)-100(\\004)] TJ 12 0 Td (\\005\\006) Tj 15 0 Td (AB) Tj ET\n" +
		write(10, 72, 688, "It stops.")) // 5 points a letter
	d, err := Read(PDF, bytes.NewReader(file), int64(len(file)))
	if err != nil || len(d.Parts) != 1 {
		t.Fatalf("%+v %v", d, err)
	}
	if want := "<p>Tidesfi AB It stops.</p>\n"; d.Parts[0].HTML != want {
		t.Errorf("%q", d.Parts[0].HTML)
	}
}

func TestPDF(t *testing.T) {
	head := func(n int) string { return write(8, 72, 760, "THE HARBOUR REVIEW") + write(8, 300, 30, fmt.Sprint(n)) }
	file := written(
		head(1)+write(20, 72, 700, "On tides")+
			write(10, 72, 660, "The boats leave before dawn and come back when the can-")+
			write(10, 72, 648, "nery opens. Nobody shouts.")+
			write(10, 72, 620, "A second paragraph starts here and goes on over the end"),
		head(2)+write(10, 72, 700, "of the page.")+write(14, 72, 660, "What stays")+write(10, 72, 640, "Salt \\(and rope\\)."),
		head(3)+write(10, 72, 700, "The end."))
	d, err := Read(Kind("x", file), bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	want := `<p>The boats leave before dawn and come back when the cannery opens. Nobody shouts.</p>
<p>A second paragraph starts here and goes on over the end of the page.</p>
<h2>What stays</h2>
<p>Salt (and rope).</p>
<p>The end.</p>
`
	if d.Title != "On tides" || d.Parts[0].HTML != want {
		t.Errorf("%q\n%s", d.Title, d.Parts[0].HTML)
	}
}

func TestPDFWithoutText(t *testing.T) {
	file := written("0 0 100 100 re f")
	if d, err := Read(PDF, bytes.NewReader(file), int64(len(file))); err != nil || len(d.Parts) != 0 {
		t.Errorf("%+v %v", d, err)
	}
	for _, broken := range [][]byte{[]byte("%PDF-1.4\nnothing"), file[:len(file)/2]} {
		if _, err := Read(PDF, bytes.NewReader(broken), int64(len(broken))); !errors.Is(err, ErrBroken) {
			t.Errorf("%v", err)
		}
	}
}

// The PDF is read by a program apart, which says what went wrong as Read does.
func TestApart(t *testing.T) {
	var out bytes.Buffer
	if err := ServeApart(bytes.NewReader(written(write(10, 72, 700, "The end."))), &out); err != nil || !strings.Contains(out.String(), "The end.") {
		t.Errorf("%s %v", &out, err)
	}
	if _, err := Apart(t.Context(), "/bin/false", PDF, []byte("%PDF-")); !errors.Is(err, ErrBroken) {
		t.Errorf("%v", err)
	}
	if _, err := Apart(t.Context(), filepath.Join(t.TempDir(), "gone"), PDF, []byte("%PDF-")); !errors.Is(err, ErrNoReader) {
		t.Errorf("a program that is not there: %v", err)
	}
	if d, err := Apart(t.Context(), "/bin/false", Text, []byte("x")); err != nil || len(d.Parts) != 1 {
		t.Errorf("%v", err)
	}
}

func FuzzPDF(f *testing.F) {
	f.Add(written(write(10, 72, 700, "The end.")))
	f.Add(written("BT /T 10 Tf 72 700 Td [(\\001\\002)-100(\\003)] TJ T* (\\004) ' ET"))
	f.Fuzz(func(_ *testing.T, file []byte) { _, _ = Read(PDF, bytes.NewReader(file), int64(len(file))) })
}
