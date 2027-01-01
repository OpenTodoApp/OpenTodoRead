package content

import (
	"bytes"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	readability "codeberg.org/readeck/go-readability/v2"
	"golang.org/x/net/html/charset"

	"golang.org/x/net/html"
)

// maxElements bounds the work a page can ask for: the longest articles have a few thousand elements.
const maxElements = 60_000

// leastArticle is the fewest characters worth calling an article: less is a menu, a notice, a page made by a script.
const leastArticle = 140

// Article finds the article in a web page and returns its safe HTML and its plain text, as Clean does: without the
// page's menus, ads, forms and scripts. at is where the page was found, for its relative addresses; contentType is its
// Content-Type, for its character set. Both are empty when the page has no article to speak of.
func Article(page []byte, contentType string, at *url.URL, signer Signer) (safe, text string, err error) {
	p, err := ReadPage(page, contentType, at, signer)
	return p.Safe, p.Text, err
}

// Page is a web page: its article, as Article gives it, and what the page says of it, as plain text.
type Page struct {
	Title, Author, Site string
	Published           time.Time // zero when it does not say
	Safe, Text          string
}

// ReadPage reads a web page as Article does. Its title and the rest are given even when it has no article.
func ReadPage(page []byte, contentType string, at *url.URL, signer Signer) (p Page, err error) {
	r, err := charset.NewReader(bytes.NewReader(page), contentType)
	if err != nil {
		return Page{}, err
	}
	doc, err := html.Parse(r)
	if err != nil {
		return Page{}, err
	}
	// The page is anyone's: one that breaks the parser is a page that cannot be read, not a server that stops.
	defer func() {
		if r := recover(); r != nil {
			p, err = Page{}, fmt.Errorf("reading the page: %v", r)
		}
	}()
	tidy(doc) // before the classes that tell its formulas and its code are gone
	parser := readability.NewParser()
	parser.MaxElemsToParse = maxElements
	found, err := parser.ParseAndMutate(doc, at)
	if err != nil {
		return Page{}, err
	}
	p = Page{Title: Line(found.Title(), 300), Author: Line(found.Byline(), 200), Site: Line(found.SiteName(), 100)}
	if when, err := found.PublishedTime(); err == nil && when.Unix() > 0 {
		p.Published = when
	}
	if found.Node == nil {
		return p, nil
	}
	var buf bytes.Buffer
	if err := html.Render(&buf, found.Node); err != nil {
		return Page{}, err
	}
	if safe, text := Clean(buf.String(), at, signer); utf8.RuneCountInString(text) >= leastArticle {
		p.Safe, p.Text = safe, text
	}
	return p, nil
}

// Line is s on one line, of at most n characters.
func Line(s string, n int) string {
	if r := []rune(strings.Join(strings.Fields(s), " ")); len(r) > n {
		return string(r[:n-1]) + "…"
	} else {
		return string(r)
	}
}

// fewLines is the length, in characters, under which the text a feed gave is taken as its first lines only.
const fewLines = 500

var (
	// readMore is a last line that sends the reader to the page, in the languages feeds are mostly written in.
	readMore = regexp.MustCompile(`(?i)^\W*(read (more|on|the (full|rest|whole))|continue reading|keep reading|full (story|article)|` +
		`leggi (tutto|di più|l['’]articolo|ancora)|continua a leggere|continua la lettura|lire la suite|weiterlesen|mehr lesen|` +
		`leer más|seguir leyendo|sigue leyendo|leia mais|continue lendo)`)
	// elided is the mark blogs leave where they cut: "[…]" or "[...]".
	elided = regexp.MustCompile(`\[\s*(…|\.\.\.)\s*\]`)
)

// Cut says whether text, the plain text a feed gave with its paragraphs on their own lines, looks like the start of
// an article and not all of it.
func Cut(text string) bool {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) < fewLines {
		return true
	}
	if strings.HasSuffix(text, "…") || strings.HasSuffix(text, "...") {
		return true
	}
	// What comes after the cut is short: a link, "The post … appeared first on …".
	end := text[max(0, len(text)-400):]
	if elided.MatchString(end) {
		return true
	}
	last := text[strings.LastIndexByte(text, '\n')+1:]
	return utf8.RuneCountInString(last) <= 80 && readMore.MatchString(last)
}

// Whole puts together the text of a feed and that of the article's page, both safe HTML. The page's is enough when it
// has how the feed's begins; otherwise they are two texts, such as a comment and what it is about, and the feed's
// stays above.
func Whole(feed, page string) string {
	start := letters(Text(feed, 1000))
	start = start[:min(len(start), 40)]
	if len(start) < 20 || strings.Contains(string(letters(Text(page, MaxText))), string(start)) {
		return page
	}
	return feed + joint + page
}

// joint is between the two texts of Whole. A page writes its own lines as <hr/>.
const joint = "\n<hr>\n"

// WholeAgain is Whole, given as now, of an article that had the text was: its feed's text is above the page's only when
// it was there before, not because an edit made their first words differ.
func WholeAgain(feed, now, was string) string {
	if strings.Contains(was, joint) {
		return now
	}
	return strings.TrimPrefix(now, feed+joint)
}

// letters are the letters and digits of s in lower case, so that spaces and punctuation do not tell two texts apart.
func letters(s string) []rune {
	var out []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			out = append(out, unicode.ToLower(r))
		}
	}
	return out
}
