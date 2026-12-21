package embed

import (
	"strings"
	"unicode"
)

// PassageSize is about how many characters a passage has: a long article is searched passage by passage, so that what
// it says in its tenth paragraph is found as well as what it says in its first.
const PassageSize = 700

// Passages splits an article's text into passages of about size characters, at paragraph and then sentence ends, at
// most most of them; each starts with the title, which says what the passage is part of. A text with nothing in it is
// its title alone.
func Passages(title, text string, size, most int) []string {
	title = strings.TrimSpace(title)
	var units []string
	for _, para := range strings.Split(text, "\n") {
		if para = strings.Join(strings.Fields(para), " "); para != "" {
			units = append(units, sentences(para, size)...)
		}
	}
	var out []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			out = append(out, strings.TrimSpace(title+"\n\n"+cur.String()))
			cur.Reset()
		}
	}
	for _, u := range units {
		if cur.Len() > 0 && cur.Len()+1+len(u) > size {
			flush()
			if len(out) == most {
				return out
			}
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(u)
	}
	flush()
	if len(out) == 0 {
		return []string{title}
	}
	return out[:min(most, len(out))]
}

// sentences splits a paragraph longer than size at the ends of its sentences, and a sentence longer than size at
// spaces.
func sentences(para string, size int) []string {
	if len(para) <= size {
		return []string{para}
	}
	var out []string
	start := 0
	runes := []rune(para)
	for i, r := range runes {
		if (r == '.' || r == '!' || r == '?') && i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
			out = append(out, strings.TrimSpace(string(runes[start:i+1])))
			start = i + 1
		}
	}
	if rest := strings.TrimSpace(string(runes[start:])); rest != "" {
		out = append(out, rest)
	}
	var fit []string
	for _, s := range out {
		for len(s) > size {
			cut := strings.LastIndexByte(s[:size], ' ')
			if cut <= 0 {
				cut = size
				for cut < len(s) && !isStart(s[cut]) {
					cut++
				}
			}
			fit = append(fit, strings.TrimSpace(s[:cut]))
			s = strings.TrimSpace(s[cut:])
		}
		if s != "" {
			fit = append(fit, s)
		}
	}
	return fit
}

// isStart says that b starts a UTF-8 character.
func isStart(b byte) bool { return b&0xC0 != 0x80 }
