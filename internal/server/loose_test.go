package server

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Where things belong, and filing what never was (OpenSpec change tidy-up).
func TestTidyUp(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	s.Fetcher.Now = s.Now
	b := &browser{t: t, s: s}
	b.must(401, "GET", "/api/v1/tidy", nil)
	b.must(401, "GET", "/api/v1/labels/suggested?ids=1", nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	var many []store.NewItem
	for i, title := range []string{
		"Sourdough bread with rye flour", "Sourdough bread baked at home", "Sourdough bread and its starter", // 0 to 2
		"Postgres index tuning", "Postgres index bloat explained", "Postgres index on expressions", "Postgres index scans", // 3 to 6
		"A quiet walk along the river", // 7
	} {
		many = append(many, store.NewItem{GUID: fmt.Sprint("n", i), Title: title, Content: "<p>" + title + "</p>", Published: now.Add(-time.Duration(i) * time.Minute)})
	}
	if _, err := s.Store.AddItems(t.Context(), src, many, now); err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(many))
	for _, it := range b.must(200, "GET", "/api/v1/items?show=all&source="+src, nil)["items"].([]any) {
		it := it.(map[string]any)
		if i := slices.IndexFunc(many, func(n store.NewItem) bool { return n.Title == it["title"] }); i >= 0 {
			ids[i] = int64(it["id"].(float64))
		}
	}
	pass := func() {
		t.Helper()
		if _, err := s.vectorPass(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.memoryPass(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	bulk := func(in map[string]any) map[string]any {
		t.Helper()
		return b.must(200, "POST", "/api/v1/items/bulk", in)
	}
	suggested := func(query string) string {
		t.Helper()
		return fmt.Sprint(b.must(200, "GET", "/api/v1/labels/suggested?"+query, nil)["labels"])
	}
	// The groups by name with how much is in them, then what is left.
	tidy := func() string {
		t.Helper()
		out := b.must(200, "GET", "/api/v1/tidy", nil)
		all := ""
		for _, g := range out["groups"].([]any) {
			g := g.(map[string]any)
			all += fmt.Sprintf("%v %v %d; ", g["label"], g["new"] == true, len(g["things"].([]any)))
		}
		return all + fmt.Sprint(len(out["rest"].([]any)))
	}

	// Nothing set apart, nothing filed: nothing to say.
	pass()
	if got := tidy(); got != "0" {
		t.Fatalf("empty %q", got)
	}
	if got := suggested(fmt.Sprint("ids=", ids[3])); got != "[]" {
		t.Fatalf("without collections %s", got)
	}
	for _, bad := range []string{"", "ids=a", "ids=,"} {
		b.must(400, "GET", "/api/v1/labels/suggested?"+bad, nil)
	}

	// One filed speaks for those that say the same, and not for itself, nor for those that are there already.
	bulk(map[string]any{"ids": []int64{ids[3]}, "do": "label", "label": "Tech/Databases"})
	if got := suggested(fmt.Sprint("ids=", ids[4], ",", ids[5])); got != "[Tech/Databases]" {
		t.Fatalf("suggested %s", got)
	}
	if got := suggested(fmt.Sprint("ids=", ids[3])); got != "[]" {
		t.Fatalf("there already: %s", got)
	}
	if got := suggested(fmt.Sprint("ids=", ids[0])); got != "[]" {
		t.Fatalf("another subject: %s", got)
	}

	// Put off and kept, in no collection: two go where one is, three make a new one, one is alone.
	bulk(map[string]any{"ids": []int64{ids[4], ids[5], ids[7], ids[0], ids[1]}, "do": "later"})
	page, err := s.Store.KeepPage(t.Context(), store.Page{URL: "https://bread.example/", Title: "Sourdough bread for beginners"}, "", now)
	if err != nil {
		t.Fatal(err)
	}
	pass()
	if got := tidy(); got != "Tech/Databases false 2; Sourdough bread true 3; 1" {
		t.Fatalf("tidy %q", got)
	}

	// Filed with one press, the page too, and taken back.
	in := map[string]any{"ids": []int64{ids[0], ids[1]}, "kept": []int64{page.ID}, "do": "label", "label": "Bread"}
	done := bulk(in)
	if done["changed"] != 3.0 {
		t.Fatalf("filed %v", done)
	}
	if got := tidy(); got != "Tech/Databases false 2; 1" {
		t.Fatalf("after filing %q", got)
	}
	if got := suggested(fmt.Sprint("kept=", page.ID, "&ids=", ids[2])); got != "[Bread]" {
		t.Fatalf("one of two is there: %s", got)
	}
	if n := bulk(in)["changed"]; n != 0.0 {
		t.Fatalf("filed twice %v", n)
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if got := tidy(); got != "Tech/Databases false 2; Sourdough bread true 3; 1" {
		t.Fatalf("taken back %q", got)
	}
	b.must(400, "POST", "/api/v1/items/bulk", map[string]any{"kept": []int64{page.ID}, "do": "later"})
	b.must(400, "POST", "/api/v1/items/bulk", map[string]any{"ids": []int64{ids[0]}, "do": "forget"})
	b.must(400, "POST", "/api/v1/items/bulk", map[string]any{"kept": []int64{page.ID}, "do": "label", "label": "a//b"})
}

// Kept things taken out of the memory together come back whole, whatever happened meanwhile.
func TestForgetManyAndBack(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})
	item := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)[0].(map[string]any)["id"]
	k := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": item, "category": "Tech"})["kept"].(map[string]any)["id"]
	page, err := s.Store.KeepPage(t.Context(), store.Page{URL: "https://roses.example/", Title: "Roses", Content: "<p>Roses want sun and water.</p>"}, "Garden", s.Now())
	if err != nil {
		t.Fatal(err)
	}
	at := fmt.Sprint("/api/v1/memory/", page.ID)
	b.must(201, "POST", at+"/marks", map[string]any{"quote": "want sun", "note": "south side"})
	b.must(204, "PATCH", at, map[string]any{"note": "for spring"})
	shared := b.must(200, "PUT", at+"/page", map[string]any{})["page"]
	all := func(path string) string { t.Helper(); return fmt.Sprint(b.must(200, "GET", path, nil)["kept"]) }
	was, wasItem := all(at), all(fmt.Sprint("/api/v1/memory/", k))

	done := b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"kept": []any{k, page.ID}, "do": "forget"})
	if done["changed"] != 2.0 {
		t.Fatalf("forgot %v", done)
	}
	b.must(404, "GET", at, nil)
	// Filed though no longer kept.
	if got := len(b.must(200, "GET", "/api/v1/items?show=all&label=Tech", nil)["items"].([]any)); got != 1 {
		t.Fatalf("its article is filed no more: %d", got)
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if got := all(at); got != was || shared == nil {
		t.Fatalf("the page came back as %s\nwas %s", got, was)
	}
	if got := all(fmt.Sprint("/api/v1/memory/", k)); got != wasItem {
		t.Fatalf("the article came back as %s\nwas %s", got, wasItem)
	}
	if got := len(b.must(200, "GET", "/api/v1/memory?q=south", nil)["kept"].([]any)); got != 1 {
		t.Fatalf("its note is not found: %d", got)
	}

	// Its number was given to another page meanwhile: both are there, each with its own.
	done = b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"kept": []any{page.ID}, "do": "forget"})
	other, err := s.Store.KeepPage(t.Context(), store.Page{URL: "https://tulips.example/", Title: "Tulips", Content: "<p>Tulips want cold.</p>"}, "", s.Now())
	if err != nil || other.ID != page.ID {
		t.Fatalf("the number is not used again: %v %v", other, err)
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if got := all(at); got == was {
		t.Fatal("the other page was lost")
	}
	found := b.must(200, "GET", "/api/v1/memory?q=south", nil)["kept"].([]any)
	if len(found) != 1 || found[0].(map[string]any)["title"] != "Roses" || found[0].(map[string]any)["markCount"] != 1.0 {
		t.Fatalf("roses came back as %v", found)
	}
}
