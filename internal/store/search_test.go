package store

import (
	"slices"
	"testing"
	"time"
)

// Rules and watchers made before searches had a way of writing (migration 33) match what they matched.
func TestOldRulesAndWatchersKeepTheirMeaning(t *testing.T) {
	dir := t.TempDir()
	oldDatabase(t, dir, 32,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES ('s', 'https://s.example/feed', 'S', '', 1800, 0, 1)`,
		`INSERT INTO subscriptions (source_id, created_at) VALUES ('s', 1)`,
		`INSERT INTO rules (id, field, words, action, created_at) VALUES
		 ('a', 'title', '["zeta", "\"foo\"", "-50%", "open source"]', 'read', 1), ('b', 'title', '["AT&T", "5\" disk"]', 'read', 2)`,
		`INSERT INTO watchers (id, name, words, created_at, seen_id, told_id, told_at) VALUES
		 ('1', 'n', 'local-first apps', 1, 0, 0, 0), ('2', 'n', '"open source" -java', 1, 0, 0, 0), ('3', 'n', 'title:go', 1, 0, 0, 0)`)
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	rules, err := s.Rules(t.Context())
	if err != nil || len(rules) != 2 {
		t.Fatal(rules, err)
	}
	if !slices.Equal(rules[0].Words, []string{"zeta", `""foo""`, "-50%", "open source"}) || !slices.Equal(rules[1].Words, []string{"AT&T", `5" disk`}) || len(rules[0].Except) != 0 {
		t.Errorf("words %+v", rules)
	}
	for title, want := range map[string]bool{`A "foo" here`: true, "A foo here": false, "Now -50%": true, "Now 50%": false, "Topsail Zetas": true} {
		if got := rules[0].Matches(&Arrival{SourceID: "s", Title: title}); got != want {
			t.Errorf("%q: %v", title, got)
		}
	}
	if _, err := s.AddItems(t.Context(), "s", []NewItem{
		{GUID: "1", Title: "Java, a source for the open"}, {GUID: "2", Title: "The title goes here"}, {GUID: "3", Title: "First: an app that is local"}}, time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	all, err := s.Watchers(t.Context(), time.Unix(100, 0))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []struct {
		words string
		n     int
	}{{"local-first apps", 0}, {"open source   java", 1}, {"title go", 1}} {
		if all[i].Words != want.words || all[i].New != want.n {
			t.Errorf("watcher %q finds %d, want %v", all[i].Words, all[i].New, want)
		}
	}
	// What a rule leaves out is looked for in the whole text, not in the start that a list shows.
	if _, err := s.AddItems(t.Context(), "s", []NewItem{{GUID: "4", Title: "Apple pie", Summary: "An apple", Text: "An apple in a recipe", Content: "<p>An apple in a <b>recipe</b></p>"},
		{GUID: "5", Title: "Apple park", Summary: "An apple", Text: "An apple", Content: "<p>An apple</p>"}}, time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	apple := Rule{Field: "any", Words: []string{"apple"}, Except: []string{"recipe"}, Action: "read"}
	if seen, err := s.PreviewRule(t.Context(), &apple, time.Unix(100, 0), 30, 5); err != nil || seen.Matches != 1 || len(seen.Sample) != 1 || seen.Sample[0].Title != "Apple park" {
		t.Errorf("preview %+v %v", seen, err)
	}
	if n, err := s.AddRule(t.Context(), &apple, time.Unix(200, 0)); err != nil || n != 1 {
		t.Errorf("applied to %d, %v", n, err)
	}
	if err := s.AddWatcher(t.Context(), &Watcher{Words: "-java"}, time.Unix(1, 0)); err == nil {
		t.Error("a watcher of everything but a word")
	}
	if err := s.AddWatcher(t.Context(), &Watcher{Words: `source:s -java`}, time.Unix(1, 0)); err != nil {
		t.Error(err)
	}
}
