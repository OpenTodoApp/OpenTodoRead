package document

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html/charset"
)

const (
	// mostText bounds the chapters of a book together once unpacked: the longest novels are 10 MB.
	mostText = 16 << 20
	// mostParts bounds how many files its text is in.
	mostParts = 5000
	// mostImage bounds one picture of a book.
	mostImage = 10 << 20
)

type container struct {
	Roots []struct {
		Path string `xml:"full-path,attr"`
	} `xml:"rootfiles>rootfile"`
}

type packaged struct {
	Titles  []string `xml:"metadata>title"`
	Authors []string `xml:"metadata>creator"`
	Metas   []struct {
		Name    string `xml:"name,attr"`
		Content string `xml:"content,attr"`
	} `xml:"metadata>meta"`
	Files []struct {
		ID         string `xml:"id,attr"`
		Href       string `xml:"href,attr"`
		Type       string `xml:"media-type,attr"`
		Properties string `xml:"properties,attr"`
	} `xml:"manifest>item"`
	Order []struct {
		ID     string `xml:"idref,attr"`
		Linear string `xml:"linear,attr"`
	} `xml:"spine>itemref"`
}

type encryption struct {
	Data []struct {
		Method struct {
			Algorithm string `xml:"Algorithm,attr"`
		} `xml:"EncryptionMethod"`
	} `xml:"EncryptedData"`
}

func readEPUB(f io.ReaderAt, size int64) (*Document, error) {
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, ErrBroken
	}
	var enc encryption
	if err := readXML(z, "META-INF/encryption.xml", &enc); err == nil {
		for _, d := range enc.Data {
			// Fonts are often scrambled, in one of two ways; anything else is the lock of a shop.
			if a := d.Method.Algorithm; a != "http://www.idpf.org/2008/embedding" && a != "http://ns.adobe.com/pdf/enc#RC" {
				return nil, ErrLocked
			}
		}
	}
	var c container
	if err := readXML(z, "META-INF/container.xml", &c); err != nil || len(c.Roots) == 0 {
		return nil, ErrBroken
	}
	var p packaged
	if err := readXML(z, c.Roots[0].Path, &p); err != nil {
		return nil, ErrBroken
	}
	dir := path.Dir(c.Roots[0].Path)
	type file struct{ name, kind string }
	files, cover := map[string]file{}, ""
	nav, older := "", "" // the files with its list of chapters
	coverID := ""
	for _, m := range p.Metas {
		if m.Name == "cover" {
			coverID = m.Content
		}
	}
	for _, m := range p.Files {
		name := inside(dir, m.Href)
		files[m.ID] = file{name, m.Type}
		if strings.HasPrefix(m.Type, "image/") && (strings.Contains(m.Properties, "cover-image") || m.ID == coverID) {
			cover = name
		}
		if slices.Contains(strings.Fields(m.Properties), "nav") {
			nav = name
		} else if m.Type == "application/x-dtbncx+xml" {
			older = name
		}
	}
	d := &Document{Author: strings.Join(trimmed(p.Authors), ", ")}
	if t := trimmed(p.Titles); len(t) > 0 {
		d.Title = t[0]
	}
	left := int64(mostText)
	for _, o := range p.Order {
		m, ok := files[o.ID]
		if !ok || (m.kind != "application/xhtml+xml" && m.kind != "text/html") {
			continue
		}
		if len(d.Parts) == mostParts {
			return nil, ErrBroken
		}
		page, err := unpack(z, m.name, left)
		if errors.Is(err, fs.ErrNotExist) { // a book with a chapter missing is still a book
			continue
		} else if err != nil {
			return nil, ErrBroken
		}
		left -= int64(len(page))
		if !utf8.Valid(page) {
			if r, err := charset.NewReader(strings.NewReader(string(page)), "text/html"); err == nil {
				page, _ = io.ReadAll(r)
			}
		}
		d.Parts = append(d.Parts, Part{Name: m.name, HTML: bodyOf(string(page)), Aside: o.Linear == "no"})
	}
	first := slices.IndexFunc(d.Parts, func(p Part) bool { return !p.Aside })
	if first < 0 {
		return nil, ErrBroken
	}
	d.Chapters = chaptersOf(z, nav, older)
	// The cover is often drawn by a page that shows nothing once cleaned: it is put first by itself.
	if cover != "" && !strings.Contains(d.Parts[first].HTML, "<img") {
		d.Parts = append([]Part{{HTML: `<img src="/` + (&url.URL{Path: cover}).EscapedPath() + `" alt="">`}}, d.Parts...)
	}
	return d, nil
}

var (
	// alone is an element closed as it opens, which XHTML has and HTML takes as one that never closes.
	alone = regexp.MustCompile(`<([a-zA-Z][\w:-]*)((?:\s+[\w:-]+\s*=\s*(?:"[^"]*"|'[^']*'))*\s*)/>`)
	void  = map[string]bool{"br": true, "hr": true, "img": true, "col": true, "wbr": true, "area": true, "source": true, "input": true,
		"meta": true, "link": true, "base": true, "embed": true, "track": true}
	opens  = regexp.MustCompile(`(?i)<body(\s[^>]*)?>`)
	bodyID = regexp.MustCompile(`(?i)\sid\s*=\s*("[^"]*"|'[^']*')`)
)

// bodyOf is what a page of a book shows, as HTML. A link may go to the body itself, whose id is then an anchor in it.
func bodyOf(page string) string {
	page = alone.ReplaceAllStringFunc(page, func(tag string) string {
		m := alone.FindStringSubmatch(tag)
		if void[strings.ToLower(m[1])] {
			return tag
		}
		return "<" + m[1] + m[2] + "></" + m[1] + ">"
	})
	if at := opens.FindStringIndex(page); at != nil {
		id := ""
		if m := bodyID.FindStringSubmatch(page[at[0]:at[1]]); m != nil {
			id = "<a id=" + m[1] + "></a>"
		}
		page = id + page[at[1]:]
	}
	if end := strings.LastIndex(strings.ToLower(page), "</body>"); end >= 0 && end <= len(page) {
		page = page[:end]
	}
	return page
}

// Image reads a picture from inside a file of this type, or the picture that it is.
func Image(kind string, f io.ReaderAt, size int64, name string) ([]byte, error) {
	if IsPicture(kind) {
		return io.ReadAll(io.NewSectionReader(f, 0, min(size, mostImage)))
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, ErrBroken
	}
	return unpack(z, name, mostImage)
}

func readXML(z *zip.Reader, name string, into any) error {
	raw, err := unpack(z, name, 10<<20)
	if err != nil {
		return err
	}
	x := xml.NewDecoder(strings.NewReader(string(raw)))
	x.CharsetReader, x.Strict = charset.NewReaderLabel, false
	return x.Decode(into)
}

// unpack reads a file of the archive, of at most most bytes whatever the archive says of it.
func unpack(z *zip.Reader, name string, most int64) ([]byte, error) {
	f, err := z.Open(name)
	if err != nil {
		return nil, fs.ErrNotExist
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(io.LimitReader(f, most+1))
	if err == nil && int64(len(raw)) > most {
		err = ErrBroken
	}
	return raw, err
}

// inside is the name in the archive of what href names from dir.
func inside(dir, href string) string {
	if u, err := url.Parse(href); err == nil {
		href = u.Path
	}
	return strings.TrimPrefix(path.Join("/", dir, href), "/")
}

func trimmed(all []string) []string {
	var out []string
	for _, s := range all {
		if s = strings.Join(strings.Fields(s), " "); s != "" {
			out = append(out, s)
		}
	}
	return out
}
