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

// A Reader library brings what the person saved, not what passed through its feeds; a page that is an article here already
// is that article, however its address is written.
func TestImportReader(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	text := "<p>" + strings.Repeat("The boats leave before the light. ", 20) + "</p>"
	it := b.must(200, "POST", "/api/v1/saved", map[string]any{"url": "https://coast.example/boats", "title": "The boats", "html": text})["item"].(map[string]any)

	file := "Title,URL,ID,Document tags,Saved date,Reading progress,Location,Seen\n" +
		"Boats,http://coast.example/boats/?utm_source=x,a,\"['sea', 'work']\",2024-05-06 07:08:09+00:00,0.5,archive,True\n" +
		"Boats again,https://coast.example/boats,b,,2024-05-07 07:08:09+00:00,0,later,True\n" +
		"The pier,https://coast.example/pier,c,,2024-05-06 07:08:09+00:00,1,archive,True\n" +
		"A letter,mailto:reader-forwarded-email/1,d,,2024-05-06 07:08:09+00:00,0,new,True\n" +
		"Passing by,https://coast.example/passing,e,,2024-05-06 07:08:09+00:00,0,feed,False\n" +
		"Passing too,https://coast.example/passing-too,f,,2024-05-06 07:08:09+00:00,0,feed,False\n"
	is := func(got map[string]any, added, waiting float64) {
		t.Helper()
		if got["from"] != "Readwise" || got["found"] != 3.0 || got["added"] != added || got["feed"] != 2.0 || got["skipped"] != 1.0 || got["waiting"] != waiting {
			t.Fatalf("%v", got)
		}
	}
	list := func() map[string]map[string]any {
		t.Helper()
		all := map[string]map[string]any{}
		for _, k := range b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any) {
			k := k.(map[string]any)
			all[k["url"].(string)] = k
		}
		return all
	}
	is(b.must(200, "POST", importPath+"/preview", file), 2, 0)
	is(b.must(200, "POST", importPath, file), 2, 1)
	all := list()
	k := all["https://coast.example/boats"]
	if len(all) != 2 || k["itemId"] != it["id"] || k["title"] != "The boats" || k["category"] != "Readwise/sea" || k["note"] != "#sea #work" ||
		k["waiting"] != nil || !strings.HasPrefix(k["keptAt"].(string), "2024-05-06") || all["https://coast.example/pier"]["waiting"] != true {
		t.Fatalf("kept %v", all)
	}
	one := func() map[string]any {
		return b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", k["id"]), nil)["kept"].(map[string]any)
	}
	if !strings.Contains(one()["content"].(string), "before the light") {
		t.Fatalf("its text: %v", one())
	}
	if got := b.must(200, "GET", fmt.Sprintf("/api/v1/items/%v", it["id"]), nil)["item"].(map[string]any); got["later"] == nil || got["read"] != false {
		t.Fatalf("still for later, and unread: %v", got)
	}

	// Again, after the person changed it: nothing moves.
	b.must(204, "PATCH", fmt.Sprintf("/api/v1/memory/%v", k["id"]), map[string]any{"category": "Mine", "note": "My words"})
	is(b.must(200, "POST", importPath, file), 0, 1)
	if k := one(); len(list()) != 2 || k["category"] != "Mine" || k["note"] != "My words" {
		t.Fatalf("again: %v", k)
	}

	// Its highlights, from Readwise's other file, go in the article's text.
	b.must(200, "POST", importPath, "Highlight,Title,URL\nboats leave before the light,Boats,https://coast.example/boats\n")
	if marks := one()["marks"].([]any); len(list()) != 2 || len(marks) != 1 {
		t.Fatalf("highlights: %v", marks)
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
