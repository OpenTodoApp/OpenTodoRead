// Package document reads the files a person brings to read later: books (EPUB), PDF, Markdown, text and web pages. What
// it gives is the file's own text as HTML, not yet safe: the caller cleans it as it does anything fetched.
package document

import (
	"bytes"
	"errors"
	"html"
	"io"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	markup "github.com/yuin/goldmark/renderer/html"
	"golang.org/x/net/html/charset"
)

// The types of the files read, as the original is given back.
const (
	EPUB     = "application/epub+zip"
	PDF      = "application/pdf"
	Markdown = "text/markdown"
	Text     = "text/plain"
	HTML     = "text/html"
	DOCX     = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
)

// Pictures reports whether a file of this type has pictures of its own to show: a book, a Word document, or one picture.
func Pictures(kind string) bool { return kind == EPUB || kind == DOCX || IsPicture(kind) }

// IsPicture says whether a type is a picture's.
func IsPicture(kind string) bool { return strings.HasPrefix(kind, "image/") }

var (
	// ErrUnknown says that a file is of no kind read here.
	ErrUnknown = errors.New("document: not a kind of file that is read")
	// ErrLocked says that a file has a password or a lock of its shop.
	ErrLocked = errors.New("document: locked")
	// ErrBroken says that a file is of a kind read here, and cannot be.
	ErrBroken = errors.New("document: cannot be read")
)

// Document is what a file holds.
type Document struct {
	Type          string
	Title, Author string
	// Parts are its chapters, or all of it, in order.
	Parts []Part
	// Chapters is the contents a book gives of itself, when it does.
	Chapters []Chapter
}

// Part is a piece of a document as HTML. Name is that of its file inside the document, which its addresses are relative
// to; Aside says that the document has it out of its order, as notes may be, to be read from a link.
type Part struct {
	Name, HTML string
	Aside      bool
}

// Kind is the type of a file by how it begins and, for text, which has no beginning of its own, by its name; empty when
// it is none of those read here.
func Kind(name string, start []byte) string {
	switch {
	case bytes.HasPrefix(start, []byte("%PDF-")) || bytes.Contains(start[:min(len(start), 1024)], []byte("\n%PDF-")):
		return PDF
	case bytes.HasPrefix(start, []byte("PK\x03\x04")):
		if bytes.Contains(start[:min(len(start), 200)], []byte(EPUB)) || ext(name) == ".epub" {
			return EPUB
		}
		if ext(name) == ".docx" {
			return DOCX
		}
		return ""
	case bytes.HasPrefix(start, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case bytes.HasPrefix(start, []byte("\xff\xd8\xff")):
		return "image/jpeg"
	case bytes.HasPrefix(start, []byte("GIF8")):
		return "image/gif"
	case bytes.HasPrefix(start, []byte("RIFF")) && bytes.HasPrefix(start[min(len(start), 8):], []byte("WEBP")):
		return "image/webp"
	case bytes.IndexByte(start, 0) >= 0 && !bytes.HasPrefix(start, []byte{0xFF, 0xFE}) && !bytes.HasPrefix(start, []byte{0xFE, 0xFF}):
		return "" // not text
	}
	switch ext(name) {
	case ".md", ".markdown":
		return Markdown
	case ".txt", ".text":
		return Text
	case ".html", ".htm", ".xhtml":
		return HTML
	}
	return ""
}

func ext(name string) string { return strings.ToLower(path.Ext(name)) }

// Read reads a file of a type Kind gave.
func Read(kind string, f io.ReaderAt, size int64) (*Document, error) {
	var d *Document
	var err error
	switch kind {
	case EPUB:
		d, err = readEPUB(f, size)
	case PDF:
		d, err = readPDF(f, size)
	case Markdown, Text, HTML:
		d, err = readText(kind, io.NewSectionReader(f, 0, size))
	case DOCX:
		d, err = readDOCX(f, size)
	default:
		if !IsPicture(kind) {
			return nil, ErrUnknown
		}
		if size > mostImage {
			return nil, ErrBroken
		}
		d = &Document{Parts: []Part{{HTML: `<img src="/picture" alt="">`}}}
	}
	if err != nil {
		return nil, err
	}
	d.Type = kind
	return d, nil
}

// Name is the name of a file without its extension, as a title when the file has none.
func Name(file string) string {
	file = path.Base(strings.ReplaceAll(file, `\`, "/"))
	return strings.TrimSpace(strings.ReplaceAll(strings.TrimSuffix(file, path.Ext(file)), "_", " "))
}

var (
	// What is in Markdown is as much anyone's as a web page, and cleaned like one: HTML in it stays until then.
	markdown = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote), goldmark.WithRendererOptions(markup.WithUnsafe()))
	front    = regexp.MustCompile(`(?s)\A---[ \t]*\n(.*?)\n---[ \t]*(?:\n|\z)`)
	named    = regexp.MustCompile(`(?m)^(title|author):[ \t]*["']?(.*?)["']?[ \t]*$`)
	firstH1  = regexp.MustCompile(`(?s)\A\s*<h1[^>]*>(.*?)</h1>`)
	tag      = regexp.MustCompile(`<[^>]*>`)
	blank    = regexp.MustCompile(`\n[ \t]*\n\s*`)
)

func readText(kind string, r io.Reader) (*Document, error) {
	if kind != HTML { // a page says its own encoding, and is read by who knows pages
		var err error
		if r, err = charset.NewReader(r, "text/plain"); err != nil {
			return nil, ErrBroken
		}
	}
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	d := &Document{}
	body := strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r\n", "\n")
	switch kind {
	case Markdown:
		if m := front.FindStringSubmatch(body); m != nil {
			body = body[len(m[0]):]
			for _, n := range named.FindAllStringSubmatch(m[1], -1) {
				if n[1] == "title" {
					d.Title = n[2]
				} else {
					d.Author = n[2]
				}
			}
		}
		var out bytes.Buffer
		if err := markdown.Convert([]byte(body), &out); err != nil {
			return nil, ErrBroken
		}
		body = out.String()
		// The title is above the text already.
		if m := firstH1.FindStringSubmatch(body); m != nil {
			if t := strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(m[1], ""))); d.Title == "" || d.Title == t {
				d.Title, body = t, body[len(m[0]):]
			}
		}
	case Text:
		var out strings.Builder
		for _, p := range blank.Split(strings.TrimSpace(body), -1) {
			out.WriteString("<p>" + html.EscapeString(p) + "</p>\n")
		}
		body = out.String()
	}
	d.Parts = []Part{{HTML: body}}
	return d, nil
}
