package galaxy

import (
	"strings"
	"unicode"
)

// common are the short words that a text of a language cannot do without.
var common = func() map[string]int {
	m := map[string]int{}
	for i, list := range []string{
		"the and of to is for with that from are was it on by at this has have its as",
		"di che il per una non della sono con del dei gli alla più è nel dal anche le si",
		"der die das und ist nicht mit für von den ein eine auf dem zu im sich auch wird",
		"le les des et est une dans pour que qui sur avec pas du au sont ce par plus aux",
		"el los las una que por con para del es se su más como al está sus pero fue entre",
	} {
		for _, w := range strings.Fields(list) {
			if _, ok := m[w]; ok {
				m[w] = None // of two languages: it says nothing
				continue
			}
			m[w] = i + 1
		}
	}
	return m
}()

// Tongue is the language of a text, as a number, by its short words; 0 when they do not say.
func Tongue(text string) int {
	var seen [6]int
	for _, w := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if t := common[w]; t > 0 {
			seen[t]++
		}
	}
	best := 0
	for t, n := range seen {
		if n > seen[best] {
			best = t
		}
	}
	return best
}
