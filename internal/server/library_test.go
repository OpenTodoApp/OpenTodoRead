package server

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"testing"
)

// form is a request's body with these files in it, and its kind.
func form(t *testing.T, files ...string) (body, kind string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for i, f := range files {
		p, err := w.CreateFormFile("file", fmt.Sprint(i))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.WriteString(p, f)
	}
	_ = w.Close()
	return b.String(), w.FormDataContentType()
}

// libraryID makes the 26 characters Reader calls a thing by.
func libraryID(n int) string { return fmt.Sprintf("01h%023d", n) }

// A whole Reader library: what was still to read is under Later, what was archived in the memory, with the texts and files
// of the zip; the same thing is there once, and bringing it in again changes nothing.
func TestImportLibrary(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := signedUp(t, s)
	book := func(title string) string {
		return packed(t, "mimetype", "application/epub+zip",
			"META-INF/container.xml", `<container><rootfiles><rootfile full-path="book.opf"/></rootfiles></container>`,
			"book.opf", `<package><metadata><title>`+title+`</title></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
			"a.xhtml", `<html><body><p>The tide turns at six in `+title+`.</p></body></html>`)
	}
	text := func(about string) string {
		return "<p>" + strings.Repeat("What "+about+" says about the sea. ", 20) + "</p><script>alert(1)</script>"
	}
	rows, files := "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\n", []string{}
	row := func(n int, title, url, tags, location, ext, file string) {
		rows += fmt.Sprintf("%s,%s,%s,\"%s\",2024-05-06 07:08:09+00:00,0,%s,True\n", title, url, libraryID(n), tags, location)
		if ext != "" {
			files = append(files, fmt.Sprintf("Library/%s (%s).%s", title, libraryID(n), ext), file)
		}
	}
	row(1, "The pier", "https://coast.example/pier", "['sea']", "archive", "html", text("the pier"))
	row(2, "The boats", "https://coast.example/boats", "['sea', 'work']", "new", "html", text("a boat"))
	row(3, "The boats again", "http://coast.example/boats/?utm_source=x", "", "later", "html", text("a boat"))
	row(4, "A letter", "mailto:reader-forwarded-email/1", "", "archive", "html", text("a letter"))
	row(5, "A letter to read", "mailto:reader-forwarded-email/2", "", "new", "html", "<p>Short.</p>")
	row(6, "The harbour", "private://read/6", "['books']", "new", "epub", book("Harbour"))
	row(7, "The harbour twice", "private://read/7", "", "later", "epub", book("Harbour"))
	row(8, "The lighthouse", "private://read/8", "", "archive", "epub", book("Lighthouse"))
	row(9, "Broken", "private://read/9", "", "new", "pdf", "%PDF-1.4 no")
	row(10, "Broken but on the web", "https://coast.example/chart.pdf", "", "new", "pdf", "%PDF-1.4 nor this")
	row(11, "Without its file", "private://read/11", "", "new", "", "")
	row(12, "Passing by", "https://coast.example/passing", "", "feed", "html", text("a feed"))
	row(13, "Both", "https://coast.example/pier", "", "new", "", "")
	row(14, "The tide", "https://coast.example/tide.epub", "", "archive", "epub", book("Tide"))
	row(15, "The tide without its file", "https://coast.example/tide.epub", "", "new", "", "")
	zipped := packed(t, files...)

	b.must(400, "POST", importPath, zipped)
	if _, out := b.call("POST", importPath+"/preview", zipped); out["error"].(map[string]any)["code"] != "reader_list" {
		t.Errorf("the zip alone: %v", out)
	}
	send := func(path string, files ...string) map[string]any {
		t.Helper()
		body, kind := form(t, files...)
		b.kind = kind
		defer func() { b.kind = "" }()
		return b.must(200, "POST", path, body)
	}
	is := func(what string, got map[string]any, found, added, skipped, withText, later float64) {
		t.Helper()
		if got["found"] != found || got["added"] != added || got["skipped"] != skipped || got["feed"] != 1.0 || got["withText"] != withText || got["later"] != later {
			t.Errorf("%s: %v", what, got)
		}
	}
	later := func() map[string]map[string]any {
		t.Helper()
		all := map[string]map[string]any{}
		for _, it := range b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any) {
			it := it.(map[string]any)
			all[it["title"].(string)] = b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", it["id"]), nil)["item"].(map[string]any)
		}
		return all
	}
	memory := func() map[string]map[string]any {
		t.Helper()
		all := map[string]map[string]any{}
		for _, k := range b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any) {
			k := k.(map[string]any)
			all[k["title"].(string)] = b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", k["id"]), nil)["kept"].(map[string]any)
		}
		return all
	}

	// A preview does not open the files, so it cannot know the broken one.
	is("preview", send(importPath+"/preview", rows, zipped), 13, 9, 1, 11, 9)
	if len(later()) != 0 || len(memory()) != 0 {
		t.Fatal("a preview brought something in")
	}
	is("import", send(importPath, zipped, rows), 12, 8, 2, 10, 8)
	l, m := later(), memory()
	if len(l) != 4 || len(m) != 4 {
		t.Fatalf("later %d %v\nmemory %d %v", len(l), l, len(m), m)
	}
	boats := l["The boats"]
	if !strings.Contains(boats["content"].(string), "a boat says") || strings.Contains(boats["content"].(string), "alert") ||
		fmt.Sprint(boats["labels"]) != "[sea work]" || !strings.HasPrefix(boats["published"].(string), "2024-05-06") {
		t.Errorf("boats %v", boats)
	}
	if h := l["The harbour"]; h["file"] != "application/epub+zip" || !strings.Contains(h["content"].(string), "tide turns") || fmt.Sprint(h["labels"]) != "[books]" {
		t.Errorf("harbour %v", h)
	}
	if n := l["A letter to read"]; n["url"] != "" || !strings.Contains(n["content"].(string), "Short.") {
		t.Errorf("letter %v", n)
	}
	if c := l["Broken but on the web"]; c["url"] != "https://coast.example/chart.pdf" || c["file"] != nil {
		t.Errorf("chart %v", c)
	}
	if k := m["The pier"]; !strings.Contains(k["content"].(string), "the pier says") || k["category"] != "Readwise/sea" || !strings.HasPrefix(k["keptAt"].(string), "2024-05-06") {
		t.Errorf("pier %v", k)
	}
	if k := m["The lighthouse"]; k == nil || !strings.Contains(k["content"].(string), "tide turns") {
		t.Errorf("lighthouse %v", k)
	}
	if k := m["A letter"]; k == nil || !strings.Contains(k["content"].(string), "a letter says") {
		t.Errorf("a letter %v", k)
	}

	// What the person did since stays: read, and off the list.
	at := func(it map[string]any) string { return fmt.Sprintf("/api/v1/items/%v", it["id"]) }
	b.must(204, "PATCH", at(boats), map[string]any{"later": ""})
	b.must(204, "PATCH", at(l["The harbour"]), map[string]any{"read": true})
	is("preview again", send(importPath+"/preview", rows, zipped), 13, 1, 1, 11, 9)
	is("again", send(importPath, rows, zipped), 12, 0, 2, 10, 8)
	is("the list alone", b.must(200, "POST", importPath, rows), 7, 0, 7, 0, 5)
	if again := later(); again["The boats"] != nil || len(memory()) != 4 {
		t.Errorf("again: %v", again)
	}

	// One file or two, and nothing else.
	for _, files := range [][]string{{}, {rows, zipped, rows}, {rows, rows}, {zipped, zipped}, {"no", zipped}} {
		body, kind := form(t, files...)
		b.kind = kind
		b.must(400, "POST", importPath, body)
	}
	b.kind = "multipart/form-data"
	b.must(400, "POST", importPath, "x")
}

// The list first and the zip later give the texts then, to the same things.
func TestImportLibraryListFirst(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := signedUp(t, s)
	rows := "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\n" +
		"The pier,https://coast.example/pier," + libraryID(1) + ",,2024-05-06 07:08:09+00:00,0,archive,True\n" +
		"The boats,https://coast.example/boats," + libraryID(2) + ",,2024-05-06 07:08:09+00:00,0,new,True\n"
	zipped := packed(t, "Library/a ("+libraryID(1)+").html", "<p>"+strings.Repeat("What the pier says. ", 20)+"</p>",
		"Library/b ("+libraryID(2)+").html", "<p>"+strings.Repeat("What a boat says. ", 20)+"</p>")
	if got := b.must(200, "POST", importPath, rows); got["added"] != 2.0 {
		t.Fatalf("%v", got)
	}
	body, kind := form(t, rows, zipped)
	b.kind = kind
	if got := b.must(200, "POST", importPath, body); got["added"] != 0.0 || got["waiting"] != 0.0 {
		t.Fatalf("%v", got)
	}
	b.kind = ""
	it := b.must(200, "GET", "/api/v1/items?show=later", nil)["items"].([]any)[0].(map[string]any)
	if one := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", it["id"]), nil)["item"].(map[string]any); !strings.Contains(one["content"].(string), "a boat says") {
		t.Errorf("%v", one)
	}
	k := b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any)[0].(map[string]any)
	if one := b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", k["id"]), nil)["kept"].(map[string]any); !strings.Contains(one["content"].(string), "the pier says") {
		t.Errorf("%v", one)
	}
}
