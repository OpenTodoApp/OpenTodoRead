package server

import (
	"fmt"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// A collection holds the articles put in it and what is kept in it, and what is below it: one way to file.
func TestOneWayToFile(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	id := func(i int) any { return items[i].(map[string]any)["id"] }
	list := func(path, of string) string {
		var ids []any
		for _, x := range b.must(200, "GET", path, nil)[of].([]any) {
			ids = append(ids, x.(map[string]any)["id"])
		}
		return fmt.Sprint(ids)
	}
	names := func() (all []string) {
		for _, x := range b.must(200, "GET", "/api/v1/labels", nil)["labels"].([]any) {
			all = append(all, x.(map[string]any)["label"].(string))
		}
		return all
	}

	first := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": id(0), "category": "Home/Garden"})["kept"].(map[string]any)
	second := b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": id(1)})["kept"].(map[string]any)
	page, err := s.Store.KeepPage(t.Context(), store.Page{URL: "https://roses.example/", Title: "Roses"}, "Home", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%v/labels/Home", id(1)), nil)

	if got := fmt.Sprint(names()); got != "[Home Home/Garden]" {
		t.Fatalf("collections %s", got)
	}
	if got := list("/api/v1/items?show=all&label=Home", "items"); got != fmt.Sprint([]any{id(0), id(1)}) {
		t.Fatalf("articles in Home and below: %s", got)
	}
	if got := list("/api/v1/items?show=all&label=Home%2FGarden", "items"); got != fmt.Sprint([]any{id(0)}) {
		t.Fatalf("articles in Garden: %s", got)
	}
	if got := list("/api/v1/items?show=all&q=collection:garden", "items"); got != "[]" {
		t.Fatalf("a search by the end of a name: %s", got)
	}
	if got := list("/api/v1/items?show=all&q=collection:home", "items"); got != fmt.Sprint([]any{id(0), id(1)}) {
		t.Fatalf("a search in Home: %s", got)
	}
	if got := len(b.must(200, "GET", "/api/v1/memory?category=Home", nil)["kept"].([]any)); got != 3 {
		t.Fatalf("%d kept in Home", got)
	}
	if got := list("/api/v1/memory?category=Home&pages=true", "kept"); got != fmt.Sprint([]any{page.ID}) {
		t.Fatalf("pages in Home: %s", got)
	}
	// What its article's collection says is placed, though the memory was never told.
	cats := b.must(200, "GET", "/api/v1/memory/categories", nil)
	if cats["unplaced"] != 0.0 || cats["categories"].([]any)[0].(map[string]any)["n"] != 3.0 {
		t.Fatalf("categories %v", cats)
	}
	if k := b.must(200, "GET", fmt.Sprintf("/api/v1/memory/%v", second["id"]), nil)["kept"].(map[string]any); fmt.Sprint(k["collections"]) != "[Home]" {
		t.Fatalf("collections of what is kept: %v", k["collections"])
	}

	// Out of a collection, it stays kept, and taking that back puts it where it was.
	out := b.must(200, "POST", "/api/v1/items/bulk", map[string]any{"ids": []any{id(0), id(1)}, "do": "unlabel", "label": "Home"})
	if got := fmt.Sprint(names()); got != "[Home]" || out["changed"] != 2.0 { // the page is in it still
		t.Fatalf("after taking out %v: %s", out, got)
	}
	k := fmt.Sprintf("/api/v1/memory/%v", first["id"])
	if got := b.must(200, "GET", k, nil)["kept"].(map[string]any)["category"]; got != "" {
		t.Fatalf("still in %v", got)
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": out["undo"]})
	if got := b.must(200, "GET", k, nil)["kept"].(map[string]any)["category"]; got != "Home/Garden" {
		t.Fatalf("taken back to %v", got)
	}
	if got := list("/api/v1/items?show=all&label=Home", "items"); got != fmt.Sprint([]any{id(0), id(1)}) {
		t.Fatalf("taken back: %s", got)
	}
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/items/%v/labels/Home%%2FGarden", id(0)), nil)
	if got := list("/api/v1/items?show=all&label=Home", "items"); got != fmt.Sprint([]any{id(1)}) {
		t.Fatalf("taken out alone: %s", got)
	}
}
