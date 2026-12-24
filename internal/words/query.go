package words

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Term is one thing a search asks for.
type Term struct {
	Words []string // consecutive words, folded
	Field string   // "title", "author" or "source"; empty: anywhere
	Not   bool     // what must not be there
	Start bool     // the last word may be only the start of one
	// Plain is a word typed as it is, which meaning may stand in for: no quotes, no field, not left out.
	Plain bool
	// Filter, when not nil, is what the term asks instead of words: Field, Words, Start and Plain are empty.
	Filter *Filter
}

// Phrase is the term's words as one text.
func (t Term) Phrase() string { return strings.Join(t.Words, " ") }

// Query is a search as a person writes it, in the lists, in watchers and in the memory: every term must hold.
type Query []Term

// fields are the names a person writes before a colon, in the languages of the app.
var fields = map[string]string{
	"title": "title", "titolo": "title", "author": "author", "autore": "author", "source": "source", "fonte": "source",
}

// quotes are the marks that open and close exact words: phones type the curly ones by themselves.
const quotes = "\"“”„«»"

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func isQuote(r rune) bool { return strings.ContainsRune(quotes, r) }

// Parse reads a search: words, "exact words", -word for what must not be there, title:, author: or source: before any
// of them, and filters (filter.go), such as kind:podcast. Everything else a person types is only text: a colon after another word, a dash alone or inside a word.
// The last word asked for may be the start of one, unless it is in closed quotes, so that a list follows the typing.
func Parse(typed string) Query {
	var q Query
	last := -1 // the last term that may be the start of a word
	rest := []rune(typed)
	space := func() {
		for len(rest) > 0 && unicode.IsSpace(rest[0]) {
			rest = rest[1:]
		}
	}
	for space(); len(rest) > 0; space() {
		var t Term
		if rest[0] == '-' && len(rest) > 1 && (isWord(rest[1]) || isQuote(rest[1])) {
			t.Not, rest = true, rest[1:]
		}
		n := 0
		for n < len(rest) && unicode.IsLetter(rest[n]) {
			n++
		}
		if n < len(rest) && rest[n] == ':' {
			name := strings.ToLower(string(rest[:n]))
			if of := filters[Fold(name)]; of != "" {
				end := n + 1
				for end < len(rest) && !unicode.IsSpace(rest[end]) {
					end++
				}
				f, begun := readFilter(of, Fold(string(rest[n+1:end])))
				if f != nil {
					q, rest = append(q, Term{Not: t.Not, Filter: f}), rest[end:]
					continue
				}
				if begun && end == len(rest) {
					break // still typing it
				}
			}
			if f := fields[name]; f != "" {
				t.Field, rest = f, rest[n+1:]
				if space(); len(rest) == 0 {
					break // still typing what to look for there
				}
			}
		}
		var text []rune
		quoted, closed := isQuote(rest[0]), false
		if quoted {
			rest = rest[1:]
		}
		for len(rest) > 0 && !closed && (quoted || !unicode.IsSpace(rest[0])) {
			closed = quoted && isQuote(rest[0])
			if !closed {
				text = append(text, rest[0])
			}
			rest = rest[1:]
		}
		if t.Words = Split(string(text)); len(t.Words) == 0 {
			continue
		}
		add := []Term{t}
		if !quoted && !t.Not && t.Field == "" { // "local-first" asks for both words, wherever they are
			add = nil
			for _, w := range t.Words {
				add = append(add, Term{Words: []string{w}, Plain: true})
			}
		}
		q = append(q, add...)
		if !t.Not && !closed {
			last = len(q) - 1
		}
	}
	if last >= 0 {
		q[last].Start = true
	}
	return q
}

// Asks says whether the query asks for something, not only for what must not be there.
func (q Query) Asks() bool {
	for _, t := range q {
		if !t.Not {
			return true
		}
	}
	return false
}

// Names says whether the query asks for something by name, with words and not only with filters.
func (q Query) Names() bool {
	for _, t := range q {
		if !t.Not && t.Filter == nil {
			return true
		}
	}
	return false
}

// Split parts the plain words, as one text, from the terms that must hold exactly.
func (q Query) Split() (plain string, exact Query) {
	var ws []string
	for _, t := range q {
		if t.Plain {
			ws = append(ws, t.Words...)
		} else {
			exact = append(exact, t)
		}
	}
	return strings.Join(ws, " "), exact
}

// Has says whether the words of phrase, as Term.Phrase gives them, are one after the other in text; with start, the
// last may be only the start of a word.
func Has(text, phrase string, start bool) bool {
	end := " "
	if start {
		end = ""
	}
	return strings.Contains(" "+strings.Join(Split(text), " ")+" ", " "+phrase+end)
}

// plainMarks makes one of the marks that sites and phones write in different ways.
var plainMarks = strings.NewReplacer("’", "'", "‘", "'")

// Written says whether phrase is in text as it is written, not inside a longer word, whatever the case, the accents
// and the spaces: "C++" is not in "Vitamin C".
func Written(text, phrase string) bool {
	clean := func(s string) string { return strings.Join(strings.Fields(plainMarks.Replace(Fold(s))), " ") }
	text, phrase = clean(text), clean(phrase)
	if phrase == "" {
		return false
	}
	for from := 0; ; {
		i := strings.Index(text[from:], phrase)
		if i < 0 {
			return false
		}
		if i += from; !joins(text[:i], phrase) && !joins(text[:i+len(phrase)], text[i+len(phrase):]) {
			return true
		}
		from = i + 1
	}
}

// joins says whether a word goes on from the end of a to the start of b.
func joins(a, b string) bool {
	last, _ := utf8.DecodeLastRuneInString(a)
	first, _ := utf8.DecodeRuneInString(b)
	return a != "" && b != "" && isWord(last) && isWord(first)
}
