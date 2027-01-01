package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/names"
)

// atlasOf is a store with articles of two sources, read for names.
func atlasOf(t *testing.T) (*Store, func(guid string) int64) {
	t.Helper()
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	for source, texts := range map[string][][2]string{
		"one": {{"a", "We met Sam Altman of OpenAI. Altman likes Italy."}, {"b", "They saw Sam Altman again, in Italy."}, {"c", "They say that Altman is late."}},
		"two": {{"d", "Ieri Sam Altman era in Italia con la gente di OpenAI."}, {"e", "We read Footer Thing and nothing."}},
	} {
		src, err := s.Subscribe(ctx, "https://"+source+".example/feed", source, "", "", now)
		if err != nil {
			t.Fatal(err)
		}
		var items []NewItem
		for _, x := range texts {
			items = append(items, NewItem{GUID: x[0], URL: "https://x.example/" + x[0], Title: "about " + x[0], Content: "<p>" + x[1] + "</p>", Published: now.Add(-time.Hour)})
		}
		if _, err := s.AddItems(ctx, src.ID, items, now); err != nil {
			t.Fatal(err)
		}
	}
	readNames(t, s)
	return s, func(guid string) (id int64) {
		if err := s.db.QueryRowContext(context.WithoutCancel(ctx), "SELECT id FROM items WHERE guid = ?", guid).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
}

// readNames reads what waits, as the server does, and says how much it was.
func readNames(t *testing.T, s *Store) int {
	t.Helper()
	waiting, err := s.Unnamed(t.Context(), 100)
	if err != nil {
		t.Fatal(err)
	}
	var read []Named
	for _, w := range waiting {
		read = append(read, Named{ID: w.ID, Kept: w.Kept, Names: names.Of(w.Title, w.Content[min(3, len(w.Content)):], 20, nil)})
	}
	if err := s.SetNames(t.Context(), read); err != nil {
		t.Fatal(err)
	}
	return len(waiting)
}

func find(t *testing.T, s *Store, name string) int64 {
	t.Helper()
	e, err := s.FindEntity(t.Context(), name)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return e.ID
}

func countOf(t *testing.T, s *Store, id int64) int {
	t.Helper()
	n, err := s.CountItems(t.Context(), Query{Entity: id, Now: time.Unix(1_800_000_000, 0)})
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestNamesOfArticles(t *testing.T) {
	ctx := t.Context()
	s, id := atlasOf(t)
	if n := readNames(t, s); n != 0 {
		t.Fatalf("%d read twice", n)
	}
	sam, italy := find(t, s, "sam altman"), find(t, s, "Italia")
	if countOf(t, s, sam) != 3 || countOf(t, s, italy) != 3 || find(t, s, "Italy") != italy {
		t.Fatalf("Sam Altman in %d, Italy in %d", countOf(t, s, sam), countOf(t, s, italy))
	}
	if e, _ := s.EntityByID(ctx, sam); e.Kind != Person {
		t.Errorf("Sam Altman is %q", e.Kind)
	}
	top, err := s.Atlas(ctx, "", 10)
	if err != nil || len(top) < 3 || top[0].Count != 3 || top[1].Count != 3 || top[2].Name != "OpenAI" {
		t.Errorf("atlas %v %v", top, err)
	}
	beside, err := s.Beside(ctx, sam, 5)
	if err != nil || len(beside) != 2 || beside[0].Count != 3 && beside[0].Count != 2 {
		t.Errorf("beside %v %v", beside, err)
	}
	ties, err := s.Ties(ctx, []int64{sam, italy})
	if err != nil || len(ties) != 1 || ties[0].N != 3 {
		t.Errorf("ties %v %v", ties, err)
	}
	sources, err := s.NameSources(ctx, sam, 5)
	if err != nil || len(sources) != 2 || sources[0].Title != "one" || sources[0].Count != 2 {
		t.Errorf("sources %v %v", sources, err)
	}
	if found, err := s.SearchNames(ctx, "alt", "", 5); err != nil || len(found) != 2 || found[0].ID != sam {
		t.Errorf("found %v %v", found, err)
	}
	if found, err := s.SearchNames(ctx, "100%_", "", 5); err != nil || len(found) != 0 {
		t.Errorf("signs found %v %v", found, err)
	}
	of, err := s.ItemNames(ctx, id("a"), 9)
	if err != nil || len(of) != 3 || of[0].Others == 0 {
		t.Errorf("names of a %v %v", of, err)
	}
}

func TestPersonJoinsNames(t *testing.T) {
	ctx := t.Context()
	s, id := atlasOf(t)
	sam, altman, open := find(t, s, "Sam Altman"), find(t, s, "Altman"), find(t, s, "OpenAI")
	if like, err := s.Resembling(ctx, sam, 5); err != nil || len(like) != 1 || like[0].ID != altman {
		t.Fatalf("like %v %v", like, err)
	}
	join := func(from, to int64) error { return s.ChangeName(ctx, from, NameChange{Same: &to}) }
	if err := join(altman, sam); err != nil {
		t.Fatal(err)
	}
	if countOf(t, s, sam) != 4 || find(t, s, "altman") != sam {
		t.Fatalf("joined: %d articles", countOf(t, s, sam))
	}
	// A name never points at one that points further, nor at itself.
	if err := join(sam, open); err != nil {
		t.Fatal(err)
	}
	if find(t, s, "altman") != open || countOf(t, s, open) != 4 {
		t.Fatal("a chain of names")
	}
	if err := join(open, altman); !errors.Is(err, ErrName) {
		t.Fatalf("a circle: %v", err)
	}
	if err := join(sam, 0); err != nil {
		t.Fatal(err)
	}
	if err := join(altman, 0); err != nil {
		t.Fatal(err)
	}
	if countOf(t, s, sam) != 3 || countOf(t, s, altman) != 1 {
		t.Fatal("taken back, something is missing")
	}
	// What is no name is nowhere, and stays so for what comes.
	yes, no := true, false
	if err := s.ChangeName(ctx, open, NameChange{Hidden: &yes}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindEntity(ctx, "OpenAI"); !errors.Is(err, ErrNotFound) {
		t.Errorf("hidden, found: %v", err)
	}
	if of, _ := s.ItemNames(ctx, id("a"), 9); len(of) != 2 {
		t.Errorf("hidden, in the article: %v", of)
	}
	if err := s.ForgetEntities(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.ChangeName(ctx, open, NameChange{Hidden: &no}); err != nil || find(t, s, "OpenAI") != open {
		t.Errorf("not back: %v", err)
	}
	planet, org := "planet", Org
	if err := s.ChangeName(ctx, open, NameChange{Kind: &planet}); !errors.Is(err, ErrName) {
		t.Errorf("a planet: %v", err)
	}
	if err := s.ChangeName(ctx, open, NameChange{Kind: &org}); err != nil {
		t.Error(err)
	}
	if err := s.ChangeName(ctx, 999, NameChange{Kind: &org}); !errors.Is(err, ErrNotFound) {
		t.Errorf("none: %v", err)
	}
}

// Who says what a name is: the person over the model, the model over a guess.
func TestKindsOfNames(t *testing.T) {
	ctx := t.Context()
	s, id := atlasOf(t)
	now := time.Unix(1_800_000_000, 0)
	tell := func(kind, name string) {
		t.Helper()
		if err := s.SetEntities(ctx, id("a"), "m", []Entity{{Kind: kind, Name: name}}, now); err != nil {
			t.Fatal(err)
		}
	}
	open := find(t, s, "OpenAI")
	tell(Org, "OpenAI")
	if e, _ := s.EntityByID(ctx, open); find(t, s, "openai") != open || e.Kind != Org {
		t.Fatalf("the model made another OpenAI, or did not say what it is: %v", e)
	}
	// A subject does not turn a place into one; another kind of thing is another name.
	italy := find(t, s, "Italy")
	tell(Topic, "italy")
	if e, _ := s.EntityByID(ctx, italy); e.Kind != Place || find(t, s, "italy") != italy {
		t.Errorf("Italy is %v", e)
	}
	tell(Person, "OpenAI")
	if find(t, s, "OpenAI") == open {
		t.Error("a person and an organisation are one")
	}
	place := Place
	if err := s.ChangeName(ctx, find(t, s, "Sam Altman"), NameChange{Kind: &place}); err != nil {
		t.Fatal(err)
	}
	sam := find(t, s, "Sam Altman")
	tell(Org, "Sam Altman")
	if e, _ := s.EntityByID(ctx, sam); e.Kind != Place || find(t, s, "Sam Altman") != sam {
		t.Errorf("the model overrides the person: %v", e)
	}
}

// An article whose text changes is read again; what the model said of it stays, and names nothing has any more go.
func TestChangedTextIsReadAgain(t *testing.T) {
	ctx := t.Context()
	s, id := atlasOf(t)
	now := time.Unix(1_800_000_000, 0)
	if err := s.SetEntities(ctx, id("e"), "m", []Entity{{Kind: Topic, Name: "reading"}}, now); err != nil {
		t.Fatal(err)
	}
	var source string
	if err := s.db.QueryRowContext(ctx, "SELECT source_id FROM items WHERE guid = 'e'").Scan(&source); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddItems(ctx, source, []NewItem{{GUID: "e", URL: "https://x.example/e", Title: "about e", Content: "<p>We read of Nokia.</p>"}}, now); err != nil {
		t.Fatal(err)
	}
	if n := readNames(t, s); n != 1 {
		t.Fatalf("%d read again", n)
	}
	if err := s.ForgetEntities(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindEntity(ctx, "Footer Thing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("the old name: %v", err)
	}
	if countOf(t, s, find(t, s, "Nokia")) != 1 || countOf(t, s, find(t, s, "reading")) != 1 {
		t.Error("the new name, or what the model said, is missing")
	}
	// Kept, it is read too, and counts once.
	it, err := s.Item(ctx, id("e"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keep(ctx, it, "", "", now); err != nil {
		t.Fatal(err)
	}
	if n := readNames(t, s); n != 1 {
		t.Fatalf("%d kept read", n)
	}
	if kept, err := s.KeptNaming(ctx, find(t, s, "Nokia"), 9); err != nil || len(kept) != 1 {
		t.Errorf("kept %v %v", kept, err)
	}
	if found, _ := s.SearchNames(ctx, "nokia", "", 5); len(found) != 1 || found[0].Count != 1 {
		t.Errorf("counted twice: %v", found)
	}
}

// The names the model found before the atlas keep their articles and the watchers on them; two that are one now are joined.
func TestNamesBeforeTheAtlas(t *testing.T) {
	dir := t.TempDir()
	oldDatabase(t, dir, atlasVersion-1,
		"INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES ('s', 'https://s.example', 'S', '', 1800, 0, 1)",
		"INSERT INTO subscriptions (source_id, created_at) VALUES ('s', 1)",
		`INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
			(1, 's', '1', '', 'a', '', '', '', 1, 1), (2, 's', '2', '', 'b', '', '', '', 1, 1)`,
		"INSERT INTO entities (id, kind, name, key) VALUES (5, 'place', 'Italy', 'italy'), (6, 'place', 'Italia', 'italia'), (7, 'org', 'SQLite', 'sqlite')",
		"INSERT INTO item_entities VALUES (1, 5), (2, 6), (2, 7)",
		`INSERT INTO watchers (id, name, words, entity_id, created_at, seen_id, told_id, told_at) VALUES ('w', 'Italy', '', 6, 1, 0, 0, 0)`)
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if italy := find(t, s, "italia"); italy != 5 || countOf(t, s, 5) != 2 {
		t.Errorf("Italy is %d, in %d", italy, countOf(t, s, 5))
	}
	if e, err := s.EntityByID(t.Context(), 7); err != nil || e.Name != "SQLite" || countOf(t, s, 7) != 1 {
		t.Errorf("SQLite: %v %v", e, err)
	}
	var watched int64
	if err := s.db.QueryRowContext(t.Context(), "SELECT entity_id FROM watchers").Scan(&watched); err != nil || watched != 5 {
		t.Errorf("the watcher looks for %d: %v", watched, err)
	}
}
