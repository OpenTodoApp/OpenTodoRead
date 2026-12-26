// Package readlater reads the files other apps give a person: from Pocket and Omnivore the links they saved, with the
// titles, tags, days, highlights and, from Omnivore, the texts; from a Kindle and Readwise what they highlighted, and from
// Readwise Reader a whole library. The file is anyone's: what it holds is data, and how much of it is read is limited.
package readlater

import (
	"archive/zip"
	"bytes"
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

// ErrUnknown says that the file is of none of these apps; ErrTooMany that it holds more than MaxLinks or MaxQuotes;
// ErrNoList that it is the zip of a Reader library, which says nothing of what is in it without the CSV given with it.
var (
	ErrUnknown = errors.New("not a file of an app known here")
	ErrTooMany = errors.New("too many links or highlights")
	ErrNoList  = errors.New("the files of a Reader library without its list")
)

// MaxLinks is the most links read of one file.
const MaxLinks = 50_000

const zipStart = "PK\x03\x04"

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
	// ID is what Reader calls it, and Unread that it was still to read there: of a Reader library only.
	ID     string
	Unread bool
	page   *zip.File // its text
	file   *zip.File // or the PDF or EPUB it is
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
	Books []Book
	// Feed is how many lines of a Reader library only passed through its feeds: they are not in Links.
	Feed int
	left int64 // how much may still be unpacked
}

// Open reads a file: the zip Pocket or Omnivore gave, one of the CSV files in Pocket's, those of Readwise, or the
// "My Clippings.txt" of a Kindle.
func Open(r io.ReaderAt, size int64) (*File, error) {
	start := make([]byte, 4)
	if n, err := r.ReadAt(start, 0); n < len(start) {
		if errors.Is(err, io.EOF) {
			err = ErrUnknown
		}
		return nil, err
	}
	f := &File{left: maxLists}
	if string(start) != zipStart {
		start = make([]byte, 64<<10)
		n, err := r.ReadAt(start, 0)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if isClippings(start[:n]) {
			return f, f.clippings(io.NewSectionReader(r, 0, size))
		}
		for _, read := range []func(io.Reader) error{f.pocketList, f.highlightList, f.readerList} {
			if err = read(io.NewSectionReader(r, 0, size)); !errors.Is(err, ErrUnknown) {
				return f, err
			}
		}
		return nil, err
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

// OpenLibrary reads the two files Reader gives of a whole library, in any order: the CSV that lists it and the zip with the
// texts, PDFs and EPUBs.
func OpenLibrary(a, b *io.SectionReader) (*File, error) {
	list, files := a, b
	start := make([]byte, 4)
	if _, _ = a.ReadAt(start, 0); string(start) == zipStart {
		list, files = b, a
	}
	z, err := zip.NewReader(files, files.Size())
	if err != nil {
		return nil, ErrUnknown
	}
	f := &File{left: maxPages}
	if err := f.readerList(io.NewSectionReader(list, 0, list.Size())); err != nil {
		return nil, err
	}
	at := map[string]*zip.File{}
	for _, e := range z.File {
		if id := readerID(e.Name); id != "" {
			at[id] = e
		}
	}
	for i := range f.Links {
		l := &f.Links[i]
		switch e := at[l.ID]; {
		case e == nil:
		case strings.HasSuffix(e.Name, ".html"):
			l.page = e
		default:
			l.file = e
		}
	}
	return f, nil
}

// readerAdded are the parameters Reader adds to the addresses it saves: without them they are those of the pages.
var readerAdded = regexp.MustCompile(`([?&])(?:(?:rw_|__readwise)[^&#]*&?)+`)

// readerAddress is an address of a Reader library as the page has it.
func readerAddress(address string) string {
	return strings.TrimRight(readerAdded.ReplaceAllString(address, "$1"), "?&")
}

var readerName = regexp.MustCompile(`\(([0-9a-z]{26})\)\.(?:html|pdf|epub)$`)

// readerID is the ID in the name Reader gives a file, "A title (01h…).html"; empty when it is not such a name.
func readerID(name string) string {
	if m := readerName.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return ""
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

// HasFile says whether a link is a PDF or an EPUB that is in the file; Original gives it, of at most so many bytes.
func (l *Link) HasFile() bool { return l.file != nil }

// Original is described at HasFile.
func (f *File) Original(l *Link, most int64) (name string, file []byte, err error) {
	file, err = f.read(l.file, most)
	return path.Base(l.file.Name), file, err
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
	reader := false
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
		case readerID(name) != "":
			reader = true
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
	if errors.Is(err, ErrUnknown) && reader {
		return ErrNoList
	} else if err != nil {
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
	err := csvRows(r, func(has func(string) bool) bool { return has("url") && has("time_added") },
		func(field func(...string) string) error {
			l := Link{URL: field("url"), Title: field("title"), Tags: tags(strings.Split(field("tags"), "|"))}
			if s, err := strconv.ParseInt(field("time_added"), 10, 64); err == nil && s > 0 {
				l.Saved = time.Unix(s, 0)
			}
			if l.URL == "" {
				return nil
			}
			return f.add(l)
		})
	if err == nil {
		f.From = Pocket
	}
	return err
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
