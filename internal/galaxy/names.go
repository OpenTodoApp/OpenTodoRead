package galaxy

import (
	"cmp"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// weak is how much less than the first a name may say of a theme, to be written after it.
const weak = 0.4

// said is a word, or two in a row, that titles say.
type said struct {
	// count is how many articles say it, titles how many in their title.
	count, titles int
	forms         map[string]int // as it was written
}

// Names gives each theme up to most things its articles say and the others' do not, best first: words, or two that go
// together, written as they mostly write them. A title says more than the start of the text (starts). Meaning gives a text's
// vector: of what sets a theme apart, the words closest to what its articles are about name it, and not one that a few
// of them happen to repeat. A smaller theme does not repeat what the larger one is called.
func (m *Map) Names(titles, starts []string, most int, meaning func(string) []float32) [][]string {
	everywhere := map[string]int{}
	by := make([]map[string]*said, len(m.Themes))
	for i := range by {
		by[i] = map[string]*said{}
	}
	about := make([][]float32, len(m.Themes)) // the sum of its titles' meanings
	var all []float32                         // and of every title
	for i, title := range titles {
		inTitle := termsOf(title)
		terms := termsOf(starts[i])
		maps.Copy(terms, inTitle)
		for term := range terms {
			everywhere[term]++
		}
		v := meaning(title)
		all = Plus(all, v)
		for _, t := range []int{m.Theme[i], m.Part[i]} {
			if t == None {
				continue
			}
			about[t] = Plus(about[t], v)
			for term, form := range terms {
				s := by[t][term]
				if s == nil {
					s = &said{forms: map[string]int{}}
					by[t][term] = s
				}
				s.count++
				if _, ok := inTitle[term]; ok {
					s.titles++
				}
				s.forms[form]++
			}
		}
	}
	names := make([][]string, len(m.Themes))
	for t, theme := range m.Themes {
		if theme.Stars == 0 {
			continue
		}
		// What its articles are about, without what every article is about.
		subject := apart(about[t], float32(theme.Stars), all, float32(len(titles)))
		used := map[string]bool{}
		if theme.Parent != None {
			for _, name := range names[theme.Parent] { // a parent comes before its parts
				for _, w := range words.Split(name) {
					used[stem(w)] = true
				}
			}
		}
		// Words that several titles have; in a theme whose titles have none in common, those that two articles say.
		for _, least := range []said{{count: 3, titles: 2}, {count: 2, titles: 1}} {
			for _, c := range m.candidates(t, by[t], everywhere, len(titles), least, used, func(term string) float64 {
				return float64(dot(apart(meaning(term), 1, all, float32(len(titles))), subject))
			}) {
				if len(names[t]) == most {
					break
				}
				if repeats(c, used) {
					continue
				}
				for _, w := range strings.Fields(c) {
					used[stem(w)] = true
				}
				names[t] = append(names[t], usual(by[t][c].forms))
			}
			if len(names[t]) > 0 {
				break
			}
		}
	}
	return names
}

// weighed is how many of the words that set a theme apart are weighed by their meaning.
const weighed = 40

// candidates are the words that may name theme t, best first.
func (m *Map) candidates(t int, by map[string]*said, everywhere map[string]int, articles int, least said, used map[string]bool, near func(string) float64) []string {
	type scored struct {
		term  string
		score float64
	}
	best := func(a, b scored) int {
		if a.score != b.score {
			return cmp.Compare(b.score, a.score)
		}
		return strings.Compare(a.term, b.term)
	}
	var all []scored
	for term, s := range by {
		if s.titles < least.titles || s.count < least.count || repeats(term, used) {
			continue
		}
		score := float64(s.count+s.titles) / float64(m.Themes[t].Stars) * math.Log(1+float64(articles)/float64(everywhere[term]))
		// How much of what is said of it is said here: a word of every subject names none.
		score *= math.Sqrt(float64(s.count) / float64(everywhere[term]))
		if strings.Contains(term, " ") {
			score *= 1.6
		}
		all = append(all, scored{term, score})
	}
	slices.SortFunc(all, best)
	all = all[:min(weighed, len(all))]
	for i := range all {
		all[i].score = math.Sqrt(all[i].score) * max(0.02, near(all[i].term))
	}
	slices.SortFunc(all, best)
	var out []string
	for _, s := range all {
		if s.score < all[0].score*weak {
			break
		}
		out = append(out, s.term)
	}
	return out
}

// repeats says whether a name has a word already used.
func repeats(name string, used map[string]bool) bool {
	return slices.ContainsFunc(strings.Fields(name), func(w string) bool { return used[stem(w)] })
}

// Plus adds v to sum, which starts as nil.
func Plus(sum, v []float32) []float32 {
	if sum == nil {
		sum = make([]float32, len(v))
	}
	for i, x := range v {
		sum[i] += x
	}
	return sum
}

// apart is what the mean of some vectors has more than the mean of all of them, of length 1.
func apart(sum []float32, n float32, all []float32, of float32) []float32 {
	out := make([]float32, len(all))
	for i := range out {
		out[i] = sum[i]/n - all[i]/of
	}
	unit(out)
	return out
}

// stem is enough of a word to know its plural and its other forms by.
func stem(w string) string {
	r := []rune(w)
	if len(r) > 5 {
		return string(r[:min(7, max(5, len(r)-2))])
	}
	return strings.TrimSuffix(w, "s")
}

// termsOf are the words of a title that say what it is about, and those that follow each other, as it writes them.
func termsOf(title string) map[string]string {
	out := map[string]string{}
	before, form := "", ""
	for _, w := range strings.Fields(title) {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
		w = strings.TrimSuffix(strings.TrimSuffix(w, "’s"), "'s")
		if i := strings.LastIndexAny(w, "'’"); i >= 0 { // dell'Europa
			_, size := utf8.DecodeRuneInString(w[i:])
			w = w[i+size:]
		}
		folded := words.Fold(w)
		if len([]rune(w)) < 3 && w != strings.ToUpper(w) || len([]rune(w)) < 2 || words.Stop[folded] || vague[folded] || !unicode.IsLetter(rune(folded[0])) && folded[0] < utf8.RuneSelf {
			before = ""
			continue
		}
		out[folded] = w
		if before != "" {
			out[before+" "+folded] = form + " " + w
		}
		before, form = folded, w
	}
	return out
}

// vague are words that titles like and that say nothing of their subject.
var vague = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`show ask top best says say said get gets make makes making made use using used first
		last year years day days week today time times back way ways need know look looks take takes want help helps world
		people life good better big great here's what's it's news review guide how-to part many next now off out own per set
		it's things thing real really right still two three four five six seven ten 2024 2025 2026 2027 against down while
		without can't don't won't you're i'm we're they're is it in on of to at by an as or if so we my me no do be up go
		via ecco cosi anni anno giorni oggi primo prima nuovo nuova nuovi nuove ultimo fare fatto essere stato stata mondo
		cosa cose chi si al il lo la le gli un da di in su se ma ed io ci vi ne ha ho hai puo sta gia mai meno due tre
		quattro cinque dieci volta parte grande grandi contro verso senza video foto live hn image credit january february march april june july august september
		october november december monday tuesday wednesday thursday friday saturday sunday gennaio febbraio marzo aprile maggio
		giugno luglio agosto settembre ottobre novembre dicembre lunedi martedi mercoledi giovedi venerdi sabato domenica more
		they've i've he's she's who's that's there's let's isn't doesn't didn't aren't million billion milioni miliardi mila
		percent according including around across since during called know known read article articles story continue reading
		post appeared month months ago long old high low open close latest update number least less whether yet used become
		linked links shows showing common type inside past aged claims claim report reports find finds found discover
		discovers reveals revealed problem problems issue questions question tips plan support chief men
		exclusive announce announces picks
		readers daily weekend listens rolls
		secondo durante alcuni alcune altri altre ogni stati state quali quale proprio attraverso oltre circa euro`) {
		m[words.Fold(w)] = true
	}
	return m
}()

// usual is the form written most.
func usual(forms map[string]int) string {
	best := ""
	for f, n := range forms {
		if n > forms[best] || n == forms[best] && (best == "" || f < best) {
			best = f
		}
	}
	return best
}
