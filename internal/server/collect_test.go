package server

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

func TestCollect(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	model, calls, last := fakeModel(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	all := func(query string) []map[string]any {
		var out []map[string]any
		for _, it := range b.must(200, "GET", "/api/v1/items?show=all"+query, nil)["items"].([]any) {
			out = append(out, it.(map[string]any))
		}
		return out
	}
	labels := func() string {
		return fmt.Sprint(b.must(200, "GET", "/api/v1/labels", nil)["labels"])
	}
	var sqlite, mine, other string
	for _, it := range all("") {
		id := fmt.Sprint(it["id"])
		switch {
		case it["title"] == "Why SQLite is enough":
			sqlite = id
		case mine == "":
			mine = id
		default:
			other = id
		}
	}

	// Without an AI, or with collecting off, nothing is read; asking for one article says why.
	b.must(409, "POST", "/api/v1/items/"+sqlite+"/ai-labels", nil)
	ai := map[string]any{"provider": "compatible", "baseUrl": model.URL + "/v1", "model": "tiny", "key": "sk-test"}
	b.must(200, "PUT", "/api/v1/ai", ai)
	if n, err := s.collectPass(t.Context()); n != 0 || err != nil || calls.Load() != 0 {
		t.Fatalf("collecting off: %d %v %d calls", n, err, calls.Load())
	}

	// The person's collection is used as they write it; five articles ask for the same new one, which is temporary.
	// The article already in a collection is not read.
	b.must(204, "PUT", "/api/v1/items/"+mine+"/labels/Databases", nil)
	ai["collect"] = true
	if cfg := b.must(200, "PUT", "/api/v1/ai", ai); cfg["collect"] != true {
		t.Fatalf("config %v", cfg)
	}
	if n, err := s.collectPass(t.Context()); n != 6 || err != nil || calls.Load() != 1 {
		t.Fatalf("collecting: %d %v %d calls", n, err, calls.Load())
	}
	if sent := last.Load().(string); !strings.Contains(sent, `<collection name="Databases">`) || !strings.Contains(sent, "<holds>") {
		t.Fatalf("the model was not told of the collections: %s", sent)
	}
	if n, _ := s.collectPass(t.Context()); n != 0 || calls.Load() != 1 {
		t.Fatalf("collected twice: %d", n)
	}
	if got := labels(); got != "[map[label:Databases unread:2] map[label:Startups temporary:true unread:5]]" {
		t.Fatalf("labels %s", got)
	}
	one := func(id string) map[string]any {
		return b.must(200, "GET", "/api/v1/items/"+id, nil)["item"].(map[string]any)
	}
	if got := fmt.Sprint(one(sqlite)["aiLabels"]); got != "[map[label:Databases]]" {
		t.Fatalf("SQLite %s", got)
	}
	if got := fmt.Sprint(one(other)["aiLabels"]); got != "[map[label:Startups temporary:true]]" {
		t.Fatalf("other %s", got)
	}
	if one(mine)["aiLabels"] != nil {
		t.Fatal("the person's own label is not the AI's")
	}

	// One call takes off all the AI put, and only that; the AI does not put it back on its own.
	b.must(204, "PUT", "/api/v1/items/"+sqlite+"/labels/Weekend", nil)
	if got := b.must(200, "DELETE", "/api/v1/items/"+sqlite+"/ai-labels", nil); got["removed"] != float64(1) {
		t.Fatalf("removed %v", got)
	}
	if got := one(sqlite); fmt.Sprint(got["labels"]) != "[Weekend]" || got["aiLabels"] != nil {
		t.Fatalf("after removing %v", got)
	}
	b.must(204, "DELETE", "/api/v1/items/"+sqlite+"/labels/Weekend", nil)
	if n, _ := s.collectPass(t.Context()); n != 0 {
		t.Fatalf("put back: %d", n)
	}
	b.must(404, "DELETE", "/api/v1/items/99999/ai-labels", nil)
	b.must(404, "POST", "/api/v1/items/99999/ai-labels", nil)

	// Asked for, it is.
	if got := b.must(200, "POST", "/api/v1/items/"+sqlite+"/ai-labels", nil); fmt.Sprint(got["aiLabels"]) != "[map[label:Databases]]" {
		t.Fatalf("asked %v", got)
	}

	// Emptied by the person, the temporary collection is gone and is not made again, even when asked for one article.
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	var ids []any
	for _, it := range all("&label=Startups") {
		ids = append(ids, it["id"])
	}
	if got, failed := tool(t, agent, "collect_articles", map[string]any{"ids": append(ids, 99999), "remove": true}); failed || got["removed"] != float64(5) || len(got["notFound"].([]any)) != 1 {
		t.Fatalf("removed by an agent %v", got)
	}
	if got, failed := tool(t, agent, "collect_articles", map[string]any{"ids": ids[:1]}); failed || strings.Contains(fmt.Sprint(got), "Startups") {
		t.Fatalf("made again %v", got)
	}
	if got := labels(); strings.Contains(got, "Startups") {
		t.Fatalf("labels %s", got)
	}
	b.must(404, "POST", "/api/v1/labels/Startups/keep", nil)
	if _, failed := tool(t, agent, "collect_articles", map[string]any{"ids": []any{}}); !failed {
		t.Fatal("no ids")
	}
}

// A temporary collection becomes the person's when they keep it, put an article in it, or name it in a rule.
func TestTemporaryCollectionBecomesTheirs(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	id := func(i int) int64 { return int64(items[i].(map[string]any)["id"].(float64)) }
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	for name, use := range map[string]func(string){
		"Kept":  func(l string) { b.must(204, "POST", "/api/v1/labels/"+l+"/keep", nil) },
		"Agent": func(l string) { tool(t, agent, "keep_label", map[string]any{"label": l}) },
		"Used":  func(l string) { b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%d/labels/%s", id(1), l), nil) },
		"Same":  func(l string) { b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%d/labels/%s", id(0), l), nil) },
		"Ruled": func(l string) {
			b.must(201, "POST", "/api/v1/rules", map[string]any{"words": []string{"zzz"}, "field": "any", "action": "label", "label": l})
		},
	} {
		if err := s.Store.Collect(t.Context(), map[int64][]string{id(0): {name}}, name, s.Now()); err != nil {
			t.Fatal(err)
		}
		temporary := func() bool {
			for _, l := range b.must(200, "GET", "/api/v1/labels", nil)["labels"].([]any) {
				if l := l.(map[string]any); l["label"] == name {
					return l["temporary"] == true
				}
			}
			t.Fatalf("no label %s", name)
			return false
		}
		if !temporary() {
			t.Errorf("%s is not temporary", name)
		}
		use(name)
		if temporary() {
			t.Errorf("%s is still temporary", name)
		}
	}
}

func TestPlaceIn(t *testing.T) {
	batch := []store.ToTag{{ID: 11}, {ID: 12}, {ID: 13}}
	shelf := func(made int) *store.Shelf {
		return &store.Shelf{Collections: []store.Collection{{Label: "R&D"}, {Label: "Città"}, {Label: "AI"}}, Refused: []string{"Gossip"}, Made: made}
	}
	asks := func(name string) []collected {
		return []collected{{N: 1, New: name}, {N: 2, New: strings.ToLower(name)}}
	}
	none := map[int64][]string{11: nil, 12: nil, 13: nil}
	for name, c := range map[string]struct {
		shelf *store.Shelf
		found []collected
		needs int
		want  map[int64][]string
		made  string
	}{
		"nothing answered":       {shelf(0), nil, 2, none, ""},
		"names as the person's":  {shelf(0), []collected{{N: 1, Collections: []string{"r&amp;d", "citta"}}}, 2, map[int64][]string{11: {"R&D", "Città"}, 12: nil, 13: nil}, ""},
		"two at most":            {shelf(0), []collected{{N: 1, Collections: []string{"AI", "AI", "R&D", "Città"}}}, 2, map[int64][]string{11: {"AI", "R&D"}, 12: nil, 13: nil}, ""},
		"new, for two":           {shelf(0), asks("Space"), 2, map[int64][]string{11: {"Space"}, 12: {"Space"}, 13: nil}, "Space"},
		"new, for one of two":    {shelf(0), []collected{{N: 1, New: "Space"}, {N: 1, New: "Space"}}, 2, none, ""},
		"new, for one asked for": {shelf(0), []collected{{N: 1, New: "Space"}}, 1, map[int64][]string{11: {"Space"}, 12: nil, 13: nil}, "Space"},
		"new, but there is one":  {shelf(0), []collected{{N: 3, New: "CITTA"}}, 2, map[int64][]string{11: nil, 12: nil, 13: {"Città"}}, ""},
		"refused before":         {shelf(0), asks("Gossip"), 2, none, ""},
		"enough for a day":       {shelf(newADay), asks("Space"), 2, none, ""},
		"too long a name":        {shelf(0), asks(strings.Repeat("a", labelMost+1)), 2, none, ""},
		"no such article":        {shelf(0), []collected{{N: 0, New: "Space"}, {N: 4, Collections: []string{"AI"}}}, 1, none, ""},
	} {
		chosen, made := placeIn(c.shelf, batch, c.found, c.needs)
		if !reflect.DeepEqual(chosen, c.want) || made != c.made {
			t.Errorf("%s: %v %q, want %v %q", name, chosen, made, c.want, c.made)
		}
	}
}

// The pass of a day does not make more than newADay collections, and the next day may again.
func TestShelfCountsWhatWasMade(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := s.Now()
	for i, name := range []string{"Old", "New"} {
		if err := s.Store.Collect(t.Context(), nil, name, now.Add(time.Duration(i-1)*25*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if shelf, err := s.Store.Shelf(t.Context(), now.Add(-24*time.Hour)); err != nil || shelf.Made != 1 || len(shelf.Collections) != 0 {
		t.Fatalf("shelf %+v %v", shelf, err)
	}
}
