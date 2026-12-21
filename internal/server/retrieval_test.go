package server

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/ai"
	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
	"github.com/OpenTodoApp/OpenTodoRead/internal/vindex"
)

// The retrieval evaluation: articles and questions written for it (testdata/retrieval), searched the way the app
// searches, and measured. Questions in the memory are answered as the dossier answers them (findKept), the others as
// questions to the AI find their material (material). A question that should find nothing (kind nothing) scores 1
// when nothing is found, 0 otherwise. It fails when a measure falls below its floor in
// testdata/retrieval/floor.json, so search can only get better.
//
// OTR_EVAL_EMBED_URL and OTR_EVAL_EMBED_MODEL measure an embedding model instead (an Ollama, for example:
// http://localhost:11434/v1 and embeddinggemma); its floors are under its name. OTR_EVAL_OUT writes the table there
// as Markdown.

type evalDoc struct {
	Key, Lang, Title, Text string
	Days                   int
	Kept                   bool
}

type evalQuery struct {
	Q, In, Kind string
	Want        []string
}

// evalScore is the mean of measures over questions.
type evalScore struct {
	N               int
	Hit1, Recall5   float64
	Recall10, MRR10 float64
}

func (e *evalScore) add(got []string, want []string) {
	if len(want) == 0 {
		// Nothing should be found: the measures say whether nothing was.
		e.N++
		if len(got) == 0 {
			e.Hit1++
			e.Recall5++
			e.Recall10++
			e.MRR10++
		}
		return
	}
	wanted := map[string]bool{}
	for _, w := range want {
		wanted[w] = true
	}
	found5, found10, first := 0, 0, 0
	for i, k := range got[:min(10, len(got))] {
		if !wanted[k] {
			continue
		}
		if first == 0 {
			first = i + 1
		}
		found10++
		if i < 5 {
			found5++
		}
	}
	e.N++
	if first == 1 {
		e.Hit1++
	}
	e.Recall5 += float64(found5) / float64(len(want))
	e.Recall10 += float64(found10) / float64(len(want))
	if first > 0 {
		e.MRR10 += 1 / float64(first)
	}
}

func (e evalScore) mean() evalScore {
	if e.N == 0 {
		return e
	}
	n := float64(e.N)
	return evalScore{e.N, e.Hit1 / n, e.Recall5 / n, e.Recall10 / n, e.MRR10 / n}
}

func readEval(t *testing.T) ([]evalDoc, []evalQuery) {
	t.Helper()
	var c struct{ Docs []evalDoc }
	var q struct{ Queries []evalQuery }
	for name, into := range map[string]any{"corpus": &c, "queries": &q} {
		raw, err := os.ReadFile("testdata/retrieval/" + name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, into); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	return c.Docs, q.Queries
}

// TestRetrievalQuality measures search twice: with the exact scan the index uses below vindex.GraphFrom vectors, and
// with the graph it uses above. Both must reach the floors.
func TestRetrievalQuality(t *testing.T) {
	if testing.Short() {
		t.Skip("the evaluation is not short")
	}
	t.Run("scan", func(t *testing.T) { retrievalQuality(t, false) })
	t.Run("graph", func(t *testing.T) {
		defer func(from int) { vindex.GraphFrom = from }(vindex.GraphFrom)
		vindex.GraphFrom = 1
		retrievalQuality(t, true)
	})
}

func retrievalQuality(t *testing.T, graph bool) {
	docs, queries := readEval(t)
	s := newServer(t, "http://localhost:8080", false)
	ctx := t.Context()
	now := s.Now()
	user, err := s.Store.SetupOwner(ctx, "a@example.com", "A", "a long password", now)
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.Store.Subscribe(ctx, user.ID, "https://example.com/feed", "Eval", "https://example.com", "", now)
	if err != nil {
		t.Fatal(err)
	}
	var items []store.NewItem
	for _, d := range docs {
		html := "<p>" + strings.ReplaceAll(d.Text, "\n\n", "</p><p>") + "</p>"
		items = append(items, store.NewItem{GUID: d.Key, URL: "https://example.com/" + d.Key, Title: d.Title, Content: html,
			Summary: d.Text[:min(200, len(d.Text))], Text: d.Text, Published: now.Add(-time.Duration(d.Days) * 24 * time.Hour)})
	}
	if _, err := s.Store.AddItems(ctx, src.ID, items, now); err != nil {
		t.Fatal(err)
	}
	keyOfItem, keyOfKept := map[int64]string{}, map[int64]string{}
	list, err := s.Store.Items(ctx, store.Query{UserID: user.ID, Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	byGUID := map[string]string{}
	for _, d := range docs {
		byGUID["https://example.com/"+d.Key] = d.Key
	}
	for _, it := range list {
		keyOfItem[it.ID] = byGUID[it.URL]
	}
	if len(keyOfItem) != len(docs) {
		t.Fatalf("%d articles of %d", len(keyOfItem), len(docs))
	}
	for id, key := range keyOfItem {
		for _, d := range docs {
			if d.Key != key || !d.Kept {
				continue
			}
			it, err := s.Store.Item(ctx, user.ID, id)
			if err != nil {
				t.Fatal(err)
			}
			k, err := s.Store.Keep(ctx, user.ID, it, d.Text, "", "person", now)
			if err != nil {
				t.Fatal(err)
			}
			keyOfKept[k.ID] = key
		}
	}

	if url, model := os.Getenv("OTR_EVAL_EMBED_URL"), os.Getenv("OTR_EVAL_EMBED_MODEL"); url != "" {
		if err := s.saveAI(ctx, ai.Config{Provider: ai.Compatible, BaseURL: url, Model: model, EmbedModel: model}); err != nil {
			t.Fatal(err)
		}
	}
	name := s.embedder(ctx).Name()
	for range 20 { // until nothing is left to embed
		n, err := s.vectorPass(ctx)
		if err != nil {
			t.Fatal(err)
		}
		m, err := s.memoryPass(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 && m == 0 {
			break
		}
	}
	if graph {
		for _, index := range []vindex.Index{s.vecs.index, s.kept.index} {
			m := index.(*vindex.Memory)
			m.Tidy()
			m.Wait()
			if _, _, built := m.Stats(); !built {
				t.Fatal("no graph")
			}
		}
	}

	scores := map[string]*evalScore{}
	score := func(k string) *evalScore {
		if scores[k] == nil {
			scores[k] = &evalScore{}
		}
		return scores[k]
	}
	var misses []string
	for _, q := range queries {
		var got []string
		switch q.In {
		case "memory":
			ids, err := s.findKept(ctx, user.ID, q.Q, 10)
			if err != nil {
				t.Fatal(err)
			}
			for _, id := range ids {
				got = append(got, keyOfKept[id])
			}
		case "articles":
			found, err := s.material(ctx, user.ID, q.Q, 10)
			if err != nil {
				t.Fatal(err)
			}
			for _, it := range found {
				got = append(got, keyOfItem[it.ID])
			}
		default:
			t.Fatalf("%q: in %q", q.Q, q.In)
		}
		for _, k := range []string{"all", q.In, q.Kind} {
			if q.Kind == "nothing" && k != q.Kind {
				continue // a question that should find nothing is measured on its own
			}
			score(k).add(got, q.Want)
		}
		if one := (&evalScore{}); true {
			one.add(got, q.Want)
			if one.Recall5 < 1 {
				misses = append(misses, fmt.Sprintf("%s %q want %v got %v", q.Kind, q.Q, q.Want, got[:min(5, len(got))]))
			}
		}
	}

	var table strings.Builder
	how := "exact scan"
	if graph {
		how = "graph"
	}
	fmt.Fprintf(&table, "Retrieval with %s (%s), %d articles, %d questions\n\n", name, how, len(docs), len(queries))
	table.WriteString("| | questions | hit@1 | recall@5 | recall@10 | MRR@10 |\n|---|---:|---:|---:|---:|---:|\n")
	keys := make([]string, 0, len(scores))
	for k := range scores {
		keys = append(keys, k)
	}
	order := map[string]int{"all": 0, "memory": 1, "articles": 2}
	sort.Slice(keys, func(i, j int) bool {
		oi, iok := order[keys[i]]
		oj, jok := order[keys[j]]
		if iok != jok {
			return iok
		}
		if iok {
			return oi < oj
		}
		return keys[i] < keys[j]
	})
	for _, k := range keys {
		m := scores[k].mean()
		fmt.Fprintf(&table, "| %s | %d | %.2f | %.2f | %.2f | %.2f |\n", k, m.N, m.Hit1, m.Recall5, m.Recall10, m.MRR10)
	}
	t.Log("\n" + table.String())
	if testing.Verbose() {
		t.Log("missed in the first five:\n" + strings.Join(misses, "\n"))
	}
	if out := os.Getenv("OTR_EVAL_OUT"); out != "" && !graph {
		if err := os.WriteFile(out, []byte(table.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	raw, err := os.ReadFile("testdata/retrieval/floor.json")
	if err != nil {
		t.Fatal(err)
	}
	var floors map[string]map[string]evalScore
	if err := json.Unmarshal(raw, &floors); err != nil {
		t.Fatal(err)
	}
	for k, floor := range floors[name] {
		m := scores[k].mean()
		if m.Recall5 < floor.Recall5 || m.MRR10 < floor.MRR10 {
			t.Errorf("%s: recall@5 %.2f (floor %.2f), MRR@10 %.2f (floor %.2f)", k, m.Recall5, floor.Recall5, m.MRR10, floor.MRR10)
		}
	}
}
