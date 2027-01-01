package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// laidOut is a server with a source, an article kept in a collection with two highlights, and the ids of its articles.
func laidOut(t *testing.T) (s *Server, b *browser, items []any, kept any, marks []any) {
	t.Helper()
	s = newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b = &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})
	for _, it := range b.must(200, "GET", "/api/v1/items", nil)["items"].([]any) {
		if it := it.(map[string]any); it["title"] == "Why SQLite is enough" {
			items = append([]any{it["id"]}, items...)
		} else {
			items = append(items, it["id"])
		}
	}
	kept = b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": items[0], "category": "Databases"})["kept"].(map[string]any)["id"]
	for _, q := range []string{"A single file", "transactions you can trust"} {
		marks = append(marks, b.must(201, "POST", fmt.Sprintf("/api/v1/memory/%v/marks", kept), map[string]any{"quote": q, "note": "on " + q})["mark"].(map[string]any)["id"])
	}
	if _, err := s.vectorPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.memoryPass(t.Context()); err != nil {
		t.Fatal(err)
	}
	return s, b, items, kept, marks
}

func cardsOf(answer map[string]any) []map[string]any {
	var all []map[string]any
	for _, c := range answer["cards"].([]any) {
		all = append(all, c.(map[string]any))
	}
	return all
}

func cardOf(t *testing.T, cards []map[string]any, kind string) map[string]any {
	t.Helper()
	for _, c := range cards {
		if c["kind"] == kind {
			return c
		}
	}
	t.Fatalf("no %s in %v", kind, cards)
	return nil
}

func TestTables(t *testing.T) {
	s, b, items, kept, marks := laidOut(t)
	(&browser{t: t, s: s}).must(401, "GET", "/api/v1/tables", nil)

	// From a collection, with the highlights; what is laid twice is there once, where it was.
	made := b.must(201, "POST", "/api/v1/tables", map[string]any{"name": " On  files ", "collection": "Databases", "highlights": true})
	at := "/api/v1/tables/" + made["id"].(string)
	cards := cardsOf(made)
	if made["name"] != "On files" || len(cards) != 3 || len(made["groups"].([]any)) != 1 {
		t.Fatalf("%v", made)
	}
	quote := cardOf(t, cards, "quote")
	if quote["note"] == nil || quote["title"] != "Why SQLite is enough" || quote["keptId"] != kept {
		t.Fatalf("quote %v", quote)
	}
	more := b.must(200, "POST", at+"/cards", map[string]any{"items": []any{items[0], items[1], 99999}, "marks": marks[:1], "at": map[string]int{"x": 2000, "y": 10}})
	if more["there"] != 2.0 || len(cardsOf(more)) != 3 {
		t.Fatalf("laid again: %v", more)
	}
	fresh := cardsOf(more)[2]
	if fresh["x"] != 2000.0 || fresh["itemId"] != items[1] {
		t.Fatalf("laid at a place: %v", fresh)
	}
	b.must(400, "POST", at+"/cards", map[string]any{})
	b.must(404, "POST", "/api/v1/tables/none/cards", map[string]any{"items": items[:1]})
	b.must(400, "POST", "/api/v1/tables", map[string]any{"name": strings.Repeat("x", 121)})

	// Notes, links and the text, in one change; the text is not written over a newer one.
	article := cardOf(t, cards, "article")
	change := map[string]any{"name": "Files", "cards": []any{
		map[string]any{"id": "n1", "kind": "note", "x": 2000, "y": 300, "words": "Less to *look* after", "hue": "yellow"},
		map[string]any{"id": "h1", "kind": "heading", "x": 2000, "y": -60, "words": "Why one file"},
		map[string]any{"id": fresh["id"], "z": 9}},
		"links": []any{map[string]any{"from": "n1", "to": article["id"], "says": "because"}},
		"page":  []any{map[string]any{"words": "It is enough."}, map[string]any{"words": " "}, map[string]any{"card": quote["id"]}}, "pageN": 0}
	if out := b.must(200, "PATCH", at, change); out["pageN"] != 1.0 {
		t.Fatalf("changed %v", out)
	}
	b.must(409, "PATCH", at, map[string]any{"page": []any{}, "pageN": 0})
	one := b.must(200, "GET", at, nil)
	if one["name"] != "Files" || len(one["page"].([]any)) != 2 || len(one["links"].([]any)) != 1 || len(one["cards"].([]any)) != 6 {
		t.Fatalf("%v", one)
	}
	for _, wrong := range []map[string]any{
		{"cards": []any{map[string]any{"id": "new", "kind": "article"}}},
		{"cards": []any{map[string]any{"id": "n1", "hue": "#fff"}}},
		{"cards": []any{map[string]any{"id": quote["id"], "words": "never said"}}},
		{"cards": []any{map[string]any{"id": "no such", "kind": "note"}}},
		{"links": []any{map[string]any{"from": "n1", "to": "gone"}}},
		{"links": []any{map[string]any{"from": "n1", "to": "n1"}}},
		{"page": []any{map[string]any{"card": "gone"}}},
	} {
		b.must(400, "PATCH", at, wrong)
	}
	// The same link drawn the other way is that link.
	b.must(200, "PATCH", at, map[string]any{"links": []any{map[string]any{"from": article["id"], "to": "n1", "says": "so"}}})
	if l := b.must(200, "GET", at, nil)["links"].([]any); len(l) != 1 || l[0].(map[string]any)["says"] != "so" {
		t.Fatalf("links %v", l)
	}

	// The text has the sources, and its quote stays when the card, and then the highlight and the article, are gone.
	b.must(200, "PATCH", at, map[string]any{"cards": []any{map[string]any{"id": quote["id"], "off": true}}})
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/marks/%v", quote["markId"]), nil)
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/memory/%v", kept), nil)
	w, _ := b.call("GET", at+"/text?lang=it", nil)
	if text := w.Body.String(); !strings.Contains(text, "# Files\n\nIt is enough.\n\n> "+quote["words"].(string)+" [1]") || !strings.Contains(text, "## Fonti\n\n1. Ada, Why SQLite is enough, News") {
		t.Fatalf("text:\n%s", text)
	}
	one = b.must(200, "GET", at, nil)
	off := 0
	for _, c := range cardsOf(one) {
		if c["off"] == true {
			off++
			if c["markId"] != nil || c["words"] != quote["words"] {
				t.Errorf("the highlight that is gone: %v", c)
			}
		}
	}
	if off != 1 {
		t.Fatalf("%d cards off the table and in the text", off)
	}
	// Put back, it is where it was.
	b.must(200, "PATCH", at, map[string]any{"cards": []any{map[string]any{"id": quote["id"], "off": false}}, "unlink": []any{map[string]any{"from": "n1", "to": article["id"]}}})

	list := b.must(200, "GET", "/api/v1/tables", nil)["tables"].([]any)
	if first := list[0].(map[string]any); len(list) != 1 || first["cards"] != 6.0 || first["written"] != true || len(first["dots"].([]any)) != 6 {
		t.Fatalf("list %v", list)
	}
	b.must(204, "DELETE", at, nil)
	b.must(404, "GET", at, nil)
	b.must(404, "PATCH", at, map[string]any{"name": "x"})
	b.must(404, "DELETE", at, nil)
	b.must(404, "GET", at+"/text", nil)
	b.must(404, "GET", at+"/draft", nil)
}

func TestArrangeDraftAndOffers(t *testing.T) {
	_, b, items, _, marks := laidOut(t)
	empty := "/api/v1/tables/" + b.must(201, "POST", "/api/v1/tables", map[string]any{})["id"].(string)
	// An empty table offers the last highlights and what was kept last.
	if o := cardsOf(b.must(200, "GET", empty+"/offers", nil)); len(o) != 3 || o[0]["kind"] != "quote" || o[0]["id"] != "" {
		t.Fatalf("offers of an empty table: %v", o)
	}
	made := b.must(201, "POST", "/api/v1/tables", map[string]any{"items": items, "marks": marks})
	at := "/api/v1/tables/" + made["id"].(string)
	b.must(200, "PATCH", at, map[string]any{"cards": []any{
		map[string]any{"id": "money", "kind": "heading", "x": 0, "y": -500, "words": "Startup funding round"},
		map[string]any{"id": "n", "kind": "note", "x": 0, "y": -300, "words": "To think about"}}})
	done := b.must(200, "POST", at+"/arrange", map[string]any{"by": "meaning"})
	groups := done["groups"].([]any)
	var under []any
	for _, g := range groups {
		if g := g.([]any); g[0] == "money" {
			under = g
		}
	}
	if len(under) != 7 || len(groups) < 2 {
		t.Fatalf("under the heading: %v of %v", under, groups)
	}
	// What was goes back.
	b.must(200, "PATCH", at, map[string]any{"cards": done["was"]})
	for _, c := range cardsOf(b.must(200, "GET", at, nil)) {
		if c["id"] == "money" && c["y"] != -500.0 {
			t.Fatalf("not where it was: %v", c)
		}
	}
	b.must(200, "POST", at+"/arrange", map[string]any{"by": "links", "cards": []any{"n", "money"}, "heights": map[string]int{"n": 90}})
	b.must(400, "POST", at+"/arrange", map[string]any{"by": "colour"})
	b.must(404, "POST", "/api/v1/tables/none/arrange", map[string]any{})

	page := b.must(200, "GET", at+"/draft", nil)["page"].([]any)
	if text := fmt.Sprint(page); !strings.Contains(text, "## Startup funding round") || !strings.Contains(text, "To think about") || len(page) < 9 {
		t.Fatalf("draft %v", page)
	}
	// A table without a name is told from the others by its heading, or by its first card.
	b.must(200, "PATCH", at, map[string]any{"name": ""})
	abouts := []any{}
	for _, one := range b.must(200, "GET", "/api/v1/tables", nil)["tables"].([]any) {
		abouts = append(abouts, one.(map[string]any)["about"])
	}
	if !slices.Contains(abouts, any("Startup funding round")) || !slices.Contains(abouts, nil) {
		t.Fatalf("what tells the tables: %v", abouts)
	}
	// Close to one article of the money are the others; a search finds a highlight by its note.
	few := "/api/v1/tables/" + b.must(201, "POST", "/api/v1/tables", map[string]any{"items": items[1:2]})["id"].(string)
	offers := b.must(200, "GET", few+"/offers", nil)
	o, near := cardsOf(offers), int(offers["near"].(float64))
	if near == 0 || !strings.HasPrefix(o[0]["title"].(string), "Startup") {
		t.Fatalf("close to a startup: %v", o)
	}
	// Then come the last of the person's, each once, and never what is on the table.
	seen := map[string]bool{}
	for _, c := range o {
		what := fmt.Sprint(c["kind"], c["markId"], c["itemId"], c["keptId"])
		if seen[what] || c["kind"] == "article" && fmt.Sprint(c["itemId"]) == fmt.Sprint(items[1]) {
			t.Fatalf("offered twice, or there already: %v", o)
		}
		seen[what] = true
	}
	if len(o) <= near {
		t.Fatalf("only what is close: %v", o)
	}
	if o := cardsOf(b.must(200, "GET", few+"/offers?q=on+a+single", nil)); len(o) == 0 || o[0]["words"] != "A single file" {
		t.Fatalf("found %v", o)
	}
	b.must(404, "GET", "/api/v1/tables/none/offers", nil)
}

// An article on a table outlives its source, as one in a collection does.
func TestWhatIsOnATableStays(t *testing.T) {
	s, b, items, _, _ := laidOut(t)
	made := b.must(201, "POST", "/api/v1/tables", map[string]any{"items": items[1:2]})
	src := b.must(200, "GET", "/api/v1/sources", nil)["sources"].([]any)[0].(map[string]any)["id"]
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/sources/%v", src), nil)
	if err := s.Store.RemoveExpired(t.Context(), s.Now()); err != nil {
		t.Fatal(err)
	}
	b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", items[1]), nil)
	b.must(404, "GET", fmt.Sprintf("/api/v1/items/%v", items[2]), nil)
	// What was taken off a month ago, and is not in the text, is forgotten.
	at, id := "/api/v1/tables/"+made["id"].(string), cardsOf(made)[0]["id"]
	b.must(200, "PATCH", at, map[string]any{"cards": []any{map[string]any{"id": id, "off": true}}})
	now := s.Now()
	s.Now = func() time.Time { return now.Add(31 * 24 * time.Hour) }
	b.must(200, "PATCH", at, map[string]any{"name": "Later"})
	b.must(400, "PATCH", at, map[string]any{"cards": []any{map[string]any{"id": id, "off": false}}})
}

func TestTablesByAgents(t *testing.T) {
	s, b, items, kept, _ := laidOut(t)
	agent := &browser{t: t, s: s, token: b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)}
	out, failed := tool(t, agent, "change_table", map[string]any{"name": "Files", "lay": map[string]any{"items": items[:2], "highlights": true},
		"cards": []any{map[string]any{"id": "h", "kind": "heading", "words": "A single file you can trust"}}, "arrange": "meaning"})
	if failed {
		t.Fatalf("%v", out)
	}
	table := out["table"].(map[string]any)
	if len(table["cards"].([]any)) != 5 {
		t.Fatalf("%v", table)
	}
	if out, failed = tool(t, agent, "change_table", map[string]any{"name": "No", "lay": map[string]any{"of": "x"}}); !failed {
		t.Fatalf("made from nothing: %v", out)
	}
	if out, _ = tool(t, agent, "list_tables", map[string]any{}); len(out["tables"].([]any)) != 1 {
		t.Fatalf("a table half made was left: %v", out)
	}
	id := table["id"]
	if out, _ = tool(t, agent, "read_table", map[string]any{"id": id}); out["table"].(map[string]any)["id"] != id {
		t.Fatalf("%v", out)
	}
	if out, _ = tool(t, agent, "read_table", map[string]any{"id": id, "as": "text"}); out["written"] != false || !strings.Contains(out["text"].(string), "## A single file") {
		t.Fatalf("%v", out)
	}
	if out, _ = tool(t, agent, "read_table", map[string]any{"id": id, "as": "offers", "q": "Startup"}); len(out["offers"].([]any)) == 0 {
		t.Fatalf("%v", out)
	}
	// The highlights of an article that is there.
	one := b.must(201, "POST", "/api/v1/tables", map[string]any{"kept": []any{kept}})
	of := cardsOf(one)[0]["id"]
	if more := b.must(200, "POST", fmt.Sprintf("/api/v1/tables/%v/cards", one["id"]), map[string]any{"of": of}); len(cardsOf(more)) != 2 {
		t.Fatalf("%v", more)
	}
	if out, failed = tool(t, agent, "remove_table", map[string]any{"id": id}); failed || out["removed"] != id {
		t.Fatalf("%v", out)
	}
	if _, failed = tool(t, agent, "remove_table", map[string]any{"id": id}); !failed {
		t.Fatal("removed twice")
	}
}
