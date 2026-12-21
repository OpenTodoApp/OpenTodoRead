package server

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/embed"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Asking the memory what a person knows of a subject, and what they already know of an article (OpenSpec change
// memory-ask). It works by words and vectors alone; an AI, when asked, writes a cited answer from what was kept.
func (s *Server) askRoutes() {
	s.handle("POST /api/v1/memory/ask", signedIn, s.askMemory)
	s.handle("GET /api/v1/items/{id}/known", signedIn, s.knownOfItem)
}

const (
	knownMost  = 12 // kept things in a dossier
	quotesMost = 12 // highlights in a dossier
	freshMost  = 4  // new articles that speak of it
	knownNear  = 3  // kept things close to an article
)

var errSubject = &failure{http.StatusBadRequest, "subject", "Name a subject of up to 200 characters."}

// keptCited is a kept thing an answer cites, by its number.
type keptCited struct {
	N      int    `json:"n"`
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
}

// dossier is what a person knows of a subject.
type dossier struct {
	Subject string `json:"subject"`
	// Kept are the kept things that speak of it, best first, without their content.
	Kept []store.Kept `json:"kept"`
	// Quotes are the highlights in them, those with the subject's words first, then those with a note.
	Quotes     []store.Mark     `json:"quotes"`
	Categories []store.Category `json:"categories"`
	Counts     struct {
		Kept   int `json:"kept"`
		Quotes int `json:"quotes"`
		Notes  int `json:"notes"`
	} `json:"counts"`
	First *time.Time `json:"first,omitempty"`
	Last  *time.Time `json:"last,omitempty"`
	// Fresh are articles of the last days that speak of it and are not kept.
	Fresh []itemView `json:"fresh"`
	// AI says that an answer can be asked for.
	AI     bool        `json:"ai"`
	Answer string      `json:"answer,omitempty"`
	Cited  []keptCited `json:"cited,omitempty"`
	words  []string    // of the subject, to find it in highlights
}

// subjectWords are the words of a subject worth finding: of three letters or more.
func subjectWords(subject string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(subject), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if len([]rune(w)) >= 3 {
			out = append(out, w)
		}
	}
	return out
}

func cleanSubject(raw string) (string, error) {
	subject := strings.Join(strings.Fields(raw), " ")
	if subject == "" || len([]rune(subject)) > 200 {
		return "", errSubject
	}
	return subject, nil
}

// keptByWords finds kept things with all the subject's words, or, when none has them all, with any of its longer ones.
func (s *Server) keptByWords(ctx context.Context, userID, subject string) ([]int64, error) {
	list, err := s.Store.Memory(ctx, store.MemoryQuery{UserID: userID, Search: subject, Limit: 30})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		if words := subjectWords(subject); len(words) > 0 {
			if list, err = s.Store.Memory(ctx, store.MemoryQuery{UserID: userID, Search: strings.Join(words, " "), AnyWord: true, Limit: 30}); err != nil {
				return nil, err
			}
		}
	}
	ids := make([]int64, len(list))
	for i, k := range list {
		ids[i] = k.ID
	}
	return ids, nil
}

// keptByVector finds kept things whose vector is close to the subject's, best first.
func (s *Server) keptByVector(ctx context.Context, userID, subject string) ([]int64, error) {
	e := s.embedder(ctx)
	kept, err := s.Store.KeptVectors(ctx, userID, e.Name())
	if err != nil || len(kept) == 0 {
		return nil, err
	}
	ectx, cancel := context.WithTimeout(ctx, 30*time.Second)
	q, err := e.Embed(ectx, []string{subject})
	cancel()
	if err != nil {
		s.Log.Warn("a subject's vector", "error", err)
		return nil, nil
	}
	type scored struct {
		id    int64
		score float32
	}
	// A subject is short: it is compared with half the threshold of two articles.
	var best []scored
	for _, k := range kept {
		if d := embed.Dot(q[0], embed.Decode(k.Vec)); d >= e.Threshold()/2 {
			best = append(best, scored{k.ID, d})
		}
	}
	sort.SliceStable(best, func(i, j int) bool { return best[i].score > best[j].score })
	ids := make([]int64, 0, min(30, len(best)))
	for _, b := range best[:min(30, len(best))] {
		ids = append(ids, b.id)
	}
	return ids, nil
}

// fuseIDs merges ranked lists of ids by reciprocal rank fusion, as fuse does for articles.
func fuseIDs(limit int, lists ...[]int64) []int64 {
	score := map[int64]float64{}
	var order []int64
	for _, list := range lists {
		for rank, id := range list {
			if _, ok := score[id]; !ok {
				order = append(order, id)
			}
			score[id] += 1 / float64(60+rank+1)
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return score[order[i]] > score[order[j]] })
	return order[:min(limit, len(order))]
}

// knownOf gathers what a person kept about a subject.
func (s *Server) knownOf(ctx context.Context, userID, subject string) (*dossier, error) {
	d := &dossier{Subject: subject, Kept: []store.Kept{}, Quotes: []store.Mark{}, Categories: []store.Category{},
		Fresh: []itemView{}, words: subjectWords(subject)}
	byWords, err := s.keptByWords(ctx, userID, subject)
	if err != nil {
		return nil, err
	}
	byVector, err := s.keptByVector(ctx, userID, subject)
	if err != nil {
		return nil, err
	}
	ids := fuseIDs(knownMost, byWords, byVector)
	kept := map[int64]bool{}
	categories := map[string]int{}
	for _, id := range ids {
		k, err := s.Store.KeptOne(ctx, userID, id)
		if errors.Is(err, store.ErrNotFound) {
			continue
		} else if err != nil {
			return nil, err
		}
		k.Content, k.Marks = "", []store.Mark{}
		d.Kept = append(d.Kept, *k)
		kept[k.ItemID] = true
		if k.Category != "" {
			categories[k.Category]++
		}
		if k.Note != "" {
			d.Counts.Notes++
		}
		at := k.KeptAt.UTC()
		if d.First == nil || at.Before(*d.First) {
			d.First = &at
		}
		if d.Last == nil || at.After(*d.Last) {
			d.Last = &at
		}
	}
	d.Counts.Kept = len(d.Kept)
	for path, n := range categories {
		d.Categories = append(d.Categories, store.Category{Path: path, N: n})
	}
	sort.Slice(d.Categories, func(i, j int) bool {
		a, b := d.Categories[i], d.Categories[j]
		return a.N > b.N || (a.N == b.N && a.Path < b.Path)
	})
	marks, err := s.Store.MarksOf(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	d.Counts.Quotes = len(marks)
	for _, m := range marks {
		if m.Note != "" {
			d.Counts.Notes++
		}
	}
	d.Quotes = rankQuotes(marks, d.words)[:min(quotesMost, len(marks))]
	if len(d.Quotes) == 0 {
		d.Quotes = []store.Mark{}
	}
	fresh, err := s.material(ctx, userID, subject, 2*freshMost)
	if err != nil {
		return nil, err
	}
	for i := range fresh {
		if kept[fresh[i].ID] || fresh[i].Kept != 0 || len(d.Fresh) == freshMost {
			continue
		}
		view := itemOf(&fresh[i])
		view.Content = ""
		d.Fresh = append(d.Fresh, view)
	}
	_, d.AI, err = s.loadAI(ctx)
	return d, err
}

// rankQuotes puts first the highlights whose words or note have the subject's words, then those with a note, keeping
// their order otherwise.
func rankQuotes(marks []store.Mark, words []string) []store.Mark {
	rank := func(m store.Mark) int {
		text := strings.ToLower(m.Quote + " " + m.Note)
		for _, w := range words {
			if strings.Contains(text, w) {
				return 0
			}
		}
		if m.Note != "" {
			return 1
		}
		return 2
	}
	out := append([]store.Mark(nil), marks...)
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) < rank(out[j]) })
	return out
}

// answerFrom asks the AI for a short answer written only from what was kept, citing each kept thing by its number.
func (s *Server) answerFrom(ctx context.Context, m ai.Model, userID string, d *dossier, language string) error {
	ids := make([]int64, len(d.Kept))
	for i, k := range d.Kept {
		ids[i] = k.ID
	}
	texts, err := s.Store.KeptPlain(ctx, userID, ids)
	if err != nil {
		return err
	}
	marks, err := s.Store.MarksOf(ctx, userID, ids)
	if err != nil {
		return err
	}
	byKept := map[int64][]store.Mark{}
	for _, mk := range marks {
		byKept[mk.Kept] = append(byKept[mk.Kept], mk)
	}
	var data strings.Builder
	sources := make([]keptCited, len(d.Kept))
	for i, k := range d.Kept {
		sources[i] = keptCited{N: i + 1, ID: k.ID, Title: k.Title, Source: k.Source}
		fmt.Fprintf(&data, "<article n=\"%d\" source=\"%s\" kept=\"%s\">\n<title>%s</title>\n", i+1,
			html.EscapeString(k.Source), k.KeptAt.UTC().Format("2006-01-02"), html.EscapeString(k.Title))
		if k.Note != "" {
			fmt.Fprintf(&data, "<their-note>%s</their-note>\n", html.EscapeString(k.Note))
		}
		for _, mk := range byKept[k.ID] {
			fmt.Fprintf(&data, "<their-highlight>%s</their-highlight>\n", html.EscapeString(mk.Quote))
			if mk.Note != "" {
				fmt.Fprintf(&data, "<their-note>%s</their-note>\n", html.EscapeString(mk.Note))
			}
		}
		fmt.Fprintf(&data, "%s\n</article>\n", html.EscapeString(truncate(texts[k.ID], 2000)))
	}
	answer, err := s.complete(ctx, m, ai.Prompt{
		System: "You tell a person what they already know of a subject, using only the articles they kept for good, " +
			"with their own highlights and notes. Their notes and highlights matter most: say what they thought first, " +
			"then what the articles add. Cite every claim with the number of its article in square brackets, such as " +
			"[2]. If the articles do not speak of the subject, say so in one sentence. Be brief: two short paragraphs " +
			"at most, plain text without headings. Answer in " + languageName[lang(language)] + ".",
		Data: data.String(),
		Ask:  "Subject: " + d.Subject,
		Task: ai.TaskAsk,
	})
	if err != nil {
		return err
	}
	d.Answer, d.Cited = answer, []keptCited{}
	n := map[int]bool{}
	for _, c := range citation.FindAllStringSubmatch(answer, -1) {
		i, _ := strconv.Atoi(c[1])
		n[i] = true
	}
	for _, src := range sources {
		if n[src.N] {
			d.Cited = append(d.Cited, src)
		}
	}
	return nil
}

// whatIKnow is asking the memory, for the API and MCP: answer asks for the AI's answer too.
func (s *Server) whatIKnow(ctx context.Context, v *visitor, rawSubject string, answer bool, language string) (*dossier, error) {
	subject, err := cleanSubject(rawSubject)
	if err != nil {
		return nil, err
	}
	var m ai.Model
	if answer { // asked before gathering, so that no AI answers at once and a limit is counted once
		if m, _, err = s.model(ctx, v); err != nil {
			return nil, err
		}
	}
	d, err := s.knownOf(ctx, v.user.ID, subject)
	if err != nil {
		return nil, err
	}
	if answer && len(d.Kept) > 0 {
		if err := s.answerFrom(ctx, m, v.user.ID, d, language); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func (s *Server) askMemory(w http.ResponseWriter, r *http.Request, v *visitor) error {
	var in struct {
		Subject string `json:"subject"`
		Answer  bool   `json:"answer"`
		Lang    string `json:"lang"`
	}
	if err := read(r, &in); err != nil {
		return err
	}
	d, err := s.whatIKnow(r.Context(), v, in.Subject, in.Answer, in.Lang)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, d)
	return nil
}

// knownOfArticle are the kept things closest to an article, other than itself, each with its highlights.
func (s *Server) knownOfArticle(ctx context.Context, userID string, id int64) ([]store.Kept, error) {
	if _, err := s.Store.Item(ctx, userID, id); err != nil {
		return nil, memoryErr(err)
	}
	out := []store.Kept{}
	e := s.embedder(ctx)
	vec, err := s.itemVector(ctx, e, id)
	if err != nil || vec == nil {
		return out, err
	}
	kept, err := s.Store.KeptVectors(ctx, userID, e.Name())
	if err != nil {
		return nil, err
	}
	type scored struct {
		id    int64
		score float32
	}
	var best []scored
	for _, k := range kept {
		if k.ItemID == id {
			continue
		}
		if d := embed.Dot(vec, embed.Decode(k.Vec)); d >= near(e) {
			best = append(best, scored{k.ID, d})
		}
	}
	sort.SliceStable(best, func(i, j int) bool { return best[i].score > best[j].score })
	for _, b := range best[:min(knownNear, len(best))] {
		k, err := s.Store.KeptOne(ctx, userID, b.id)
		if err != nil {
			return nil, err
		}
		k.Content = ""
		out = append(out, *k)
	}
	return out, nil
}

func (s *Server) knownOfItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	known, err := s.knownOfArticle(r.Context(), v.user.ID, id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"known": known})
	return nil
}
