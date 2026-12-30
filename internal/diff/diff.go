// Package diff compares two versions of a text: which paragraphs changed, and in them which words.
package diff

import (
	"slices"
	"strings"
	"unicode"
)

// The kinds of a Part; one that is in both versions has none.
const (
	Removed = "removed"
	Added   = "added"
)

// Part is a stretch of a paragraph: in both versions, or only in the old one (Removed) or the new one (Added).
type Part struct {
	Text   string `json:"text"`
	Change string `json:"change,omitempty"`
}

// Paragraph is one that changed. Same is how many before it, since the last that changed, did not.
type Paragraph struct {
	Same  int    `json:"same,omitempty"`
	Parts []Part `json:"parts"`
}

const (
	// most is the largest table of a comparison; texts that need a larger one are told apart as a whole.
	most = 4_000_000
	// mostPairs bounds the search for the new version of each paragraph.
	mostPairs = 40_000
	// alike is the share of words two paragraphs have in common when one is the new version of the other.
	alike = .5
	// counterWords is how long a line that only counts something may be: "Comments: 12".
	counterWords = 6
)

// key is a line as it is compared: with its spaces evened out, and a short one without its numbers, as what a feed counts
// under an article (points, comments) changes at every fetch and is no edit of it.
func key(line string) string {
	words := strings.Fields(line)
	line = strings.Join(words, " ")
	if len(words) > counterWords || len(line) > 60 {
		return line
	}
	var b strings.Builder
	number := false
	for _, r := range line {
		if unicode.IsDigit(r) {
			if !number {
				b.WriteByte('0')
			}
			number = true
			continue
		}
		number = false
		b.WriteRune(r)
	}
	return b.String()
}

func lines(text string, key func(string) string) (all, keys []string) {
	for l := range strings.SplitSeq(text, "\n") {
		if k := key(l); k != "" {
			all, keys = append(all, strings.Join(strings.Fields(l), " ")), append(keys, k)
		}
	}
	return all, keys
}

// Same says whether two texts, with their paragraphs on lines, say the same words. How the words are cut into
// paragraphs does not count.
func Same(a, b string) bool {
	_, ka := lines(a, key)
	_, kb := lines(b, key)
	return slices.Equal(ka, kb) || strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ")
}

// Between lists the paragraphs that differ from the text old to the text now, in the order they are read.
func Between(old, now string) []Paragraph { return By(old, now, key) }

// By is Between with another key: what a line is compared as. Two lines with the same key are the same.
func By(old, now string, key func(string) string) []Paragraph {
	a, ka := lines(old, key)
	b, kb := lines(now, key)
	var out []Paragraph
	same := 0
	add := func(parts []Part) {
		out, same = append(out, Paragraph{Same: same, Parts: parts}), 0
	}
	i, j := 0, 0
	for _, m := range append(common(ka, kb), [2]int{len(a), len(b)}) {
		for _, parts := range between(a[i:m[0]], b[j:m[1]]) {
			add(parts)
		}
		i, j = m[0]+1, m[1]+1
		same++
	}
	return out
}

// between is what became of the old paragraphs, none of which stayed: rewritten into one of the new, or gone.
func between(old, now []string) (out [][]Part) {
	next := 0
	bags := make([]map[string]int, len(now))
	if len(old)*len(now) <= mostPairs {
		for j := range now {
			bags[j] = bag(now[j])
		}
	} else {
		bags = nil
	}
	for _, was := range old {
		at := -1
		if bags != nil {
			mine := bag(was)
			best := alike
			for j := next; j < len(now); j++ {
				if like := share(mine, bags[j]); like >= best && (at < 0 || like > best) {
					at, best = j, like
				}
			}
		}
		if at < 0 {
			out = append(out, []Part{{was, Removed}})
			continue
		}
		for ; next < at; next++ {
			out = append(out, []Part{{now[next], Added}})
		}
		out = append(out, Words(was, now[at]))
		next++
	}
	for ; next < len(now); next++ {
		out = append(out, []Part{{now[next], Added}})
	}
	return out
}

// bag counts the words of a paragraph.
func bag(s string) map[string]int {
	n := map[string]int{}
	for _, t := range tokens(s) {
		if isWord(t) {
			n[t]++
		}
	}
	return n
}

func share(a, b map[string]int) float64 {
	both, all := 0, 0
	for w, n := range a {
		both, all = both+min(n, b[w]), all+n
	}
	for _, n := range b {
		all += n
	}
	if all == 0 {
		return 0
	}
	return 2 * float64(both) / float64(all)
}

// Words tells one line from its new version, word by word.
func Words(old, now string) []Part {
	a, b := tokens(old), tokens(now)
	// Runs of what stayed, between what went and what came.
	type run struct{ gone, came, same string }
	var runs []run
	var r run
	i, j := 0, 0
	for _, m := range append(common(a, b), [2]int{len(a), len(b)}) {
		if m[0] > i || m[1] > j {
			if r.same != "" {
				runs, r = append(runs, r), run{}
			}
			r.gone, r.came = strings.Join(a[i:m[0]], ""), strings.Join(b[j:m[1]], "")
		}
		if m[0] < len(a) {
			r.same += a[m[0]]
		}
		i, j = m[0]+1, m[1]+1
	}
	runs = append(runs, r)
	// A space or a small word that stayed between two changes is easier to read as part of them.
	joined := runs[:1]
	for _, r := range runs[1:] {
		if last := &joined[len(joined)-1]; last.gone+last.came != "" && small(last.same) {
			last.gone, last.came, last.same = last.gone+last.same+r.gone, last.came+last.same+r.came, r.same
			continue
		}
		joined = append(joined, r)
	}
	out := []Part{}
	for _, r := range joined {
		for _, p := range []Part{{r.gone, Removed}, {r.came, Added}, {r.same, ""}} {
			if p.Text != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

func small(s string) bool {
	return len(strings.Fields(s)) <= 1 && len([]rune(strings.TrimSpace(s))) <= 3
}

func isWord(t string) bool {
	return strings.IndexFunc(t, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0
}

// tokens cuts a line into words, spaces and marks. The writing systems that have no spaces are cut at each letter.
func tokens(s string) (out []string) {
	const (
		other = iota
		word
		space
	)
	last, from := other, 0
	for at, r := range s {
		kind := other
		switch {
		case unicode.IsSpace(r):
			kind = space
		case unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar):
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r), r == '\'', r == '’':
			kind = word
		}
		// Cut from s, not added up letter by letter: a word may be as long as the text.
		if at > from && (kind == other || kind != last) {
			out, from = append(out, s[from:at]), at
		}
		last = kind
	}
	if from < len(s) {
		out = append(out, s[from:])
	}
	return out
}

// common is a longest list of pairs of places at which a and b are the same, in order.
func common(a, b []string) (pairs [][2]int) {
	from := 0
	for from < len(a) && from < len(b) && a[from] == b[from] {
		pairs = append(pairs, [2]int{from, from})
		from++
	}
	enda, endb := len(a), len(b)
	for enda > from && endb > from && a[enda-1] == b[endb-1] {
		enda, endb = enda-1, endb-1
	}
	n, m := enda-from, endb-from
	if n > 0 && m > 0 && n <= most/m {
		// longest[i*(m+1)+j] is the length of the longest list from a[from+i] and b[from+j] on.
		longest := make([]int32, (n+1)*(m+1))
		for i := n - 1; i >= 0; i-- {
			for j := m - 1; j >= 0; j-- {
				if a[from+i] == b[from+j] {
					longest[i*(m+1)+j] = longest[(i+1)*(m+1)+j+1] + 1
				} else {
					longest[i*(m+1)+j] = max(longest[(i+1)*(m+1)+j], longest[i*(m+1)+j+1])
				}
			}
		}
		for i, j := 0, 0; i < n && j < m; {
			switch {
			case a[from+i] == b[from+j]:
				pairs = append(pairs, [2]int{from + i, from + j})
				i, j = i+1, j+1
			case longest[(i+1)*(m+1)+j] >= longest[i*(m+1)+j+1]:
				i++
			default:
				j++
			}
		}
	}
	for ; enda < len(a); enda, endb = enda+1, endb+1 {
		pairs = append(pairs, [2]int{enda, endb})
	}
	return pairs
}

// Both are the lines that two texts have in common, in order, by key, as b writes them.
func Both(a, b string, key func(string) string) string {
	_, ka := lines(a, key)
	lb, kb := lines(b, key)
	var out []string
	for _, m := range common(ka, kb) {
		out = append(out, lb[m[1]])
	}
	return strings.Join(out, "\n")
}

// Marked writes parts as one line of plain text: what went between [- and -], what came between {+ and +}.
func Marked(parts []Part) string {
	var b strings.Builder
	for _, p := range parts {
		switch p.Change {
		case Removed:
			b.WriteString("[-" + p.Text + "-]")
		case Added:
			b.WriteString("{+" + p.Text + "+}")
		default:
			b.WriteString(p.Text)
		}
	}
	return b.String()
}
