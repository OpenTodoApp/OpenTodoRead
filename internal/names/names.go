// Package names finds who and what a text names, without a model: the people, companies, places and things written with
// a capital where the language does not ask for one. It reads any language that writes names so; German, which writes
// every noun large, gives only names of two words or more, and a script without capitals gives none. It says what a name
// is only when the text does ("President Macron", "University of Oxford").
package names

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// Name is one name a text has.
type Name struct {
	// Text is the name as written most, Key what makes two writings of it the same.
	Text, Key string
	// Times is how often the text has it, its short form ("Altman") counted with it.
	Times int
	// Title says that the title has it.
	Title bool
	// Person, Org and Place say that the text, or the name itself, tells it is one.
	Person, Org, Place bool
	first              int
}

// Main says whether the text is about the name, rather than naming it in passing.
func (n Name) Main() bool { return n.Title || n.Times >= 3 }

const (
	longest  = 5  // capitals in one name
	maxRunes = 60 // letters in one name
)

type token struct {
	text, fold string
	at, end    int  // where it is in its line, in bytes
	space      bool // there is only a space, or the apostrophe of an elision, between it and the one before
	opens      bool // it opens a sentence, where any word is written large
	capital    bool
	shaped     bool // NASA, OpenAI, iPhone: written as no common word is, also at the start of a sentence
	initial    bool // J.
	owner      bool // Apple's
}

type run struct {
	tokens      []token
	person, org bool
}

// Of lists the names of a text, one line for each of its blocks, and its title: first those of the title, then by how
// often it has them, at most most. known says whether the key is a name that other texts have: one that could be a common
// word here (it opens a sentence, or the language writes every noun large) is then taken as the name.
func Of(title, text string, most int, known func(key string) bool) []Name {
	texts := append([]string{title}, strings.Split(text, "\n")...)
	lines := make([][]token, len(texts))
	for i, l := range texts {
		lines[i] = tokens(l)
	}
	small := map[string]bool{} // the words the text also writes small
	nouns := 0
	all := 0
	for _, line := range lines {
		for _, t := range line {
			all++
			if german[t.fold] && !t.capital {
				nouns++
			}
			if !t.capital {
				small[t.fold] = true
			}
		}
	}
	every := all > 0 && nouns*20 > all // the language writes every noun large
	found := map[string]*Name{}
	writings := map[string]map[string]int{}
	seen := 0
	add := func(r run, inTitle bool) {
		name := written(r.tokens)
		key := Key(name)
		if key == "" || utf8.RuneCountInString(name) > maxRunes || utf8.RuneCountInString(name) < 2 {
			return
		}
		seen++
		n := found[key]
		if n == nil {
			n = &Name{Key: key, first: seen}
			found[key], writings[key] = n, map[string]int{}
		}
		n.Times++
		n.Title = n.Title || inTitle
		n.Person, n.Org = n.Person || r.person, n.Org || r.org
		writings[key][name]++
	}
	var unsure []struct {
		run
		title bool
	}
	for i, line := range lines {
		if large(texts[i], line) {
			// Every word is large, as in many headlines: only names met elsewhere are seen here, below.
			continue
		}
		for _, r := range runs(line, small, every) {
			one := len(r.tokens) == 1
			if one && !r.tokens[0].shaped && !r.person && (r.tokens[0].opens || every) {
				unsure = append(unsure, struct {
					run
					title bool
				}{r, i == 0})
				continue
			}
			add(r, i == 0)
		}
	}
	surnames := map[string]bool{} // "Altman smiled", after Sam Altman
	for key := range found {
		if ws := strings.Fields(key); len(ws) > 1 && given[ws[0]] {
			surnames[ws[len(ws)-1]] = true
		}
	}
	for _, u := range unsure {
		key := Key(written(u.tokens))
		if found[key] != nil || surnames[key] || known != nil && known(key) && !small[u.tokens[0].fold] {
			add(u.run, u.title)
		}
	}
	for i, line := range lines {
		if large(texts[i], line) {
			for _, r := range met(line, func(key string) bool { return found[key] != nil || known != nil && known(key) }) {
				add(r, i == 0)
			}
		}
	}
	return settle(found, writings, most)
}

// settle joins the short form of a name to the whole one and orders them.
func settle(found map[string]*Name, writings map[string]map[string]int, most int) []Name {
	whole, called := map[string][]*Name{}, map[string][]*Name{} // by last word, and by first name
	for key, n := range found {
		n.Text = often(writings[key])
		if ws := strings.Fields(key); len(ws) > 1 && len(ws) < 5 && !joined(ws) && !n.Org {
			whole[ws[len(ws)-1]] = append(whole[ws[len(ws)-1]], n)
			if given[ws[0]] {
				called[ws[0]] = append(called[ws[0]], n)
			}
		}
	}
	for key, n := range found {
		if strings.Contains(key, " ") || n.Org {
			continue
		}
		of := whole[key]
		if given[key] && !alsoPlaces[key] {
			// "Christina" is the one Christina the text names whole. Alone, she could be anyone.
			if of = called[key]; len(of) != 1 {
				delete(found, key)
			}
		}
		if len(of) == 1 {
			of[0].Times += n.Times
			of[0].Title = of[0].Title || n.Title
			of[0].Person = of[0].Person || n.Person
			delete(found, key)
		}
	}
	all := make([]Name, 0, len(found))
	for key, n := range found {
		_, known := places[key]
		n.Place = known && !notPlaces[key]
		if ws := strings.Fields(key); n.Place || notPlaces[key] {
			n.Person, n.Org = false, notPlaces[key]
		} else if k := len(slices.DeleteFunc(slices.Clone(ws), func(w string) bool { return particles[w] })); !n.Org && (k == 2 || k == 3) && !joined(ws) && given[ws[0]] && !abbreviated(n.Text) {
			n.Person = true
		}
		if renowned[key] || key == "united nations" {
			n.Person, n.Place = false, false
			n.Org = true
		}
		n.Org = n.Org && !n.Person
		all = append(all, *n)
	}
	slices.SortFunc(all, func(a, b Name) int {
		if a.Title != b.Title {
			if a.Title {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.Times, a.Times), cmp.Compare(a.first, b.first))
	})
	return all[:min(most, len(all))]
}

// abbreviated says whether a name begins with letters that stand for words: TED Conference, not Ted.
func abbreviated(name string) bool {
	first, _, _ := strings.Cut(name, " ")
	return utf8.RuneCountInString(first) > 1 && first == strings.ToUpper(first) && !strings.Contains(first, ".")
}

// joined says whether the words of a name are held by one that an institution has: Bank of England.
func joined(ws []string) bool {
	for _, w := range ws[1 : len(ws)-1] {
		if joins[w] && !particles[w] {
			return true
		}
	}
	return institutions[ws[0]]
}

func often(writings map[string]int) string {
	best, n := "", 0
	for w, k := range writings {
		if k > n || k == n && (len(w) < len(best) || len(w) == len(best) && w < best) {
			best, n = w, k
		}
	}
	return best
}

// runs finds the names of a line: words written large beside one another, with what may stand between them.
func runs(line []token, small map[string]bool, every bool) []run {
	var out []run
	var now []token
	person := false
	end := func() {
		if len(now) > 0 {
			if r, ok := trimmed(now, small, every); ok {
				r.person = person && len(r.tokens) < 5
				out = append(out, r)
			}
		}
		now, person = nil, false
	}
	for i := 0; i < len(line); i++ {
		t := line[i]
		if len(now) > 0 && (!t.space || line[i-1].owner && given[bare(t.fold)]) {
			end() // also between "Bloomberg's" and "Mark Gurman", not in "Lloyd's Register"
		}
		switch {
		case roles[t.fold] && (t.capital || i+1 < len(line) && line[i+1].capital && line[i+1].space):
			// "Apple CEO Tim Cook": a name ends, and a person's begins.
			end()
			person = i+1 < len(line) && line[i+1].space && (line[i+1].capital || roles[line[i+1].fold])
			continue
		case t.capital && len(now) < 2*longest:
			now = append(now, t)
			continue
		case len(now) > 0:
			// What stands between two parts of a name goes with it only when another part follows.
			first := now[0].fold
			if len(now) > 1 && (now[0].opens && common[first] || country(now[0])) {
				first = now[1].fold
			}
			j := i
			goesOn := !slices.ContainsFunc(now, func(t token) bool { return !t.capital && joins[t.fold] && !particles[t.fold] })
			for goesOn && j < len(line) && j < i+3 && line[j].space && !line[j].capital &&
				(particles[line[j].fold] && !institutions[first] || joins[line[j].fold] && institutions[first]) &&
				(!every || given[bare(now[0].fold)] || institutions[first]) {
				j++
			}
			if j > i && j < len(line) && line[j].space && line[j].capital && !roles[line[j].fold] && bridge(line[i:j], now) {
				now = append(now, line[i:j]...)
				i = j - 1
				continue
			}
		}
		end()
	}
	end()
	return out
}

// bridge says whether small words between two large ones hold a name together. "de", "di" and the like do after a first
// name only: "Ana de Armas", not "Parlamento europeo e Commissione".
func bridge(between, before []token) bool {
	if institutions[before[0].fold] || len(before) > 1 && institutions[before[1].fold] {
		return true
	}
	switch between[0].fold {
	case "von", "van", "der", "den", "bin", "ibn", "ter", "ten", "al", "dos":
		return true
	case "de", "da":
		return len(before) == 1 && len(between) == 1 && !before[0].shaped
	}
	return len(between) > 1 && between[0].fold == "de"
}

// trimmed takes off a run what is not part of the name.
func trimmed(ts []token, small map[string]bool, every bool) (run, bool) {
	plain := func(t token) bool { return common[t.fold] && !country(t) || calendar[t.fold] || t.initial }
	// "New York" and "Los Angeles" start as a sentence may; not at its start, any large word belongs to the name.
	whole := func() bool {
		return len(ts) > 1 && ts[0].capital && !calendar[ts[0].fold] && (!ts[0].opens && ts[1].capital && !calendar[ts[1].fold] && utf8.RuneCountInString(ts[0].fold) > 1 ||
			placeWords[ts[0].fold] && places[plainKey(written(ts[:2]))] != "")
	}
	for len(ts) > 0 && !whole() && (plain(ts[0]) && !(ts[0].initial && len(ts) > 1) || ts[0].opens && len(ts) > 1 && !ts[0].shaped && small[ts[0].fold]) {
		rest := ts[1:]
		for len(rest) > 0 && !rest[0].capital {
			rest = rest[1:]
		}
		ts = rest
	}
	for len(ts) > 1 && (!ts[len(ts)-1].capital || plain(ts[len(ts)-1]) || companies[ts[len(ts)-1].fold]) {
		ts = ts[:len(ts)-1]
	}
	org := false
	// "США Дональд Трамп", "Usa Donald Trump": a country before a person.
	if len(ts) > 2 && places[plainKey(ts[0].text)] != "" && ts[1].capital && given[bare(ts[1].fold)] {
		ts = ts[1:]
	}
	if len(ts) > 2 && country(ts[0]) && ts[1].capital {
		ts = ts[1:] // "US Department of Energy"
	}
	// "Телеканалы Украины", "Visit Italy": a sentence opens, and a country follows.
	if len(ts) == 2 && ts[0].opens && places[plainKey(ts[1].text)] != "" && places[plainKey(written(ts))] == "" && !ts[0].shaped {
		ts = ts[1:]
	}
	// "Sicherheitsforscher Martin Tschirsich": in German what someone does is written large too.
	for every && len(ts) > 2 && ts[1].capital && !given[bare(ts[0].fold)] && given[bare(ts[1].fold)] {
		ts = ts[1:]
	}
	for len(ts) > 1 && peoples[ts[0].fold] && !organisations[ts[len(ts)-1].fold] && !institutions[ts[len(ts)-1].fold] && ts[1].capital {
		ts = ts[1:] // "French Emmanuel Macron", but "European Commission"
	}
	if len(ts) == 0 {
		return run{}, false
	}
	capitals := 0
	for i, t := range ts {
		if t.capital {
			capitals++
		}
		if len(ts) > 1 && organisations[t.fold] && (i == 0 || i == len(ts)-1) {
			org = true
		}
	}
	if capitals > longest {
		return run{}, false
	}
	if len(ts) == 1 {
		f := ts[0].fold
		if common[f] && !country(ts[0]) || calendar[f] || peoples[f] || noise[f] || roles[f] || companies[f] || institutions[f] || organisations[f] ||
			!ts[0].shaped && small[f] || oblique(f) || utf8.RuneCountInString(f) < 2 {
			return run{}, false
		}
	}
	dull := len(ts) > 1 || !country(ts[0])
	shouted := len(ts) > 1
	for _, t := range ts {
		shouted = shouted && t.text == strings.ToUpper(t.text)
		dull = dull && (noise[t.fold] || common[t.fold] || calendar[t.fold] || peoples[t.fold] || !t.capital || small[t.fold] && !t.shaped)
	}
	if dull || shouted {
		return run{}, false
	}
	return run{tokens: ts, org: org}, true
}

// oblique says whether a word is a Cyrillic adjective in a case that, alone, is a piece of a longer name: "Чорного (моря)".
func oblique(w string) bool {
	return strings.HasSuffix(w, "ого") || strings.HasSuffix(w, "ому")
}

// country tells "US" from "us".
func country(t token) bool {
	return t.text == "US" || t.text == "UN" || t.text == "EU" || t.text == "UE"
}

// met finds in a line the longest names that is says it knows.
func met(line []token, is func(key string) bool) []run {
	var out []run
	for i := 0; i < len(line); i++ {
		if !line[i].capital || common[line[i].fold] && !country(line[i]) && !placeWords[line[i].fold] || roles[line[i].fold] {
			continue
		}
		end := i + 1
		for end < len(line) && end < i+longest+2 && line[end].space {
			end++
		}
		for ; end > i; end-- {
			if line[end-1].capital && is(Key(written(line[i:end]))) {
				out = append(out, run{tokens: line[i:end]})
				i = end - 1
				break
			}
		}
	}
	return out
}

// large says whether nearly every word of a line is written large, as in an English headline, which has no full stop.
func large(text string, line []token) bool {
	if strings.HasSuffix(strings.TrimRight(text, `"”»') `), ".") {
		return false
	}
	n, capitals := 0, 0
	for _, t := range line {
		if common[t.fold] && utf8.RuneCountInString(t.fold) < 5 || t.initial {
			continue
		}
		n++
		if t.capital {
			capitals++
		}
	}
	return n >= 4 && capitals*4 >= n*3 || n > 0 && n < 4 && len(line) > 3 && capitals == n
}

func written(ts []token) string {
	var b strings.Builder
	for i, t := range ts {
		if i > 0 && !strings.HasSuffix(ts[i-1].text, "'") && !strings.HasSuffix(ts[i-1].text, "’") {
			b.WriteByte(' ')
		}
		b.WriteString(t.text)
	}
	return b.String()
}

// tokens cuts a line into words, and says of each how it is written.
func tokens(line string) []token {
	var out []token
	opens, space := true, false
	for at := 0; at < len(line); {
		r, size := utf8.DecodeRuneInString(line[at:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			switch {
			case r == ' ' || r == '\u00a0':
				// A space keeps what came before it.
			case strings.ContainsRune(".!?:…•|–—", r):
				opens, space = true, false
			case strings.ContainsRune(`"“”«»„‘(['’[`, r):
				// Words in quotes open as a sentence does, and a name does not cross them.
				opens, space = opens || strings.ContainsRune(`"“«„‘([`, r), false
			default:
				space = false
			}
			at += size
			continue
		}
		end := at
		for end < len(line) {
			r, size := utf8.DecodeRuneInString(line[end:])
			if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) {
				end += size
				continue
			}
			next, _ := utf8.DecodeRuneInString(line[end+size:])
			if (strings.ContainsRune("-'’&", r) || r == '.' && !unicode.IsSpace(next)) && (unicode.IsLetter(next) || unicode.IsDigit(next)) {
				end += size
				continue
			}
			break
		}
		word, start := line[at:end], at
		at = end
		// l'Europa, dell'Economia: the article is a word of its own.
		if i := strings.IndexAny(word, "'’"); i > 0 {
			_, size := utf8.DecodeRuneInString(word[i:])
			head, rest := word[:i], word[i+size:]
			h, _ := utf8.DecodeRuneInString(head)
			if elided[words.Fold(head)] && (unicode.IsLower(h) || opens) && utf8.RuneCountInString(rest) > 2 {
				out = append(out, token{text: word[:i+size], fold: words.Fold(head), at: start, end: start + i + size, space: space, opens: opens})
				word, opens, space, start = rest, false, true, start+i+size
			}
		}
		owner := false
		for _, s := range []string{"'s", "’s", "'S", "’S"} {
			short := strings.TrimSuffix(word, s)
			word, owner = short, owner || short != word
		}
		word, apart := tidied(word)
		t := token{text: word, fold: words.Fold(word), at: start, end: start + len(word), space: space, opens: opens, owner: owner}
		t.capital, t.shaped = shape(word)
		opens, space = false, !apart
		if at < len(line) && line[at] == '.' && utf8.RuneCountInString(word) <= 2 && t.capital {
			// J. K. Rowling, Dr. Strange, St. Petersburg: the point ends no sentence.
			t.initial = utf8.RuneCountInString(word) == 1
			if t.initial {
				t.text += "."
			}
			at++
		} else if at < len(line) && line[at] == '.' && roles[t.fold] {
			at++
		}
		out = append(out, t)
	}
	return out
}

// tidied takes off a word what is not part of a name: what a contraction adds ("I'm"), what follows a hyphen in
// "AI-powered", which then ends the name, the points of "U.S." and the plural of "GPUs".
func tidied(w string) (word string, apart bool) {
	if i := strings.IndexAny(w, "'’"); i > 0 {
		_, size := utf8.DecodeRuneInString(w[i:])
		switch strings.ToLower(w[i+size:]) {
		case "m", "ve", "ll", "d", "re", "t", "s":
			return w[:i], false
		}
	}
	if i := strings.LastIndexByte(w, '-'); i > 0 {
		if after := w[i+1:]; after == strings.ToLower(after) && strings.IndexFunc(after, unicode.IsDigit) < 0 && utf8.RuneCountInString(after) > 2 && !strings.Contains(w, ".") {
			return w[:i], true
		}
	}
	if strings.Contains(w, ".") {
		letters := strings.Split(strings.TrimSuffix(w, "."), ".")
		if !slices.ContainsFunc(letters, func(l string) bool { return utf8.RuneCountInString(l) != 1 }) {
			return strings.Join(letters, ""), false
		}
	}
	if s := strings.TrimSuffix(w, "s"); s != w && len(s) > 1 && s == strings.ToUpper(s) && strings.IndexFunc(s, unicode.IsLower) < 0 {
		return s, false
	}
	return w, false
}

// shape says whether a word is written large, and whether as no common word is.
func shape(w string) (capital, shaped bool) {
	if r, _ := utf8.DecodeRuneInString(w); unicode.IsDigit(r) {
		return false, false
	}
	upper, lower, letters, inner := 0, 0, 0, false
	first := true
	firstUpper := false
	for _, r := range w {
		if !unicode.IsLetter(r) {
			continue
		}
		letters++
		switch {
		case unicode.IsUpper(r):
			upper++
			if first {
				firstUpper = true
			} else if lower > 0 {
				inner = true
			}
		case unicode.IsLower(r):
			lower++
		}
		first = false
	}
	switch {
	case letters == 0 || upper == 0:
		return false, false
	case letters == 1:
		return firstUpper && len([]rune(w)) < 4, false
	case lower == 0:
		return true, letters <= 6
	case inner && !strings.ContainsAny(w, "-'’."):
		return true, true
	}
	return firstUpper, false
}

// Key is what makes two writings of a name the same: its words without case, accents, the article before it, the kind of
// company after it, and, in Cyrillic, the endings of its cases.
func Key(name string) string {
	key := plainKey(name)
	if one := places[key]; one != "" {
		return one
	}
	return key
}

// Typed is what a person types to find a name, as keys are written: without case, accents and signs.
func Typed(s string) string { return strings.Join(words.Split(s), " ") }

func plainKey(name string) string {
	ws := strings.FieldsFunc(words.Fold(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '&' && r != '+'
	})
	if len(ws) > 1 && ws[0] == "the" {
		ws = ws[1:]
	}
	if len(ws) > 1 && companies[ws[len(ws)-1]] {
		ws = ws[:len(ws)-1]
	}
	for i, w := range ws {
		ws[i] = bare(w)
	}
	return strings.Join(ws, " ")
}

var endings = folded("ского", "скому", "ским", "ском", "ской", "ской", "ського", "ському", "ським", "ською", "ого", "ому", "ему", "ими", "ами",
	"ями", "ой", "ей", "ою", "ею", "ом", "ем", "ым", "им", "ам", "ям", "ах", "ях", "ия", "ию", "ии", "ие", "ів", "ов", "еи", "ую", "юю", "ая", "ий", "ый", "ії", "ію", "ією",
	"а", "я", "у", "ю", "е", "и", "і", "ы", "ь", "о", "й", "ией", "ія", "иеи", "иях", "иям")

// folded are endings as Fold leaves them, the longest first.
func folded(all ...string) []string {
	for i, e := range all {
		all[i] = words.Fold(e)
	}
	slices.SortStableFunc(all, func(a, b string) int { return cmp.Compare(len(b), len(a)) })
	return slices.Compact(all)
}

// bare takes the ending of a case off a Cyrillic word.
func bare(w string) string {
	if r, _ := utf8.DecodeRuneInString(w); !unicode.Is(unicode.Cyrillic, r) {
		return w
	}
	for _, e := range endings {
		if s := strings.TrimSuffix(w, e); s != w && utf8.RuneCountInString(s) >= 3 {
			if strings.HasPrefix(e, "ск") {
				return s + "ск"
			}
			if strings.HasPrefix(e, words.Fold("ськ")) {
				return s + "ск"
			}
			return s
		}
	}
	return w
}
