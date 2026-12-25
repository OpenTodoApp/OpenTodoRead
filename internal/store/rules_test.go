package store

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRuleConditions(t *testing.T) {
	it := Arrival{SourceID: "s", Folder: "Tech", Title: "SQLite on the edge", Text: "A single file", Author: "Ada", Kind: "podcast", Minutes: 42}
	unknown := it
	unknown.Minutes = 0
	for _, c := range []struct {
		name string
		when []Condition
		want bool
	}{
		{"one of the words", []Condition{{Field: "title", Values: []string{"postgres", "sqlite"}}}, true},
		{"every condition", []Condition{{Field: "title", Values: []string{"sqlite"}}, {Field: "author", Values: []string{"grace"}}}, false},
		{"not these", []Condition{{Field: "title", Values: []string{"sqlite"}}, {Field: "text", Not: true, Values: []string{"file"}}}, false},
		{"one of the sources", []Condition{{Field: "source", Values: []string{"x", "s"}}}, true},
		{"not that source", []Condition{{Field: "kind", Values: []string{"podcast"}}, {Field: "source", Not: true, Values: []string{"s"}}}, false},
		{"folder", []Condition{{Field: "folder", Values: []string{"Tech"}}}, true},
		{"kind", []Condition{{Field: "kind", Values: []string{"article"}}}, false},
		{"longer", []Condition{{Field: "longer", Minutes: 40}}, true},
		{"shorter", []Condition{{Field: "shorter", Minutes: 42}}, false},
	} {
		r := Rule{When: c.when, Then: []Action{{Do: "read"}}}
		if err := r.Check(); err != nil {
			t.Fatal(c.name, err)
		}
		if got := r.Matches(&it); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	for _, field := range []string{"longer", "shorter"} {
		if (&Rule{When: []Condition{{Field: field, Minutes: 1}}}).Matches(&unknown) {
			t.Errorf("an unknown length is %s", field)
		}
	}
}

func TestRuleCheck(t *testing.T) {
	word := Condition{Field: "title", Values: []string{"x"}}
	read := []Action{{Do: "read"}}
	for name, r := range map[string]Rule{
		"nothing":             {},
		"no action":           {When: []Condition{word}},
		"only what is left":   {When: []Condition{{Field: "title", Not: true, Values: []string{"x"}}}, Then: read},
		"an unknown field":    {When: []Condition{{Field: "colour", Values: []string{"x"}}}, Then: read},
		"an unknown kind":     {When: []Condition{{Field: "kind", Values: []string{"film"}}}, Then: read},
		"no minutes":          {When: []Condition{{Field: "longer"}}, Then: read},
		"no values":           {When: []Condition{{Field: "source", Values: []string{" "}}}, Then: read},
		"read and later":      {When: []Condition{word}, Then: []Action{{Do: "read"}, {Do: "later"}}},
		"twice the same":      {When: []Condition{word}, Then: []Action{{Do: "label", Label: "A"}, {Do: "label", Label: "a"}}},
		"a label too long":    {When: []Condition{word}, Then: []Action{{Do: "label", Label: strings.Repeat("é", 41)}}},
		"a label's name":      {When: []Condition{word}, Then: []Action{{Do: "label", Label: " "}}},
		"until when":          {When: []Condition{word}, Then: []Action{{Do: "later", Until: "never"}}},
		"short, later":        {Field: "title", Words: []string{"x"}, Action: "later"},
		"short, no such word": {Field: "source", Words: []string{"x"}, Action: "read"},
	} {
		if err := r.Check(); !errors.Is(err, ErrRule) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The two forms are the same rule; the short one is empty when it cannot say it.
	short := Rule{SourceID: "s", Field: "any", Words: []string{"x"}, Except: []string{"y"}, Action: "label", Label: "L"}
	if err := short.Check(); err != nil || len(short.When) != 3 || short.Then[0].Label != "L" {
		t.Fatalf("%+v %v", short, err)
	}
	long := Rule{When: short.When, Then: short.Then}
	if err := long.Check(); err != nil || long.SourceID != "s" || long.Field != "any" || !slices.Equal(long.Except, []string{"y"}) || long.Label != "L" {
		t.Errorf("%+v %v", long, err)
	}
	long.Then = append(long.Then, Action{Do: "keep"})
	if err := long.Check(); err != nil || long.Field != "" || len(long.Words) != 0 || long.Action != "" {
		t.Errorf("a rule the short form cannot say: %+v %v", long, err)
	}
}

// Rules made before they had lists of conditions (migration 46) are the same rules.
func TestOldRulesBecomeConditions(t *testing.T) {
	dir := t.TempDir()
	oldDatabase(t, dir, 45,
		`INSERT INTO rules (id, source_id, field, words, but_not, action, label, hits, created_at) VALUES
		 ('b', '', 'title', '["a, b", "\"C++\""]', '[]', 'read', '', 7, 2), ('a', 's', 'any', '["x"]', '["y"]', 'label', 'It''s "so"', 0, 1)`)
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	rules, err := s.Rules(t.Context())
	if err != nil || len(rules) != 2 {
		t.Fatal(rules, err)
	}
	a, b := rules[0], rules[1]
	if a.SourceID != "s" || a.Field != "any" || a.Except[0] != "y" || a.Action != "label" || a.Label != `It's "so"` || len(a.When) != 3 || !a.When[1].Not {
		t.Errorf("%+v", a)
	}
	if b.ID != "b" || b.Hits != 7 || b.Paused || !slices.Equal(b.Words, []string{"a, b", `"C++"`}) || b.Action != "read" || len(b.When) != 1 {
		t.Errorf("%+v", b)
	}
	if shelf, err := s.Shelf(t.Context(), time.Unix(0, 0)); err != nil || len(shelf.Collections) != 1 {
		t.Errorf("a rule's collection is on the shelf: %+v %v", shelf, err)
	}
	if err := s.ShareLabel(t.Context(), `It's "so"`, nil, time.Unix(1, 0)); err != nil {
		t.Errorf("a rule's collection can be shared: %v", err)
	}
}

func TestRuleActionsAndPause(t *testing.T) {
	s, err := Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.Local) // a Wednesday
	src, err := s.Subscribe(t.Context(), "https://s.example/feed", "S", "", "Audio", now)
	if err != nil {
		t.Fatal(err)
	}
	add := func(guid string, seconds int) int64 {
		t.Helper()
		if _, err := s.AddItems(t.Context(), src.ID, []NewItem{{GUID: guid, Title: "Episode " + guid, Published: now, EnclosureURL: "https://s.example/" + guid, EnclosureType: "audio/mpeg", Seconds: seconds},
			{GUID: guid + "text", Title: "Text " + guid, Published: now, Content: strings.Repeat("a word ", 5000)}}, now); err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := s.db.QueryRowContext(t.Context(), "SELECT id FROM items WHERE guid = ?", guid).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	short, long := add("short", 600), add("long", 3600)
	r := Rule{When: []Condition{{Field: "kind", Values: []string{"podcast"}}, {Field: "folder", Values: []string{"Audio"}}, {Field: "longer", Minutes: 40}},
		Then: []Action{{Do: "later", Until: "weekend"}, {Do: "label", Label: "Long"}, {Do: "keep"}}}
	seen, err := s.PreviewRule(t.Context(), &r, now, 30, 5)
	if err != nil || seen.Matches != 1 || seen.Total != 4 || seen.Unread != 1 || len(seen.PerDay) != 30 || seen.PerDay[29] != 1 || seen.Sample[0].ID != long {
		t.Fatalf("preview %+v %v", seen, err)
	}
	if n, err := s.AddRule(t.Context(), &r, now); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	it, err := s.Item(t.Context(), long)
	saturday := time.Date(2026, 12, 26, 9, 0, 0, 0, time.Local)
	if err != nil || !it.LaterUntil.Equal(saturday) || it.Kept == 0 || !slices.Equal(it.Labels, []string{"Long"}) {
		t.Errorf("%+v %v", it, err)
	}
	if it, _ := s.Item(t.Context(), short); !it.LaterAt.IsZero() || it.Kept != 0 {
		t.Errorf("a short one is not taken: %+v", it)
	}
	// What the person put off stays as they chose.
	if err := s.SetLater(t.Context(), long, now, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ChangeRule(t.Context(), &r, nil, now); err != nil {
		t.Fatal(err)
	}
	if it, _ := s.Item(t.Context(), long); !it.LaterUntil.IsZero() {
		t.Errorf("a rule changes when the person put an article off: %v", it.LaterUntil)
	}

	on, off := false, true
	only := Rule{ID: r.ID}
	if _, err := s.ChangeRule(t.Context(), &only, &off, now); err != nil || !only.Paused || len(only.When) != 3 {
		t.Fatalf("paused %+v %v", only, err)
	}
	if it, _ := s.Item(t.Context(), add("paused", 3600)); !it.LaterAt.IsZero() {
		t.Error("a paused rule acts")
	}
	if n, err := s.ChangeRule(t.Context(), &Rule{ID: r.ID, When: r.When, Then: r.Then}, nil, now); err != nil || n != 0 {
		t.Errorf("a paused rule acts when changed: %d %v", n, err)
	}
	only = Rule{ID: r.ID}
	if n, err := s.ChangeRule(t.Context(), &only, &on, now); err != nil || n != 0 || only.Paused {
		t.Errorf("resumed %d %+v %v", n, only, err)
	}
	if it, _ := s.Item(t.Context(), add("after", 3600)); it.LaterAt.IsZero() {
		t.Error("a rule started again does not act")
	}
	// Who knows only the short form cannot make a rule forget the rest of it.
	if _, err := s.ChangeRule(t.Context(), &Rule{ID: r.ID, Field: "title", Words: []string{"x"}, Action: "read"}, nil, now); !errors.Is(err, ErrShortRule) {
		t.Error(err)
	}
}
