package names

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// sayingMost is how many characters of a sentence are shown around a name.
const sayingMost = 260

// Forms are the keys by which a text may say a name: its own, and its last word when it is the name of a person.
func Forms(keys []string, person bool) map[string]bool {
	forms := map[string]bool{}
	for _, k := range keys {
		forms[k] = true
		if ws := strings.Fields(k); person && len(ws) > 1 {
			forms[ws[len(ws)-1]] = true
		}
	}
	return forms
}

// How much a sentence says of who or what a name is.
const (
	Names      = iota // it only has the name
	Mentions          // "…, as OpenAI's chief executive Sam Altman said"
	Opens             // "OpenAI CEO Sam Altman said …"
	Introduces        // "Sam Altman, the chief executive of OpenAI, …", "Nvidia is a company that …"
)

// Saying is the sentence of a text, one line for each of its blocks, that says most of one of these names, the first of
// those that say as much, and how much it says. It is empty when the text does not have the name.
func Saying(text string, forms map[string]bool) (sentence string, says int) {
	for _, line := range strings.Split(text, "\n") {
		if len(line) > 20000 {
			line = line[:strings.LastIndexByte(line[:20000], ' ')+1]
		}
		ts := tokens(line)
		if len(ts) < 4 || large(line, ts) { // a heading, a button
			continue
		}
		for i := 0; i < len(ts); i++ {
			n := longestAt(ts, i, forms)
			if n == 0 {
				continue
			}
			more := Names
			if introducing(line, ts, i+n) {
				more = Introduces
			} else if titled(line, ts, i) {
				more = Mentions
			}
			if sentence == "" || more > says {
				s := around(line, ts[i].at, ts[i+n-1].end)
				if at := strings.Index(s, line[ts[i].at:ts[i+n-1].end]); more == Mentions && at >= 0 && at < 24 && !strings.HasPrefix(s, "…") {
					more = Opens
				}
				if s != "" && (sentence == "" || more > says) {
					sentence, says = s, more
				}
			}
			if says == Introduces {
				return sentence, says
			}
			i += n - 1
		}
	}
	return sentence, says
}

// titled says whether the word before a name, from the token i on, says what someone does: "CEO Tim Cook",
// "OpenAI-Chef Sam Altman".
func titled(line string, ts []token, i int) bool {
	before := strings.TrimSuffix(line[:ts[i].at], " ")
	word := strings.ToLower(before[strings.LastIndexAny(before, " -(")+1:])
	return len(before) < ts[i].at && (roles[word] && !courtesies[word] || word == "head" || word == "boss")
}

// Says says whether a text has one of these names.
func Says(text string, forms map[string]bool) bool {
	for _, line := range strings.Split(text, "\n") {
		ts := tokens(line)
		for i := range ts {
			if longestAt(ts, i, forms) > 0 {
				return true
			}
		}
	}
	return false
}

// longestAt is how many words from i on make one of these names.
func longestAt(ts []token, i int, forms map[string]bool) int {
	if !ts[i].capital {
		return 0
	}
	end := i + 1
	for end < len(ts) && end < i+longest+2 && ts[end].space {
		end++
	}
	for ; end > i; end-- {
		if ts[end-1].capital && forms[Key(written(ts[i:end]))] {
			return end - i
		}
	}
	return 0
}

var (
	// being are the verbs after which a text says what something is, and ones the articles that follow.
	being = set(`is was are were è era sono ist war sind est était sont es fue`)
	// courtesies are roles that say nothing of who one is.
	courtesies = set(`mr mrs ms miss mx dr sir dame lord lady signor signora dott dottor dottoressa ing avv herr frau`)
	ones       = set(`a an the one un uno una il lo la l i gli le ein eine der die das une les el los las`)
)

// introducing says whether the words after a name, from the token i on, say what it is.
func introducing(line string, ts []token, i int) bool {
	if i+3 >= len(ts) {
		return false
	}
	between := strings.TrimSpace(line[ts[i-1].end:ts[i].at])
	if between == "," {
		// An aside, closed again: ", the head of the agency, said".
		if !ones[ts[i].fold] {
			return false
		}
		rest := line[ts[i].at:]
		closes := strings.IndexAny(rest, ",.;)")
		return closes > 12 && closes < 140
	}
	return between == "" && being[ts[i].fold] && ones[ts[i+1].fold]
}

// around is the sentence of a line that has from..to, cut when it is long.
func around(line string, from, to int) string {
	start, end := 0, len(line)
	for i := from; i > 0; i-- {
		if ends(line, i) {
			start = i
			break
		}
	}
	for i := to; i < len(line); i++ {
		if ends(line, i) {
			end = i
			break
		}
	}
	s := strings.TrimSpace(line[start:end])
	if utf8.RuneCountInString(s) <= sayingMost {
		return s
	}
	// From a little before the name, at a word.
	before, after := "", s
	if at := from - start; utf8.RuneCountInString(line[start:from]) > sayingMost/3 {
		cut := at - sayingMost/3
		if sp := strings.IndexByte(s[max(cut, 0):], ' '); sp >= 0 {
			before, after = "…", s[max(cut, 0)+sp+1:]
		}
	}
	if utf8.RuneCountInString(after) > sayingMost {
		r := []rune(after)[:sayingMost]
		after = string(r)
		if sp := strings.LastIndexByte(after, ' '); sp > 0 {
			after = after[:sp]
		}
		after = strings.TrimRight(after, ",;: ") + "…"
	}
	return before + after
}

// ends says whether a sentence ends just before i: a full stop, a space and a large letter, but for "Dr. Smith" and "J. Doe".
func ends(line string, i int) bool {
	if i < 2 || line[i-1] != ' ' {
		return false
	}
	head := strings.TrimRight(line[:i-1], `"”»')’`)
	if head == "" || !strings.ContainsAny(head[len(head)-1:], ".!?") && !strings.HasSuffix(head, "…") {
		return false
	}
	r, _ := utf8.DecodeRuneInString(strings.TrimLeft(line[i:], `"“«'(`))
	if unicode.IsLower(r) {
		return false
	}
	if !strings.HasSuffix(head, ".") {
		return true
	}
	word := head[strings.LastIndexByte(head[:len(head)-1], ' ')+1 : len(head)-1]
	return utf8.RuneCountInString(word) > 1 && !roles[strings.ToLower(word)] && !strings.Contains(word, ".") && word != "St"
}
