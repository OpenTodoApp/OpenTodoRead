package document

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"
)

const w = ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"`

func para(style, text string) string {
	return `<w:p><w:pPr>` + style + `</w:pPr><w:r><w:t>` + text + `</w:t></w:r></w:p>`
}

func item(list, level, text string) string {
	return para(`<w:numPr><w:ilvl w:val="`+level+`"/><w:numId w:val="`+list+`"/></w:numPr>`, text)
}

func letter(t *testing.T, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, in := range map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document` + w + `><w:body>` + body + `</w:body></w:document>`,
		"word/styles.xml": `<w:styles` + w + `><w:style w:type="paragraph" w:styleId="Titolo"><w:name w:val="Title"/></w:style>
			<w:style w:type="paragraph" w:styleId="Titolo1"><w:name w:val="heading 1"/></w:style>
			<w:style w:type="paragraph" w:styleId="Mio"><w:name w:val="mine"/><w:basedOn w:val="Titolo1"/></w:style>
			<w:style w:type="character" w:styleId="Forte"><w:name w:val="Strong"/><w:rPr><w:b/></w:rPr></w:style></w:styles>`,
		"word/numbering.xml": `<w:numbering` + w + `><w:abstractNum w:abstractNumId="0"><w:lvl w:ilvl="0"><w:numFmt w:val="bullet"/></w:lvl><w:lvl w:ilvl="1"><w:numFmt w:val="decimal"/></w:lvl></w:abstractNum><w:num w:numId="7"><w:abstractNumId w:val="0"/></w:num></w:numbering>`,
		"word/footnotes.xml": `<w:footnotes` + w + `><w:footnote w:type="separator" w:id="0"/><w:footnote w:id="2">` + para("", "A note.") + `</w:footnote></w:footnotes>`,
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="r1" Target="https://a.example/?a=1&amp;b=2" TargetMode="External"/>
			<Relationship Id="r2" Target="media/i 1.png"/><Relationship Id="r3" Target="media/i.emf"/><Relationship Id="r4" Target="../../../etc/x.png"/></Relationships>`,
		"word/media/i 1.png": "\x89PNG picture",
		"docProps/core.xml":  `<cp:coreProperties xmlns:cp="c" xmlns:dc="d"><dc:title>Template 3</dc:title><dc:creator>Ada</dc:creator></cp:coreProperties>`,
	} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(in))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestDOCX(t *testing.T) {
	picture := func(id string) string {
		return `<w:p><w:r><w:drawing><wp:docPr descr="A &quot;boat&quot;"/><a:blip r:embed="` + id + `"/></w:drawing></w:r></w:p>`
	}
	file := letter(t, para(`<w:pStyle w:val="Titolo"/>`, "Tides")+`<w:bookmarkStart w:name="top"/>`+para(`<w:pStyle w:val="Mio"/>`, "Morning")+
		`<w:p><w:r><w:t xml:space="preserve">High </w:t></w:r><w:r><w:rPr><w:rStyle w:val="Forte"/><w:i/></w:rPr><w:t>at &lt;six&gt;</w:t></w:r><w:r><w:rPr><w:b w:val="0"/></w:rPr><w:t>.</w:t></w:r>
		<w:del><w:r><w:delText>gone</w:delText></w:r></w:del><w:ins><w:r><w:t>new</w:t></w:r></w:ins><w:r><w:footnoteReference w:id="2"/></w:r>
		<w:hyperlink r:id="r1"><w:bookmarkStart w:name="here"/><w:r><w:t>site</w:t></w:r></w:hyperlink><w:hyperlink w:anchor="here"><w:r><w:t>up</w:t></w:r></w:hyperlink></w:p>`+
		item("7", "0", "a")+item("7", "1", "b")+item("7", "1", "c")+item("7", "0", "d")+item("7", "1", "e")+
		`<w:tbl><w:tr><w:trPr><w:tblHeader/></w:trPr><w:tc><w:tcPr><w:gridSpan w:val="2"/></w:tcPr>`+para("", "x")+`</w:tc></w:tr></w:tbl>`+
		picture("r2")+picture("r3")+picture("r4"))
	if Kind("Letter.DOCX", file) != DOCX || Kind("letter.zip", file) != "" {
		t.Error("the kind of a Word document")
	}
	d, err := Read(DOCX, bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	want := `<a id="top"></a><h2>Morning</h2><p>High <strong><em>at &lt;six&gt;</em></strong>.new<sup><a id="back-1" href="#note-1">1</a></sup>` +
		`<a id="here"></a><a href="https://a.example/?a=1&amp;b=2">site</a><a href="#here">up</a></p>` +
		`<ul><li>a<ol><li>b</li><li>c</li></ol></li><li>d<ol><li>e</li></ol></li></ul>` +
		`<table><tr><th colspan="2"><p>x</p></th></tr></table>` +
		`<p><img src="/word/media/i%201.png" alt="A &#34;boat&#34;"></p><p><img src="/etc/x.png" alt="A &#34;boat&#34;"></p>` +
		`<hr><ol><li><a id="note-1"></a><p>A note.</p> <a href="#back-1">↩</a></li></ol>`
	if d.Title != "Tides" || d.Author != "Ada" || d.Parts[0].HTML != want {
		t.Errorf("%q %q\n%s\nnot\n%s", d.Title, d.Author, d.Parts[0].HTML, want)
	}
	if img, err := Image(DOCX, bytes.NewReader(file), int64(len(file)), "word/media/i 1.png"); err != nil || string(img) != "\x89PNG picture" {
		t.Errorf("image %q %v", img, err)
	}
	for what, body := range map[string]string{"empty": "", "too deep": strings.Repeat("<w:p>", deepest+1), "not closed": "<w:p>"} {
		file := letter(t, body)
		if _, err := Read(DOCX, bytes.NewReader(file), int64(len(file))); !errors.Is(err, ErrBroken) {
			t.Errorf("%s: %v", what, err)
		}
	}
	var out strings.Builder
	if err := ServeApart(bytes.NewReader(file), &out); err != nil || !strings.Contains(out.String(), "Morning") {
		t.Errorf("apart: %v %s", err, out.String())
	}
}

func TestPicture(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nrest")
	kind := Kind("x", png)
	d, err := Read(kind, bytes.NewReader(png), int64(len(png)))
	if err != nil || kind != "image/png" || !strings.Contains(d.Parts[0].HTML, "<img") {
		t.Fatal(kind, d, err)
	}
	if got, err := Image(kind, bytes.NewReader(png), int64(len(png)), "anything"); err != nil || !bytes.Equal(got, png) {
		t.Error("the picture is not the file")
	}
	if Kind("x.webp", []byte("RIFF")) != "" || Kind("x", []byte("RIFF1234WEBPVP8 ")) != "image/webp" {
		t.Error("webp")
	}
}
