// Package scale makes a large, realistic Read database through the store's own API, for the scale tests
// (internal/server/scale_test.go) and the upgrade test, which runs this package against the last release's store.
// What touches the store is in person.go, the only file that changes with the store's functions; compat/ keeps the
// versions of it for older releases, so scripts/scale-upgrade.sh can make a database with a release's own store.
//
// The plan is a server as Read is meant for: some hundreds of sources, from a few that publish dozens of articles a
// day to many that publish a few a week, followed for a year by a few people who read most of what arrives and keep
// what matters. Everything comes from one seed, so two runs make the same database.
package scale

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Plan says how much to make.
type Plan struct {
	Name    string
	Sources int // sources on the server
	Days    int // days of fetching
	// Kept is how many articles each person keeps, in all: their memory, of several years at the rate a reader keeps.
	Kept int
	Seed uint64
}

// Plans by name: "ci" runs on every pull request that touches what it measures, "full" is the size Read promises
// to hold (200 sources for a year, about 200,000 articles, three years of memory; Read has one person).
var Plans = map[string]Plan{
	"ci":   {Name: "ci", Sources: 60, Days: 120, Kept: 400, Seed: 1},
	"full": {Name: "full", Sources: 200, Days: 365, Kept: 1500, Seed: 1},
}

// Made says what was made.
type Made struct {
	Plan      Plan
	Email     string // the owner's, who signs in with Password
	Sources   []string
	Published int // articles the sources published
	Kept      int
	Marks     int
	Took      time.Duration
}

// End is when the fetching of a plan ends: a fixed time, so runs compare.
var End = time.Date(2027, 6, 1, 8, 0, 0, 0, time.UTC)

// Password is the password of every person made.
const Password = "scale-test-password"

// Generate makes plan's database in st, as if the fetching ended at end.
func Generate(ctx context.Context, st *store.Store, plan Plan, end time.Time, progress func(string)) (*Made, error) {
	began := time.Now()
	r := rand.New(rand.NewPCG(plan.Seed, plan.Seed^0x5ca1e)) // #nosec G404 -- test data, made the same on every run
	w := newWords(r)
	start := end.Add(-time.Duration(plan.Days) * 24 * time.Hour)
	m := &Made{Plan: plan}
	m.Email = "owner@example.com"
	p, err := setUp(ctx, st, m.Email, Password, start)
	if err != nil {
		return nil, err
	}
	for _, word := range w.common[:2] { // collections by rule
		if err := addRule(ctx, p, &store.Rule{Field: "title", Words: []string{word}, Action: "label", Label: "about " + word}, start); err != nil {
			return nil, err
		}
	}
	// A source publishes rate articles a day: a few busy ones, more steady ones, many quiet ones.
	type source struct {
		id   string
		rate float64
		n    int
	}
	sources := make([]source, plan.Sources)
	for i := range sources {
		var rate float64
		switch x := r.Float64(); {
		case x < 0.08:
			rate = 20 + r.Float64()*40
		case x < 0.35:
			rate = 2 + r.Float64()*8
		default:
			rate = 0.1 + r.Float64()*1.4
		}
		url := fmt.Sprintf("https://source%03d.example.com/feed.xml", i)
		folder := fmt.Sprintf("Folder %d", i%12)
		id, err := subscribe(ctx, p, url, fmt.Sprintf("Source %03d", i), strings.TrimSuffix(url, "/feed.xml"), folder, start)
		if err != nil {
			return nil, err
		}
		sources[i] = source{id: id, rate: rate}
		m.Sources = append(m.Sources, id)
	}
	// Each week every source publishes, and every person reads what is older than ten days, saves a few and keeps some.
	weeks := (plan.Days + 6) / 7
	keepEach := float64(plan.Kept) / float64(weeks)
	for week := range weeks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		from := start.Add(time.Duration(week) * 7 * 24 * time.Hour)
		to := from.Add(7 * 24 * time.Hour)
		if to.After(end) {
			to = end
		}
		for i := range sources {
			src := &sources[i]
			n := poisson(r, src.rate*to.Sub(from).Hours()/24)
			if n == 0 {
				continue
			}
			items := make([]store.NewItem, n)
			for j := range items {
				src.n++
				items[j] = w.article(fmt.Sprintf("%s-%d", src.id, src.n), from.Add(time.Duration(r.Int64N(int64(to.Sub(from))))))
				items[j].URL = fmt.Sprintf("https://source%03d.example.com/%d", i, src.n)
			}
			added, err := addItems(ctx, p, src.id, items, to)
			if err != nil {
				return nil, err
			}
			m.Published += added
		}
		if err := aWeekOfReading(ctx, p, r, w, m, start, to, keepEach); err != nil {
			return nil, err
		}
		if progress != nil && (week%8 == 7 || week == weeks-1) {
			progress(fmt.Sprintf("week %d of %d: %d articles published, %d kept, %s", week+1, weeks, m.Published, m.Kept, time.Since(began).Round(time.Second)))
		}
	}
	m.Took = time.Since(began)
	return m, nil
}

// aWeekOfReading is what the person does at the end of a week: reads what is older than ten days, saves a few,
// keeps some with highlights.
func aWeekOfReading(ctx context.Context, p person, r *rand.Rand, w *words, m *Made, start, to time.Time, keepEach float64) error {
	read := to.Add(-10 * 24 * time.Hour)
	if read.After(start) {
		if err := readUpTo(ctx, p, read, to); err != nil {
			return err
		}
	}
	recent, err := list(ctx, p, true, to, time.Time{}, 200)
	if err != nil {
		return err
	}
	if len(recent) == 0 {
		return nil
	}
	yes := true
	for range 2 {
		it := recent[r.IntN(len(recent))]
		if err := setState(ctx, p, it.ID, nil, &yes, to); err != nil {
			return err
		}
	}
	n := int(keepEach)
	if r.Float64() < keepEach-float64(n) {
		n++
	}
	for range n {
		it, err := item(ctx, p, recent[r.IntN(len(recent))].ID)
		if err != nil {
			return err
		}
		text := w.plain(it.Content)
		k, err := keep(ctx, p, it, text, w.category(), "person", to)
		if err != nil {
			return fmt.Errorf("keeping: %w", err)
		}
		m.Kept++
		for range r.IntN(3) {
			paragraphs := strings.Split(strings.TrimSpace(text), "\n\n")
			sentences := strings.SplitAfter(paragraphs[r.IntN(len(paragraphs))], ". ")
			quote := strings.TrimSpace(sentences[r.IntN(len(sentences))])
			if err := addMark(ctx, p, k, quote, w.sentence(10), to); err != nil {
				return fmt.Errorf("highlighting %q: %w", quote, err)
			}
			m.Marks++
		}
	}
	return nil
}

// readUpTo marks read what the person has unread published before when, as a reader who goes through the list does.
func readUpTo(ctx context.Context, p person, when, now time.Time) error {
	for {
		unread, err := list(ctx, p, true, now, when, 200)
		if err != nil || len(unread) == 0 {
			return err
		}
		for _, it := range unread {
			yes := true
			if err := setState(ctx, p, it.ID, &yes, nil, now); err != nil {
				return err
			}
		}
	}
}

func poisson(r *rand.Rand, mean float64) int {
	if mean > 30 { // normal approximation
		return max(0, int(mean+math.Sqrt(mean)*r.NormFloat64()+0.5))
	}
	l, k, p := math.Exp(-mean), 0, 1.0
	for {
		p *= r.Float64()
		if p <= l {
			return k
		}
		k++
	}
}

// words makes text with the shape of real text: a few words very often, most words rarely (Zipf), in sentences and
// paragraphs of varying length, in English and Italian.
type words struct {
	r      *rand.Rand
	all    []string
	zipf   *rand.Zipf
	common []string
}

// Common words of both languages come first, so they are the most frequent, as in real text.
var seedWords = strings.Fields(`the of and to in a is that for it as with was on be by this are from or at an not have
	il di e la che per un in non una sono del con le si da della alla ai dei nel come più anche ma
`)

// topics are words a rule looks for, and the names of categories.
var topics = strings.Fields(`data model server privacy energy climate election market city school music health science europe
	italia governo mercato città scuola musica salute scienza ricerca lavoro tecnologia sicurezza`)

func newWords(r *rand.Rand) *words {
	w := &words{r: r, all: append(append([]string(nil), seedWords...), topics...), common: topics}
	syllables := strings.Fields("ka ri to ne sa lo mi ve da pu ro ta si no le ga fe bi co zu tra ste pro con dis ment ion ast")
	for len(w.all) < 40000 {
		n := 2 + r.IntN(3)
		var b strings.Builder
		for range n {
			b.WriteString(syllables[r.IntN(len(syllables))])
		}
		w.all = append(w.all, b.String())
	}
	w.zipf = rand.NewZipf(r, 1.07, 2, uint64(len(w.all)-1)) // #nosec G115 -- 40,000 words
	return w
}

func (w *words) word() string { return w.all[w.zipf.Uint64()] }

func (w *words) sentence(n int) string {
	parts := make([]string, n)
	for i := range parts {
		parts[i] = w.word()
	}
	s := strings.Join(parts, " ")
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

// article is one article: a title, and a full text of about 4,000 characters, a few up to 30,000.
func (w *words) article(guid string, published time.Time) store.NewItem {
	title := w.sentence(5 + w.r.IntN(8))
	title = strings.TrimSuffix(title, ".")
	if w.r.Float64() < 0.2 { // some titles are about what a rule looks for
		title += " " + w.common[w.r.IntN(len(w.common))]
	}
	size := int(math.Exp(8.2 + 0.7*w.r.NormFloat64()))
	size = min(max(size, 300), 30000)
	var html, plain strings.Builder
	for plain.Len() < size {
		var p strings.Builder
		for range 2 + w.r.IntN(5) {
			if p.Len() > 0 {
				p.WriteByte(' ')
			}
			p.WriteString(w.sentence(6 + w.r.IntN(16)))
		}
		html.WriteString("<p>" + p.String() + "</p>")
		plain.WriteString(p.String() + "\n\n")
	}
	text := plain.String()
	return store.NewItem{GUID: guid, Title: title, Author: "Author " + w.word(), Content: html.String(),
		Summary: text[:min(len(text), 280)], Text: text, Published: published}
}

func (w *words) plain(html string) string {
	return strings.NewReplacer("<p>", "", "</p>", "\n\n").Replace(html)
}

func (w *words) category() string {
	tops := []string{"Work", "Ideas", "Science", "Politics", "Reading", "Tools"}
	top := tops[w.r.IntN(len(tops))]
	if w.r.Float64() < 0.5 {
		return top
	}
	return top + "/" + w.common[w.r.IntN(len(w.common))]
}
