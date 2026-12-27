package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"html"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// The AI puts articles in the person's collections (OpenSpec: collections). New articles in none are read a batch at a
// time when the owner turned it on, and any article when asked. The model picks among the collections there are; the
// server, not the model, holds a new one to being rare.
const (
	collectBatch = 20
	collectText  = 800 // characters of each article: enough to tell its subject
	// collectEach is how many collections the AI puts one article in, at most.
	collectEach = 2
	// newNeeds is how many articles of a batch must ask for the same new collection.
	newNeeds = 2
	// newADay is how many collections the AI makes in a day, at most.
	newADay = 2
	// shelfMost is how many collections the model is told of.
	shelfMost = 100
	// labelMost is how long the name of a collection is, at most, in characters: a question fits. aiLabelMost is the
	// same for one the AI makes, in bytes.
	labelMost   = 200
	aiLabelMost = 40
)

func (s *Server) collectRoutes() {
	s.handle("POST /api/v1/items/{id}/ai-labels", signedIn, s.patiently(s.collectItem))
	s.handle("DELETE /api/v1/items/{id}/ai-labels", signedIn, s.uncollectItem)
	s.handle("POST /api/v1/labels/{label}/keep", signedIn, s.keepLabel)
}

// collectPass puts what is waiting in collections, and says how many articles it read.
func (s *Server) collectPass(ctx context.Context) (int, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil || !ok || !c.Collect {
		return 0, err
	}
	m, err := s.newModel(c)
	if err != nil {
		return 0, err
	}
	waiting, err := s.Store.Uncollected(ctx, s.Now().Add(-tagDays*24*time.Hour), tagMost)
	if err != nil {
		return 0, err
	}
	done := 0
	for batch := range slices.Chunk(waiting, collectBatch) {
		if err := s.collect(ctx, m, batch, newNeeds); err != nil {
			return done, err
		}
		done += len(batch)
	}
	return done, nil
}

const collectSystem = `You put the articles of a feed reader in the person's collections. A collection holds articles on one ` +
	`subject; the titles listed with each show what the person means by it. For each article choose the collections it clearly ` +
	`belongs in: usually one, at most 2, written exactly as listed. Leave the list empty when none clearly fits; many articles ` +
	`belong in none. Never choose a collection whose name says when or how to read rather than a subject (“Weekend”, “To read”). ` +
	`Only in rare cases propose a new collection, in "new": when no collection fits and the subject is one the person will clearly ` +
	`meet again and again. Its name is one or two words, in the language of their collections (or of the articles, when they have none), ` +
	`and the same for every article on that subject. ` +
	`Answer with a JSON array only, no other text, one object per article: [{"n": 1, "collections": [], "new": ""}]`

// collect asks the model where the articles of a batch belong and puts them there. A new collection is made only when
// at least needs of them ask for it.
func (s *Server) collect(ctx context.Context, m *ai.Model, batch []store.ToTag, needs int) error {
	shelf, err := s.Store.Shelf(ctx, s.Now().Add(-24*time.Hour))
	if err != nil {
		return err
	}
	shelf.Collections = shelf.Collections[:min(shelfMost, len(shelf.Collections))]
	var data strings.Builder
	for _, c := range shelf.Collections {
		data.WriteString(ai.Collection{Name: c.Label, Titles: c.Titles}.String())
	}
	for i, it := range batch {
		data.WriteString(ai.Article{N: i + 1, Title: it.Title, Text: content.Text(it.Content, collectText)}.String())
	}
	out, err := s.askModel(ctx, m, ai.Prompt{System: collectSystem, Data: data.String(), Ask: "Put the articles in collections.",
		MaxTokens: 8000, Quick: true, Task: ai.TaskCollect})
	if err != nil && !errors.Is(err, ai.ErrDeclined) {
		return err // the provider is down or the key is wrong: the articles wait for the next pass
	}
	var found []collected
	if start, end := strings.Index(out, "["), strings.LastIndex(out, "]"); start >= 0 && end > start {
		if err := json.Unmarshal([]byte(out[start:end+1]), &found); err != nil {
			s.Log.Warn("putting articles in collections: the model did not answer with JSON", "error", err)
		}
	}
	chosen, made := placeIn(shelf, batch, found, needs)
	return s.Store.Collect(ctx, chosen, made, s.Now())
}

// collected is the model's answer for one article.
type collected struct {
	N           int      `json:"n"`
	Collections []string `json:"collections"`
	New         string   `json:"new"`
}

// placeIn turns the model's answer into the collections of each article of the batch, every article named, and the
// collection to make, if any. What is not on the shelf is left out, unless it is the new collection most articles ask
// for: at least needs of them, never one the person emptied before, and at most newADay in a day.
func placeIn(shelf *store.Shelf, batch []store.ToTag, found []collected, needs int) (chosen map[int64][]string, made string) {
	names := map[string]string{} // folded, to how the person writes it
	for _, c := range shelf.Collections {
		names[words.Fold(c.Label)] = c.Label
	}
	refused := map[string]bool{}
	for _, r := range shelf.Refused {
		refused[words.Fold(r)] = true
	}
	chosen = map[int64][]string{}
	for _, it := range batch {
		chosen[it.ID] = nil
	}
	asks := map[string][]int64{} // folded name of a new collection, to the articles that ask for it
	called := map[string]string{}
	put := func(id int64, label string) {
		if len(chosen[id]) < collectEach && !slices.Contains(chosen[id], label) {
			chosen[id] = append(chosen[id], label)
		}
	}
	for _, f := range found {
		if f.N < 1 || f.N > len(batch) {
			continue
		}
		id := batch[f.N-1].ID
		for _, name := range f.Collections {
			if label, ok := names[words.Fold(strings.TrimSpace(html.UnescapeString(name)))]; ok {
				put(id, label)
			}
		}
		name, ok := newLabel(f.New)
		if !ok {
			continue
		}
		key := words.Fold(name)
		if label, ok := names[key]; ok { // it is not new after all
			put(id, label)
		} else if !refused[key] && len(chosen[id]) == 0 && !slices.Contains(asks[key], id) {
			asks[key] = append(asks[key], id)
			called[key] = cmp.Or(called[key], name)
		}
	}
	if shelf.Made >= newADay {
		return chosen, ""
	}
	best := ""
	for key, ids := range asks { // the most asked for; between equals the first by name, so that the choice is stable
		if len(ids) >= needs && (best == "" || len(ids) > len(asks[best]) || len(ids) == len(asks[best]) && key < best) {
			best = key
		}
	}
	for _, id := range asks[best] {
		put(id, called[best])
	}
	return chosen, called[best]
}

// newLabel cleans the name the model gives a new collection, and says whether it can be one.
func newLabel(name string) (string, bool) {
	name = strings.Join(strings.Fields(html.UnescapeString(name)), " ")
	ok := len(name) <= aiLabelMost && len([]rune(name)) >= 2 && !strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) })
	return name, ok
}

// collectOne asks the AI, now, which collections an article belongs in, and answers with those it put it in. Asked for
// one article, a new collection needs no other.
func (s *Server) collectOne(ctx context.Context, v *visitor, id int64) ([]store.AILabel, error) {
	it, err := s.Store.Item(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, errNotFound
	} else if err != nil {
		return nil, err
	}
	m, _, err := s.model(ctx, v)
	if err != nil {
		return nil, err
	}
	text := it.Content
	if text == "" {
		text = it.Summary
	}
	if err := s.collect(ctx, m, []store.ToTag{{ID: it.ID, Title: it.Title, Content: text}}, 1); err != nil {
		s.Log.Warn("ai", "err", err)
		return nil, errAI
	}
	if it, err = s.Store.Item(ctx, id); err != nil {
		return nil, err
	}
	return it.AILabels, nil
}

func (s *Server) collectItem(w http.ResponseWriter, r *http.Request, v *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	labels, err := s.collectOne(r.Context(), v, id)
	if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]any{"aiLabels": nonNil(labels)})
	return nil
}

func (s *Server) uncollectItem(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	id, err := itemID(r)
	if err != nil {
		return err
	}
	n, err := s.Store.RemoveAILabels(r.Context(), id, s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return errNotFound
	} else if err != nil {
		return err
	}
	s.answer(w, http.StatusOK, map[string]int{"removed": n})
	return nil
}

var errNotTemporary = &failure{http.StatusNotFound, "not_found", "There is no temporary collection with that name."}

func (s *Server) keepLabel(w http.ResponseWriter, r *http.Request, _ *visitor) error {
	err := s.Store.KeepLabel(r.Context(), r.PathValue("label"), s.Now())
	if errors.Is(err, store.ErrNotFound) {
		return errNotTemporary
	} else if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
