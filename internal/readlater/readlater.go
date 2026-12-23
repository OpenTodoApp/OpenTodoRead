// Package readlater reads the file Pocket or Omnivore gave a person when they closed: the links they saved, with the
// titles, tags, days, highlights and, from Omnivore, the texts. The file is anyone's: what it holds is data, and how much
// of it is read is limited.
package readlater

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Where a file comes from, as a person calls it.
const (
	Pocket   = "Pocket"
	Omnivore = "Omnivore"
)

// ErrUnknown says that the file is neither Pocket's nor Omnivore's; ErrTooMany that it holds more than MaxLinks.
var (
	ErrUnknown = errors.New("not a file of Pocket or Omnivore")
	ErrTooMany = errors.New("too many links")
)

// MaxLinks is the most links read of one file.
const MaxLinks = 50_000

const (
	maxList  = 64 << 20 // one list of links, unpacked
	maxLists = 256 << 20
	maxPage  = 4 << 20 // one saved page
	maxPages = 2 << 30 // all of them
)

// Link is one thing saved.
type Link struct {
	URL, Title, Author string
	Saved, Published   time.Time // zero when the file does not say
	Tags               []string
	Quotes             []Quote
	// Note is what the person wrote on the whole.
	Note string
	page *zip.File
}

// Quote is a highlight, with the note beside it.
type Quote struct {
	Text string    `json:"text"`
	Note string    `json:"note,omitempty"`
	At   time.Time `json:"at,omitzero"`
}

// File is what a file holds.
type File struct {
	From  string
	Links []Link
	left  int64 // how much may still be unpacked
}

// Open reads a file: the zip either service gave, or one of the CSV files in Pocket's.
func Open(r io.ReaderAt, size int64) (*File, error) {
	start := make([]byte, 4)
	if n, err := r.ReadAt(start, 0); n < len(start) {
		if errors.Is(err, io.EOF) {
			err = ErrUnknown
		}
		return nil, err
	}
	f := &File{left: maxLists}
	if !bytes.Equal(start, []byte("PK\x03\x04")) {
		if err := f.pocketList(io.NewSectionReader(r, 0, size)); err != nil {
			return nil, err
		}
		return f, nil
	}
	z, err := zip.NewReader(r, size)
	if err != nil {
		return nil, ErrUnknown
	}
	if err := f.zip(z); err != nil {
		return nil, err
	}
	f.left = maxPages
	return f, nil
}

// HasPage says whether the file holds the text of a link; Page gives it, as HTML that nobody made safe yet. It is empty
// when it cannot be read or too much was read already.
func (l *Link) HasPage() bool { return l.page != nil }

// Page is described at HasPage.
func (f *File) Page(l *Link) string {
	if l.page == nil {
		return ""
	}
	raw, err := f.read(l.page, maxPage)
	if err != nil {
		return ""
	}
	return proxied.ReplaceAllString(string(raw), "$1")
}

// proxied is how Omnivore wrote the address of an image, through a server of its own that is gone.
var proxied = regexp.MustCompile(`https?://[a-z0-9.-]*omnivore-image-cache\.app/[^/"'\s]+/(https?://)`)

func (f *File) read(e *zip.File, most int64) ([]byte, error) {
	r, err := e.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Close() }()
	most = min(most, f.left)
	raw, err := io.ReadAll(io.LimitReader(r, most+1))
	f.left -= min(int64(len(raw)), f.left)
	if err == nil && int64(len(raw)) > most {
		err = ErrTooMany
	}
	return raw, err
}

func (f *File) zip(z *zip.Reader) error {
	pages, notes := map[string]*zip.File{}, map[string]*zip.File{}
	var lists, metadata, marks []*zip.File
	for _, e := range z.File {
		// People unpack and pack these files again, so a folder may be around it all.
		dir, name := path.Base(path.Dir(e.Name)), path.Base(e.Name)
		slug := strings.TrimSuffix(name, path.Ext(name))
		switch ext := strings.ToLower(path.Ext(name)); {
		case strings.HasPrefix(e.Name, "__MACOSX/") || strings.HasPrefix(name, "."):
		case dir == "content" && ext == ".html":
			pages[slug] = e
		case dir == "highlights" && ext == ".md":
			notes[slug] = e
		case dir == "annotations" && ext == ".json":
			marks = append(marks, e)
		case ext == ".json" && strings.HasPrefix(name, "metadata_"):
			metadata = append(metadata, e)
		case ext == ".csv":
			lists = append(lists, e)
		}
	}
	if len(metadata) > 0 {
		return f.omnivore(metadata, pages, notes)
	}
	err := ErrUnknown
	for _, e := range lists {
		raw, rerr := f.read(e, maxList)
		if rerr != nil {
			return rerr
		}
		switch lerr := f.pocketList(bytes.NewReader(raw)); {
		case lerr == nil:
			err = nil
		case !errors.Is(lerr, ErrUnknown): // another CSV put beside Pocket's is passed over
			return lerr
		}
	}
	if err != nil {
		return err
	}
	for _, e := range marks {
		raw, err := f.read(e, maxList)
		if err != nil {
			return err
		}
		f.pocketMarks(raw)
	}
	return nil
}

func (f *File) add(l Link) error {
	if len(f.Links) == MaxLinks {
		return ErrTooMany
	}
	f.Links = append(f.Links, l)
	return nil
}

// pocketList reads a CSV of Pocket: title, url, time_added, tags and status, found by their names, as some files have a
// column more.
func (f *File) pocketList(r io.Reader) error {
	in := bufio.NewReader(io.LimitReader(r, maxList))
	if bom, err := in.Peek(3); err == nil && string(bom) == "\ufeff" {
		_, _ = in.Discard(3)
	}
	c := csv.NewReader(in)
	c.FieldsPerRecord, c.LazyQuotes, c.ReuseRecord = -1, true, true
	head, err := c.Read()
	if err != nil {
		return ErrUnknown
	}
	at := map[string]int{}
	for i, name := range head {
		at[strings.ToLower(strings.TrimSpace(name))] = i
	}
	if _, ok := at["url"]; !ok {
		return ErrUnknown
	}
	if _, ok := at["time_added"]; !ok {
		return ErrUnknown
	}
	f.From = Pocket
	for {
		row, err := c.Read()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			var bad *csv.ParseError
			if errors.As(err, &bad) {
				continue // one line that cannot be read does not lose the others
			}
			return err
		}
		field := func(name string) string {
			if i, ok := at[name]; ok && i < len(row) {
				return strings.TrimSpace(row[i])
			}
			return ""
		}
		l := Link{URL: field("url"), Title: field("title"), Tags: tags(strings.Split(field("tags"), "|"))}
		if s, err := strconv.ParseInt(field("time_added"), 10, 64); err == nil && s > 0 {
			l.Saved = time.Unix(s, 0)
		}
		if l.URL == "" {
			continue
		}
		if err := f.add(l); err != nil {
			return err
		}
	}
}

// pocketMarks reads Pocket's highlights, which are in files of their own.
func (f *File) pocketMarks(raw []byte) {
	var all []struct {
		URL, Title string
		Highlights []struct {
			Quote     string
			CreatedAt int64 `json:"created_at"`
		}
	}
	if json.Unmarshal(raw, &all) != nil {
		return // the links are worth having without them
	}
	at := make(map[string]int, len(f.Links))
	for i, l := range f.Links {
		at[l.URL] = i
	}
	for _, a := range all {
		i, ok := at[a.URL]
		if !ok {
			if a.URL == "" || f.add(Link{URL: a.URL, Title: a.Title}) != nil {
				continue
			}
			i = len(f.Links) - 1
			at[a.URL] = i
		}
		for _, h := range a.Highlights {
			q := Quote{Text: h.Quote}
			if h.CreatedAt > 0 {
				q.At = time.Unix(h.CreatedAt, 0)
			}
			f.Links[i].Quotes = append(f.Links[i].Quotes, q)
		}
	}
}

func (f *File) omnivore(metadata []*zip.File, pages, notes map[string]*zip.File) error {
	f.From = Omnivore
	for _, e := range metadata {
		raw, err := f.read(e, maxList)
		if err != nil {
			return err
		}
		var all []struct {
			Slug, Title, Author, URL string
			Labels                   []string
			SavedAt, PublishedAt     string
		}
		if json.Unmarshal(raw, &all) != nil {
			return ErrUnknown
		}
		for _, a := range all {
			l := Link{URL: a.URL, Title: a.Title, Author: a.Author, Tags: tags(a.Labels), Saved: when(a.SavedAt),
				Published: when(a.PublishedAt), page: pages[a.Slug]}
			if e := notes[a.Slug]; e != nil {
				raw, err := f.read(e, maxPage)
				if err != nil {
					return err
				}
				l.Quotes, l.Note = highlights(string(raw))
			}
			if l.URL == "" {
				continue
			}
			if err := f.add(l); err != nil {
				return err
			}
		}
	}
	return nil
}

func when(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

var (
	image = regexp.MustCompile(`!\[[^\]]*\]\([^)\s]*\)`)
	link  = regexp.MustCompile(`\[([^\]]*)\]\([^)\s]*\)`)
)

// highlights reads the Markdown Omnivore wrote of an article's highlights: a quote each, its paragraphs beginning with
// ">", then its labels and its note in paragraphs of their own. What comes before any quote is a note on the whole.
func highlights(md string) (all []Quote, note string) {
	join := func(a, b string) string { return strings.TrimSpace(a + "\n\n" + b) }
	for _, block := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n\n") {
		block = strings.TrimSpace(block)
		switch {
		case block == "":
		case strings.HasPrefix(block, ">"):
			var lines []string
			for _, l := range strings.Split(block, "\n") {
				lines = append(lines, strings.TrimSpace(strings.TrimPrefix(l, ">")))
			}
			text := link.ReplaceAllString(image.ReplaceAllString(strings.Join(lines, " "), ""), "$1")
			all = append(all, Quote{Text: strings.TrimSpace(text)})
		case len(all) == 0:
			note = join(note, block)
		default:
			q := &all[len(all)-1]
			q.Note = join(q.Note, block)
		}
	}
	return all, note
}

func tags(in []string) []string {
	var out []string
	for _, t := range in {
		if t = strings.Join(strings.Fields(t), " "); t != "" && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}
