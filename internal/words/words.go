// Package words splits text into the words that say what it is about, the same way for search, rules and vectors.
package words

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Fold lowercases s and removes its accents, so that "Perché" and "perche" are one word.
func Fold(s string) string {
	if isASCII(s) { // most names and titles, and much faster
		return strings.ToLower(s)
	}
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, strings.ToLower(s))
	if err != nil {
		return strings.ToLower(s)
	}
	return out
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// Split folds s and cuts it into words of letters and digits.
func Split(s string) []string {
	return strings.FieldsFunc(Fold(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Stop holds the folded English and Italian words that say nothing about what a text is about.
var Stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`about after again also among being before between could every first from have here into
		just like more most much never only other over same should some still such than that their them then there these they this
		those through under very what when where which while will with would your della delle dello degli come anche sono nella
		nelle negli questo questa quello quella perche quando dove tutto tutti tutte ancora molto dopo prima senza sulla sulle
		the and for are was were has had but not you all can its our who why how his her she him been does did may new one two
		una uno del dei che non per con tra fra gli sul sui nel nei alla alle allo dal dai dalla piu suo sua loro era sia
		dell nell sull dall quell all`) {
		Stop[w] = true
	}
}

// Content lists the words of s that say what it is about: at least three letters long and not in Stop.
func Content(s string) []string {
	var out []string
	for _, w := range Split(s) {
		if len([]rune(w)) >= 3 && !Stop[w] {
			out = append(out, w)
		}
	}
	return out
}
