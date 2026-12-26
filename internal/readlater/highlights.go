package readlater

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Where highlights come from, as a person calls it.
const (
	Kindle   = "Kindle"
	Readwise = "Readwise"
)

// MaxQuotes is the most highlights read of one file.
const MaxQuotes = 100_000

// Book is what a person highlighted in one thing that has no address: a book, or an article whose file does not say it.
type Book struct {
	Title, Author string
	Quotes        []Quote
	// Note is what they wrote on the whole, or beside words that are not in the file.
	Note string
}

// books gathers highlights by what they are in, in the order it is first met.
type books struct {
	all []Book
	at  map[string]int
}

func (b *books) of(title, author string) *Book {
	title, author = strings.Join(strings.Fields(title), " "), strings.Join(strings.Fields(author), " ")
	key := strings.ToLower(title + "\n" + author)
	i, ok := b.at[key]
	if !ok {
		if b.at == nil {
			b.at = map[string]int{}
		}
		i = len(b.all)
		b.at[key] = i
		b.all = append(b.all, Book{Title: title, Author: author})
	}
	return &b.all[i]
}

const clippingEnd = "=========="

// isClippings says that a file is a Kindle's "My Clippings.txt", by its first entry.
func isClippings(start []byte) bool {
	return bytes.Contains(start, []byte("\n"+clippingEnd))
}

// clipping is a highlight of a Kindle and where it is in its book.
type clipping struct {
	first, last int // -1 when it does not say
	quote       int // its place in the book's Quotes
}

// clippings reads the file a Kindle keeps: for each highlight or note the title with the author, a line on where and
// when, an empty line, and the words. The device writes it in its own language and never changes what it wrote, so a
// highlight made longer is there twice: only the last is taken.
func (f *File) clippings(r io.Reader) error {
	raw, err := io.ReadAll(io.LimitReader(r, maxList))
	if err != nil {
		return err
	}
	f.From = Kindle
	var in books
	known := map[string][]clipping{}
	n := 0
	for _, entry := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), clippingEnd) {
		entry = strings.TrimSpace(strings.ReplaceAll(entry, "\ufeff", ""))
		head, rest, ok := strings.Cut(entry, "\n")
		if !ok {
			continue
		}
		about, words, _ := strings.Cut(rest, "\n")
		words = strings.TrimSpace(words)
		// A bookmark has no words; past what a publisher lets be copied the device writes a notice between < and >.
		if words == "" || !utf8.ValidString(words) || (strings.HasPrefix(words, "<") && strings.HasSuffix(words, ">")) {
			continue
		}
		if n++; n > MaxQuotes {
			return ErrTooMany
		}
		title, author := titleOf(head)
		b := in.of(title, author)
		key := title + "\n" + author
		note, first, last, at := clippingAbout(about)
		over := -1 // the last highlight at the same place
		for i, c := range known[key] {
			if first >= 0 && c.first <= last && first <= c.last {
				over = i
			}
		}
		if note {
			if over >= 0 {
				b.Quotes[known[key][over].quote].Note = words
			} else {
				b.Note = strings.TrimSpace(b.Note + "\n\n" + words)
			}
			continue
		}
		if over >= 0 {
			q := &b.Quotes[known[key][over].quote]
			if strings.Contains(words, q.Text) || strings.Contains(q.Text, words) {
				q.Text, q.At = words, at
				known[key][over].first, known[key][over].last = first, last
				continue
			}
		}
		known[key] = append(known[key], clipping{first, last, len(b.Quotes)})
		b.Quotes = append(b.Quotes, Quote{Text: words, At: at})
	}
	f.Books = in.all
	if len(f.Books) == 0 {
		return ErrUnknown
	}
	return nil
}

// titleOf takes apart "The Leopard (Giuseppe Tomasi di Lampedusa)".
func titleOf(line string) (title, author string) {
	line = strings.TrimSpace(line)
	if i := strings.LastIndex(line, " ("); i > 0 && strings.HasSuffix(line, ")") {
		return line[:i], line[i+2 : len(line)-1]
	}
	return line, ""
}

var (
	span  = regexp.MustCompile(`(\d+)(?:-(\d+))?`)
	clock = regexp.MustCompile(`(\d{1,2})[:.](\d{2})(?:[:.](\d{2}))?\s*([AaPp]\.?\s?[Mm]\b)?`)
	digit = regexp.MustCompile(`\d+`)
	// noteWords are how a Kindle calls a note in the languages it speaks; anything else with words is a highlight.
	noteWords = []string{"note", "nota", "notiz", "notitie", "заметка", "笔记", "筆記", "メモ"}
)

// clippingAbout reads "- Your Highlight on page 12 | Location 170-172 | Added on Sunday, May 1, 2016 10:00:00 PM".
func clippingAbout(line string) (note bool, first, last int, at time.Time) {
	first, last = -1, -1
	parts := strings.Split(line, "|")
	kind := strings.ToLower(parts[0])
	for _, w := range noteWords {
		note = note || strings.Contains(kind, w)
	}
	if len(parts) < 2 {
		return note, first, last, at
	}
	for _, p := range parts[:len(parts)-1] { // the last of them is the finest: a location, not a page
		m := span.FindStringSubmatch(p)
		if m == nil {
			continue
		}
		a, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		b := a
		if m[2] != "" {
			end := m[2]
			if len(end) < len(m[1]) { // older devices write 1234-45 for 1234-1245
				end = m[1][:len(m[1])-len(end)] + end
			}
			if b, err = strconv.Atoi(end); err != nil || b < a {
				b = a
			}
		}
		first, last = a, b
	}
	return note, first, last, dayOf(parts[len(parts)-1])
}

// months are how the names of the months begin in English, Italian, German, French, Spanish, Portuguese and Dutch.
var months = map[string]time.Month{"jan": 1, "gen": 1, "ene": 1, "feb": 2, "fév": 2, "fev": 2, "mar": 3, "mär": 3, "maa": 3,
	"abr": 4, "apr": 4, "avr": 4, "mag": 5, "may": 5, "mai": 5, "mei": 5, "giu": 6, "jun": 6, "lug": 7, "jul": 7, "ago": 8,
	"aug": 8, "aoû": 8, "set": 9, "sep": 9, "ott": 10, "okt": 10, "oct": 10, "out": 10, "nov": 11, "dic": 12, "dec": 12,
	"dez": 12, "déc": 12}

// dayOf reads a day written out in one of those languages, with its time; zero when it cannot. The device does not say its
// time zone.
func dayOf(s string) time.Time {
	hour, minute, second := 0, 0, 0
	if m := clock.FindStringSubmatchIndex(s); m != nil {
		part := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return s[m[2*i]:m[2*i+1]]
		}
		hour, _ = strconv.Atoi(part(1))
		minute, _ = strconv.Atoi(part(2))
		second, _ = strconv.Atoi(part(3))
		if half := strings.ToLower(part(4)); half != "" {
			hour %= 12
			if half[0] == 'p' {
				hour += 12
			}
		}
		s = s[:m[0]] + " " + s[m[1]:]
	}
	var month time.Month
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return strings.ContainsRune(" ,.\u00a0", r) }) {
		if r := []rune(w); len(r) >= 3 { // the weekday, which may begin the same, comes first
			if m, ok := months[string(r[:3])]; ok {
				month = m
			}
		}
	}
	day, year := 0, 0
	for _, d := range digit.FindAllString(s, -1) {
		n, _ := strconv.Atoi(d)
		switch {
		case len(d) == 4:
			year = n
		case len(d) <= 2 && day == 0:
			day = n
		}
	}
	if month == 0 || day < 1 || day > 31 || year < 2007 || hour > 23 || minute > 59 || second > 59 { // the first Kindle is of 2007
		return time.Time{}
	}
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC)
}

// csvRows reads a CSV by the names of its columns, in small letters. A line that cannot be read does not lose the others.
func csvRows(r io.Reader, good func(has func(string) bool) bool, row func(field func(...string) string) error) error {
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
	if !good(func(name string) bool { _, ok := at[name]; return ok }) {
		return ErrUnknown
	}
	for {
		line, err := c.Read()
		if errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			var bad *csv.ParseError
			if errors.As(err, &bad) {
				continue
			}
			return err
		}
		// The first of the names that has something.
		err = row(func(names ...string) string {
			for _, name := range names {
				if i, ok := at[name]; ok && i < len(line) {
					if v := strings.TrimSpace(line[i]); v != "" {
						return v
					}
				}
			}
			return ""
		})
		if err != nil {
			return err
		}
	}
}

// highlightList reads a CSV with a highlight on each line: the one Readwise gives, or any in the shape it takes in
// (Highlight, Title, Author, URL, Note, Date). What has an address is a link, and the others are books.
func (f *File) highlightList(r io.Reader) error {
	var in books
	links, n := map[string]int{}, 0
	err := csvRows(r, func(has func(string) bool) bool { return has("highlight") && (has("book title") || has("title")) },
		func(field func(...string) string) error {
			q := Quote{Text: field("highlight"), Note: field("note"), At: someDay(field("highlighted at", "date"))}
			title, author, address := field("book title", "title"), field("book author", "author"), field("url", "source url")
			if q.Text == "" || title+address == "" {
				return nil
			}
			if n++; n > MaxQuotes {
				return ErrTooMany
			}
			// Its tags stay with it, as words the search finds.
			if t := tagList(field("tags")); len(t) > 0 {
				q.Note = strings.TrimSpace(q.Note + "\n#" + strings.Join(t, " #"))
			}
			if address == "" {
				b := in.of(title, author)
				b.Quotes = append(b.Quotes, q)
				return nil
			}
			i, ok := links[address]
			if !ok {
				if err := f.add(Link{URL: address, Title: title, Author: author, Saved: q.At, Tags: tagList(field("document tags"))}); err != nil {
					return err
				}
				i = len(f.Links) - 1
				links[address] = i
			}
			f.Links[i].Quotes = append(f.Links[i].Quotes, q)
			return nil
		})
	if err != nil {
		return err
	}
	f.From, f.Books = Readwise, in.all
	return nil
}

// readerList reads the CSV Readwise Reader gives of a library: the links, with their tags and the day they were saved.
// It lists every article of its feeds too, which nobody saved: those are only counted.
func (f *File) readerList(r io.Reader) error {
	err := csvRows(r, func(has func(string) bool) bool { return has("url") && has("saved date") },
		func(field func(...string) string) error {
			if field("url") == "" {
				return nil
			}
			l := Link{URL: readerAddress(field("url")), Title: field("title"), ID: field("id"), Saved: someDay(field("saved date")), Tags: tagList(field("document tags"))}
			switch strings.ToLower(field("location")) {
			case "feed":
				f.Feed++
				return nil
			case "new", "later", "shortlist":
				l.Unread = true
			}
			return f.add(l)
		})
	if err == nil {
		f.From = Readwise
	}
	return err
}

// tagList reads tags written "a, b" or "['a', 'b']".
func tagList(s string) []string {
	var all []string
	for _, t := range strings.Split(strings.Trim(s, "[]"), ",") {
		all = append(all, strings.Trim(t, ` '"`))
	}
	return tags(all)
}

// someDay reads a day as programs write it; zero when it cannot.
func someDay(s string) time.Time {
	for _, shape := range []string{time.RFC3339, "2006-01-02 15:04:05Z07:00", "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", time.DateOnly} {
		if t, err := time.Parse(shape, s); err == nil {
			return t
		}
	}
	return time.Time{}
}
