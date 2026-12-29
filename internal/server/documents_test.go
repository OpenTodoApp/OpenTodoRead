package server

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The same file again puts back an original that went missing, in the article it had.
func TestOriginalMissing(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	const page = "# Tides\n\nHigh at six.\n"
	bring := func() any {
		t.Helper()
		res, out := b.call("POST", "/api/v1/files?name=tides.md", page)
		if res.Code != 200 {
			t.Fatalf("%d %v", res.Code, out)
		}
		return out["item"].(map[string]any)["id"]
	}
	id := bring()
	at := fmt.Sprintf("/api/v1/items/%v/file", id)
	folder := filepath.Join(s.Store.Dir(), store.OriginalsFolder)
	in, err := os.ReadDir(folder)
	if err != nil || len(in) != 1 {
		t.Fatalf("in the folder: %v %v", in, err)
	}
	if err := os.Remove(filepath.Join(folder, in[0].Name())); err != nil {
		t.Fatal(err)
	}
	if out := b.must(404, "GET", at, nil); !strings.Contains(fmt.Sprint(out), "original_missing") {
		t.Errorf("missing: %v", out)
	}
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", id), nil)
	if again := bring(); again != id {
		t.Errorf("article %v, was %v", again, id)
	}
	if res, _ := b.call("GET", at, nil); res.Code != 200 || res.Body.String() != page {
		t.Errorf("brought in again: %d %q", res.Code, res.Body)
	}
}

// A book is an article under Later, with its pictures and its original.
func TestDocuments(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	var file bytes.Buffer
	z := zip.NewWriter(&file)
	for _, f := range [][2]string{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container><rootfiles><rootfile full-path="book.opf"/></rootfiles></container>`},
		{"book.opf", `<package><metadata><title>The Harbour</title><creator>Ada Reyes</creator></metadata><manifest><item id="toc" href="toc.ncx" media-type="application/x-dtbncx+xml"/><item id="a" href="text/a.xhtml" media-type="application/xhtml+xml"/><item id="n" href="text/notes.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/><itemref idref="n" linear="no"/></spine></package>`},
		{"toc.ncx", `<ncx><navMap><navPoint><navLabel><text>Boats</text></navLabel><content src="text/a.xhtml"/><navPoint><navLabel><text>&lt;b&gt;Six&lt;/b&gt;</text></navLabel><content src="text/notes.xhtml#n1"/></navPoint></navPoint><navPoint><navLabel><text>Out</text></navLabel><content src="https://example.org/"/></navPoint></navMap></ncx>`},
		{"text/a.xhtml", `<html><body><p>Boats at <a href="b.xhtml#n1">dawn</a>, <a href="https://example.org/">elsewhere</a><a id="r1" href="notes.xhtml#n1">1</a>.</p><img src="../pic.png" onerror="alert(1)"/><script>alert(2)</script></body></html>`},
		{"text/notes.xhtml", `<html><body><p id="n1">At six. <a href="a.xhtml#r1">Back</a></p></body></html>`},
		{"pic.png", "\x89PNG\r\n\x1a\nharbour"},
	} {
		w, err := z.CreateHeader(&zip.FileHeader{Name: f[0], Method: zip.Store})
		if err == nil {
			_, err = w.Write([]byte(f[1]))
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	_ = z.Close()
	get := func(at string) *httptest.ResponseRecorder { res, _ := b.call("GET", at, nil); return res }
	send := func(name string, file []byte) (int, map[string]any) {
		t.Helper()
		res, out := b.call("POST", "/api/v1/files?name="+name, string(file))
		return res.Code, out
	}
	if code, _ := send("x.epub", file.Bytes()); code != http.StatusUnauthorized {
		t.Fatalf("signed out: %d", code)
	}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	code, out := send("harbour.epub", file.Bytes())
	if code != http.StatusOK {
		t.Fatalf("%d %v", code, out)
	}
	it := out["item"].(map[string]any)
	html := it["content"].(string)
	if it["title"] != "The Harbour" || it["author"] != "Ada Reyes" || it["later"] != "someday" || it["file"] != "application/epub+zip" || it["url"] != "" ||
		it["enclosureType"] != nil || strings.Contains(html, "alert") || strings.Contains(html, "b.xhtml") || !strings.Contains(html, `href="https://example.org/"`) {
		t.Fatalf("saved %v", it)
	}
	// A note's number goes to the note, and the note back to it.
	for _, want := range []string{`<a href="#in-1" id="in-2"`, `<p id="in-1">At six. <a href="#in-2"`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in %s", want, html)
		}
	}
	// Its own contents lead to places in the text, and only there; a list of articles does not have them.
	if got, want := fmt.Sprint(it["chapters"]), "[map[at:in-3 depth:0 name:Boats] map[at:in-1 depth:1 name:<b>Six</b>]]"; got != want || !strings.Contains(html, `<a id="in-3"></a>`) {
		t.Errorf("chapters %s in %s", got, html)
	}
	if again := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", it["id"]), nil)["item"].(map[string]any); fmt.Sprint(again["chapters"]) != fmt.Sprint(it["chapters"]) {
		t.Errorf("read again: %v", again["chapters"])
	}
	if strings.Contains(get("/api/v1/items?show=later").Body.String(), "chapters") {
		t.Error("a list with the chapters")
	}
	src := regexp.MustCompile(`src="([^"]+)"`).FindStringSubmatch(html)
	if src == nil {
		t.Fatalf("no picture in %s", html)
	}
	if res := get(strings.ReplaceAll(src[1], "&amp;", "&")); res.Code != 200 || res.Header().Get("Content-Type") != "image/png" || !strings.HasSuffix(res.Body.String(), "harbour") {
		t.Errorf("picture: %d %v", res.Code, res.Header())
	}
	at := fmt.Sprintf("/api/v1/items/%v/file", it["id"])
	if res := get(at); !bytes.Equal(res.Body.Bytes(), file.Bytes()) || res.Header().Get("Content-Disposition") != "attachment; filename=harbour.epub" ||
		!strings.Contains(res.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("original: %d bytes, %v", res.Body.Len(), res.Header())
	}

	// The same file again is the same article, also under another name.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/items/%v", it["id"]), map[string]any{"read": true})
	if _, again := send("other.epub", file.Bytes()); again["item"].(map[string]any)["id"] != it["id"] {
		t.Error("saved twice")
	}
	if n := len(b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any)); n != 1 {
		t.Errorf("%d under Later", n)
	}

	// A page in a file is as much anyone's as one on the web; without a title, the file's name is it.
	_, out = send("Tide_table.md", []byte("High at six. <script>alert(1)</script> ![](map.png)\n"))
	if it := out["item"].(map[string]any); it["title"] != "Tide table" || strings.Contains(it["content"].(string), "alert") || strings.Contains(it["content"].(string), "<img") {
		t.Errorf("markdown %v", it)
	}
	_, out = send("notes.md", []byte("High at six.[^1]\n\n[^1]: In summer.\n"))
	if html := out["item"].(map[string]any)["content"].(string); strings.Count(html, `href="#in-`) != 2 || strings.Count(html, `id="in-`) != 2 {
		t.Errorf("markdown's notes: %s", html)
	}
	for name, file := range map[string]string{"a.zip": "PK\x03\x04", "a.pdf": "%PDF-1.4 no", "a.csv": "a,b"} {
		if code, out := send(name, []byte(file)); code < 400 || code >= 500 {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
	if res := get("/api/v1/items/999/file"); res.Code != 404 {
		t.Errorf("none: %d", res.Code)
	}
}

// A Word document and a picture are articles too, with their pictures and their originals.
func TestWordAndPictures(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "Ada", "password": "a long password"})
	const png = "\x89PNG\r\n\x1a\nharbour"
	var file bytes.Buffer
	z := zip.NewWriter(&file)
	for name, in := range map[string]string{
		"word/document.xml":            `<w:document xmlns:w="w" xmlns:r="r"><w:body><w:p><w:hyperlink r:id="r1"><w:r><w:t>Tides &lt;b&gt;</w:t></w:r></w:hyperlink></w:p><w:p><w:r><w:drawing><blip r:embed="r2"/></w:drawing></w:r></w:p></w:body></w:document>`,
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="r1" Target="javascript:alert(1)" TargetMode="External"/><Relationship Id="r2" Target="media/a.png"/></Relationships>`,
		"word/media/a.png":             png,
	} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(in))
	}
	_ = z.Close()
	src := regexp.MustCompile(`src="([^"]+)"`)
	for name, body := range map[string]string{"The_tides.docx": file.String(), "The tides.png": png} {
		res, out := b.call("POST", "/api/v1/files?name="+strings.ReplaceAll(name, " ", "%20"), body)
		if res.Code != 200 {
			t.Fatalf("%s: %d %v", name, res.Code, out)
		}
		it := out["item"].(map[string]any)
		html := it["content"].(string)
		if it["title"] != "The tides" || strings.Contains(html, "javascript") || strings.HasSuffix(name, "docx") && !strings.Contains(html, "Tides &lt;b&gt;") {
			t.Errorf("%s: %v %s", name, it["title"], html)
		}
		m := src.FindStringSubmatch(html)
		if m == nil {
			t.Fatalf("%s has no picture: %s", name, html)
		}
		if res, _ := b.call("GET", strings.ReplaceAll(m[1], "&amp;", "&"), nil); res.Code != 200 || res.Body.String() != png {
			t.Errorf("%s: its picture is %d", name, res.Code)
		}
		if res, _ := b.call("GET", fmt.Sprintf("/api/v1/items/%v/file", it["id"]), nil); res.Body.String() != body || !strings.HasPrefix(res.Header().Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: its original, %v", name, res.Header())
		}
	}
}
