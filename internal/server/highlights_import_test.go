package server

import (
	"fmt"
	"strings"
	"testing"
)

const clippings = "The Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Highlight on page 12 | Location 170-172 | Added on Sunday, May 1, 2016 10:00:00 PM\n\nEverything  must change & <b>stay</b>\n==========\n" +
	"The Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Note on page 12 | Location 172 | Added on Sunday, May 1, 2016 10:01:00 PM\n\nTancredi\n==========\n"

const moreClippings = clippings + "The Leopard (Giuseppe Tomasi di Lampedusa)\n- Your Highlight on page 90 | Location 900-901 | Added on Monday, May 2, 2016 9:00:00 AM\n\nWhile there is death there is hope\n==========\n"

func TestImportHighlights(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(401, "POST", importPath, clippings)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})

	is := func(got map[string]any, books, added, marks float64) {
		t.Helper()
		if got["from"] != "Kindle" || got["books"] != books || got["booksAdded"] != added || got["highlightsAdded"] != marks || got["found"] != 0.0 {
			t.Fatalf("%v", got)
		}
	}
	list := func() []any { return b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any) }
	is(b.must(200, "POST", importPath+"/preview", clippings), 1, 1, 1)
	if n := len(list()); n != 0 {
		t.Fatalf("%d kept by a preview", n)
	}
	is(b.must(200, "POST", importPath, clippings), 1, 1, 1)
	k := list()[0].(map[string]any)
	at := fmt.Sprintf("/api/v1/memory/%v", k["id"])
	one := func() map[string]any { return b.must(200, "GET", at, nil)["kept"].(map[string]any) }
	book := one()
	marks := book["marks"].([]any)
	if book["title"] != "The Leopard" || book["category"] != "Kindle" || book["onlyHighlights"] != true || book["linkOnly"] != nil || book["url"] != "" ||
		!strings.HasPrefix(book["keptAt"].(string), "2016-05-01") || len(marks) != 1 || strings.Contains(book["content"].(string), "<b>") {
		t.Fatalf("%v", book)
	}
	m := marks[0].(map[string]any)
	if m["quote"] != "Everything must change & <b>stay</b>" || m["note"] != "Tancredi" || m["at"] != 0.0 {
		t.Fatalf("%v", m)
	}

	// The same file later: only what is new comes in, after what was there, and what the person let go stays away.
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/marks/%v", m["id"]), nil)
	is(b.must(200, "POST", importPath, moreClippings), 1, 0, 1)
	is(b.must(200, "POST", importPath, moreClippings), 1, 0, 0)
	book = one()
	if marks = book["marks"].([]any); len(marks) != 1 || len(list()) != 1 {
		t.Fatalf("again %v", book)
	}
	if m = marks[0].(map[string]any); m["quote"] != "While there is death there is hope" || m["at"] != float64(len("Everything must change & <b>stay</b> ")) {
		t.Fatalf("%v", m)
	}
	// It is found, and comes back, like what was kept here.
	if r := b.must(200, "GET", "/api/v1/memory?q=death", nil)["kept"].([]any); len(r) != 1 {
		t.Fatalf("found %v", r)
	}
	if r := b.must(200, "GET", "/api/v1/memory/given-back", nil)["marks"].([]any); len(r) != 1 {
		t.Fatalf("given back %v", r)
	}
}

func TestAnAgentImportsHighlights(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.token = b.must(201, "POST", "/api/v1/tokens", map[string]string{"name": "agent"})["secret"].(string)
	call := func(args map[string]any) string {
		t.Helper()
		return fmt.Sprint(b.must(200, "POST", "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": "import_highlights", "arguments": args}})["result"])
	}
	in := map[string]any{"from": "Paper books", "preview": true, "books": []map[string]any{{"title": "Walden", "author": "Thoreau", "note": "Read by the lake",
		"highlights": []map[string]any{{"text": "Simplify, simplify.", "note": "Again", "at": "2020-01-02T03:04:05Z"}}}}}
	if out := call(in); !strings.Contains(out, `"highlightsAdded": 1`) {
		t.Fatalf("preview %s", out)
	}
	in["preview"] = false
	if out := call(in); !strings.Contains(out, `"booksAdded": 1`) {
		t.Fatalf("import %s", out)
	}
	if out := call(map[string]any{"from": "X", "books": []map[string]any{{"title": "Empty", "highlights": []any{}}}}); !strings.Contains(out, "isError:true") {
		t.Fatalf("nothing: %s", out)
	}
	k := b.must(200, "GET", "/api/v1/memory?category=Paper%20books", nil)["kept"].([]any)
	if len(k) != 1 || k[0].(map[string]any)["note"] != "Read by the lake" {
		t.Fatalf("kept %v", k)
	}
}
