package server

import (
	"fmt"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/store"
)

// Collections are made, renamed, nested, joined, ordered and removed, nothing filed is lost, and each change that moves
// articles is taken back exactly.
func TestShapeCollections(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	now := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	s.Fetcher.Now = s.Now
	b := &browser{t: t, s: s}
	at := func(label string) string { return "/api/v1/labels/" + url.PathEscape(label) }
	b.must(401, "POST", "/api/v1/labels", map[string]string{"label": "Home"})
	b.must(401, "PUT", "/api/v1/labels", map[string]any{"labels": []string{}})
	b.must(401, "PATCH", at("Home"), map[string]string{"to": "House"})
	b.must(401, "DELETE", at("Home"), nil)
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feedServer(t).URL + "/feed.xml"})["source"].(map[string]any)["id"].(string)
	var many []store.NewItem
	for i := range 6 {
		many = append(many, store.NewItem{GUID: fmt.Sprint("n", i), Title: fmt.Sprintf("Subject%d word%d", i, i), Content: "<p>Text</p>", Picture: fmt.Sprintf("/api/v1/image?u=%d", i), Published: now.Add(-time.Duration(i) * time.Minute)})
	}
	if _, err := s.Store.AddItems(t.Context(), src, many, now); err != nil {
		t.Fatal(err)
	}
	items := b.must(200, "GET", "/api/v1/items?show=all&source="+src, nil)["items"].([]any)
	id := func(i int) any { return items[i].(map[string]any)["id"] }
	file := func(i int, label string) {
		t.Helper()
		b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%v/labels/%s", id(i), url.PathEscape(label)), nil)
	}
	labels := func() []any { return b.must(200, "GET", "/api/v1/labels", nil)["labels"].([]any) }
	names := func() (all []string) {
		for _, l := range labels() {
			all = append(all, l.(map[string]any)["label"].(string))
		}
		return all
	}
	// Everything that is filed, by what it is in.
	filed := func() string {
		var all []string
		for _, n := range names() {
			list := []string{n}
			for _, it := range b.must(200, "GET", "/api/v1/items?show=all&label="+url.QueryEscape(n), nil)["items"].([]any) {
				list = append(list, fmt.Sprint(it.(map[string]any)["id"]))
			}
			slices.Sort(list[1:])
			list = append(list, fmt.Sprint(len(b.must(200, "GET", "/api/v1/memory?category="+url.QueryEscape(n), nil)["kept"].([]any))))
			all = append(all, fmt.Sprint(list))
		}
		rules := b.must(200, "GET", "/api/v1/rules", nil)["rules"]
		pins := b.must(200, "GET", "/api/v1/pins", nil)["pins"]
		return fmt.Sprint(all, rules, pins)
	}
	undo := func(done map[string]any) {
		t.Helper()
		b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	}

	// Made empty, with those above it, and never twice.
	if got := b.must(201, "POST", "/api/v1/labels", map[string]string{"label": " Tech /  Databases ", "hue": "teal"})["label"]; got != "Tech/Databases" {
		t.Fatalf("made %v", got)
	}
	b.must(409, "POST", "/api/v1/labels", map[string]string{"label": "tech/databases"})
	b.must(400, "POST", "/api/v1/labels", map[string]string{"label": " / "})
	b.must(400, "POST", "/api/v1/labels", map[string]string{"label": "a/b/c/d/e"})
	b.must(400, "POST", "/api/v1/labels", map[string]string{"label": "Odd", "hue": "gold"})
	b.must(200, "DELETE", at("Odd"), nil)
	if got := fmt.Sprint(names()); got != "[Tech Tech/Databases]" {
		t.Fatalf("collections %s", got)
	}
	if l := labels()[1].(map[string]any); l["hue"] != "teal" {
		t.Fatalf("colour %v", l)
	}

	// Things in them: by hand, kept, and from a rule, which also has a pin.
	file(0, "Tech/Databases")
	file(1, "Tech/Databases")
	file(2, "DB")
	file(0, "DB")
	b.must(201, "POST", "/api/v1/memory", map[string]any{"itemId": id(3), "category": "DB/SQLite"})
	if _, err := s.Store.KeepPage(t.Context(), store.Page{URL: "https://roses.example/", Title: "Roses"}, "Home", now); err != nil {
		t.Fatal(err)
	}
	b.must(201, "POST", "/api/v1/rules", map[string]any{"when": []any{map[string]any{"field": "title", "values": []string{"never there"}}}, "then": []any{map[string]string{"do": "label", "label": "DB"}}})
	b.must(200, "PUT", "/api/v1/pins", map[string]any{"pins": []any{map[string]string{"kind": "label", "ref": "DB"}, map[string]string{"kind": "label", "ref": "Tech/Databases"}}})
	was := filed()

	// Another name takes all that is in it, and the rule and the pin follow.
	done := b.must(200, "PATCH", at("DB"), map[string]any{"to": "Engines"})
	if done["label"] != "Engines" || done["changed"] != 3.0 {
		t.Fatalf("renamed %v", done)
	}
	if got := fmt.Sprint(names()); got != "[Engines Engines/SQLite Home Tech Tech/Databases]" {
		t.Fatalf("after the new name %s", got)
	}
	undo(done)
	if got := filed(); got != was {
		t.Fatalf("after taking back:\n%s\nwas\n%s", got, was)
	}
	b.must(404, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})

	// Two become one only when that is what is asked; what was in both is in it once.
	b.must(409, "PATCH", at("DB"), map[string]any{"to": "Tech/databases"})
	b.must(400, "PATCH", at("Tech"), map[string]any{"to": "Tech/Inside"})
	b.must(400, "PATCH", at("Tech"), map[string]any{})
	b.must(404, "PATCH", at("Nowhere"), map[string]any{"to": "Else"})
	b.must(404, "PATCH", at("Nowhere"), map[string]any{"hue": "red"})
	joined := b.must(200, "PATCH", at("DB"), map[string]any{"to": "Tech/databases", "merge": true})
	if got := fmt.Sprint(names()); got != "[Home Tech Tech/Databases Tech/Databases/SQLite]" {
		t.Fatalf("joined %s", got)
	}
	if got := len(b.must(200, "GET", "/api/v1/items?show=all&label=Tech%2FDatabases", nil)["items"].([]any)); got != 4 {
		t.Fatalf("%d articles together", got)
	}
	if got := b.must(200, "GET", "/api/v1/pins", nil)["pins"].([]any); len(got) != 1 {
		t.Fatalf("pins %v", got)
	}
	// One into the one it is in.
	up := b.must(200, "PATCH", at("Tech/Databases"), map[string]any{"to": "Tech", "merge": true})
	if got := fmt.Sprint(names()); got != "[Home Tech Tech/SQLite]" {
		t.Fatalf("one level up %s", got)
	}
	undo(up)
	undo(joined)
	if got := filed(); got != was {
		t.Fatalf("after taking back both:\n%s\nwas\n%s", got, was)
	}

	// A way out of another leaves that one there, and only its capitals change when that is all that is new.
	b.must(200, "PATCH", at("Tech/Databases"), map[string]any{"to": "Databases"})
	b.must(200, "PATCH", at("Databases"), map[string]any{"to": "databases"})
	if got := fmt.Sprint(names()); got != "[databases DB DB/SQLite Home Tech]" {
		t.Fatalf("out of another %s", got)
	}

	// The person's order, then by name again.
	b.must(404, "PUT", "/api/v1/labels", map[string]any{"labels": []string{"Nowhere"}})
	b.must(200, "PUT", "/api/v1/labels", map[string]any{"labels": []string{"Tech", "DB"}})
	if got := fmt.Sprint(names()); got != "[Tech DB DB/SQLite databases Home]" {
		t.Fatalf("ordered %s", got)
	}
	b.must(200, "PUT", "/api/v1/labels", map[string]any{"labels": []string{}})
	if got := fmt.Sprint(names()); got != "[databases DB DB/SQLite Home Tech]" {
		t.Fatalf("by name %s", got)
	}

	// Gone with those below it: every article and what is kept stay, and the rule that did only that waits.
	was = filed()
	gone := b.must(200, "DELETE", at("DB"), nil)
	if got := fmt.Sprint(names()); got != "[databases Home Tech]" {
		t.Fatalf("after removing %s", got)
	}
	if got := len(b.must(200, "GET", "/api/v1/memory", nil)["kept"].([]any)); got != 2 {
		t.Fatalf("%d kept", got)
	}
	if r := b.must(200, "GET", "/api/v1/rules", nil)["rules"].([]any)[0].(map[string]any); r["paused"] != true {
		t.Fatalf("the rule %v", r)
	}
	b.must(404, "DELETE", at("DB"), nil)
	// What is filed meanwhile stays when it is taken back.
	file(4, "Home")
	undo(gone)
	if got := len(b.must(200, "GET", "/api/v1/items?show=all&label=Home", nil)["items"].([]any)); got != 1 {
		t.Fatalf("%d in Home", got)
	}
	b.must(204, "DELETE", fmt.Sprintf("/api/v1/items/%v/labels/Home", id(4)), nil)
	if got := filed(); got != was {
		t.Fatalf("after taking it back:\n%s\nwas\n%s", got, was)
	}

	// Covers: the last pictures and titles, and how many.
	for _, l := range b.must(200, "GET", "/api/v1/labels?covers=true", nil)["labels"].([]any) {
		l := l.(map[string]any)
		c := l["cover"].(map[string]any)
		if l["label"] == "DB" && (c["holds"] != 3.0 || len(c["pictures"].([]any)) != 3 || len(c["titles"].([]any)) != 3) {
			t.Fatalf("cover %v", c)
		}
	}
}

// Of two shared collections that become one, only the address of the one that stays goes on: the other would tell its
// readers more than the person chose to.
func TestJoinSharedCollections(t *testing.T) {
	s := newServer(t, "http://localhost:8080", false)
	feeds, _ := growingFeed(t)
	b := &browser{t: t, s: s}
	b.must(200, "POST", "/api/v1/setup", map[string]string{"code": "ABCD-EFGH-JKMN", "email": "a@example.com", "name": "A", "password": "a long password"})
	src := b.must(201, "POST", "/api/v1/sources", map[string]string{"url": feeds.URL})["source"].(map[string]any)
	b.must(200, "POST", "/api/v1/sources/"+src["id"].(string)+"/refresh", nil)
	items := b.must(200, "GET", "/api/v1/items?show=all", nil)["items"].([]any)
	for i, l := range []string{"Public", "Private"} {
		b.must(204, "PUT", fmt.Sprintf("/api/v1/items/%v/labels/%s", items[i].(map[string]any)["id"], l), nil)
	}
	address := func(l string) any {
		f, _ := b.must(200, "GET", "/api/v1/labels/"+l+"/feed", nil)["feed"].(map[string]any)
		return f["url"]
	}
	b.must(200, "PUT", "/api/v1/labels/Public/feed", map[string]any{})
	was := address("Public")
	// A new name keeps the address.
	b.must(200, "PATCH", "/api/v1/labels/Public", map[string]any{"to": "Open"})
	if got := address("Open"); got != was || was == nil {
		t.Fatalf("address %v, was %v", got, was)
	}
	done := b.must(200, "PATCH", "/api/v1/labels/Open", map[string]any{"to": "Private", "merge": true})
	if got := address("Private"); got != nil {
		t.Fatalf("Private is shared at %v", got)
	}
	b.must(204, "POST", "/api/v1/items/bulk/undo", map[string]any{"undo": done["undo"]})
	if got := address("Open"); got != was {
		t.Fatalf("address after taking back %v", got)
	}
}
