package server

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/content"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// The tagger reads new articles for who and what they are about, when the owner turned it on. It reads only articles
// of the last days, a batch at a time, so that a first run on many sources does not spend much. The same turn puts new
// articles in collections (collect.go), and reads them for the rules that ask what they are about (rulewords.go).
const (
	tagEvery = 15 * time.Minute
	tagDays  = 3
	tagBatch = 10
	tagMost  = 200 // articles in one pass
)

func (s *Server) wakeTagger() {
	select {
	case s.tagWake <- struct{}{}:
	default:
	}
}

func (s *Server) tagger(ctx context.Context) {
	tick := time.NewTicker(tagEvery)
	defer tick.Stop()
	for {
		if err := s.Observe.Run(ctx, jobTag, func(ctx context.Context) error { _, err := s.tagPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("tagging articles", "error", err)
		}
		if err := s.Observe.Run(ctx, jobCollect, func(ctx context.Context) error { _, err := s.collectPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("putting articles in collections", "error", err)
		}
		if err := s.Observe.Run(ctx, jobRules, func(ctx context.Context) error { _, err := s.rulesPass(ctx); return err }); err != nil && ctx.Err() == nil {
			s.Log.Warn("reading articles for rules", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.tagWake:
		}
	}
}

// tagPass tags what is waiting, and says how many articles it read.
func (s *Server) tagPass(ctx context.Context) (int, error) {
	c, ok, err := s.loadAI(ctx)
	if err != nil || !ok || !c.Tag {
		return 0, err
	}
	m, err := s.newModel(c)
	if err != nil {
		return 0, err
	}
	waiting, err := s.Store.Untagged(ctx, s.Now().Add(-tagDays*24*time.Hour), tagMost)
	if err != nil {
		return 0, err
	}
	done := 0
	for len(waiting) > 0 {
		batch := waiting[:min(tagBatch, len(waiting))]
		waiting = waiting[len(batch):]
		if err := s.tagBatch(ctx, m, c.Model, batch); err != nil {
			return done, err
		}
		done += len(batch)
	}
	if done > 0 {
		return done, s.Store.ForgetEntities(ctx)
	}
	return done, nil
}

type tags struct {
	N      int      `json:"n"`
	People []string `json:"people"`
	Orgs   []string `json:"orgs"`
	Places []string `json:"places"`
	Topics []string `json:"topics"`
}

const tagSystem = `You index articles of a feed reader. For each article, list who and what it is about: the people, the ` +
	`organisations (companies, institutions, parties, teams) and the places that matter to it, not those named in passing; ` +
	`at most 5 of each, each written exactly as in the article, in its fullest form there (“Ursula von der Leyen”, not “von der Leyen”). ` +
	`Add up to 3 topics: one or two lowercase words in the language of the article, general enough to group articles (“elections”, “intelligenza artificiale”). ` +
	`Answer with a JSON array only, no other text, one object per article: [{"n": 1, "people": [], "orgs": [], "places": [], "topics": []}]`

func (s *Server) tagBatch(ctx context.Context, m *ai.Model, model string, batch []store.ToTag) error {
	var data strings.Builder
	texts := make([]string, len(batch))
	for i, it := range batch {
		texts[i] = it.Title + "\n" + content.Text(it.Content, 2500)
		data.WriteString(ai.Article{N: i + 1, Title: it.Title, Text: content.Text(it.Content, 2500)}.String())
	}
	out, err := s.askModel(ctx, m, ai.Prompt{System: tagSystem, Data: data.String(), Ask: "Index the articles.", MaxTokens: 8000, Quick: true, Task: ai.TaskTag})
	if err != nil && !errors.Is(err, ai.ErrDeclined) {
		return err // the provider is down or the key is wrong: the articles wait for the next pass
	}
	var found []tags
	if start, end := strings.Index(out, "["), strings.LastIndex(out, "]"); start >= 0 && end > start {
		if err := json.Unmarshal([]byte(out[start:end+1]), &found); err != nil {
			s.Log.Warn("tagging articles: the model did not answer with JSON", "error", err)
		}
	}
	byN := map[int]tags{}
	for _, t := range found {
		byN[t.N] = t
	}
	// Every article of the batch is marked as read, found or not, so that one the model cannot read costs once.
	for i, it := range batch {
		if err := s.Store.SetEntities(ctx, it.ID, model, entitiesOf(byN[i+1], texts[i]), s.Now()); err != nil {
			return err
		}
	}
	return nil
}

// entitiesOf keeps the names the article really has; a topic need not be written in it.
func entitiesOf(t tags, text string) []store.Entity {
	var all []store.Entity
	add := func(kind string, names []string, most int, written bool) {
		n := 0
		for _, name := range names {
			name = strings.TrimSpace(name)
			if n == most || len([]rune(name)) < 2 || len([]rune(name)) > 60 || (written && !store.Mentions(text, name)) {
				continue
			}
			if kind == store.Topic {
				name = strings.ToLower(name)
			}
			all = append(all, store.Entity{Kind: kind, Name: name})
			n++
		}
	}
	add(store.Person, t.People, 5, true)
	add(store.Org, t.Orgs, 5, true)
	add(store.Place, t.Places, 5, true)
	add(store.Topic, t.Topics, 3, false)
	return all
}
