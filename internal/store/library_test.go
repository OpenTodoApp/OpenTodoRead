package store

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

// Every article has a state, and the lists of the library say where it is by when it was last touched (OpenSpec:
// reading, "Where an article is" and "The library").
func TestLibrary(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	src, err := s.Subscribe(ctx, "https://a.example/feed", "A", "", "", now)
	must(err)
	names := []string{"opened", "read", "skipped", "later", "swept", "rule", "untouched"}
	var items []NewItem
	for i, n := range names {
		items = append(items, NewItem{GUID: n, Title: n, Published: now.Add(-time.Duration(i) * time.Hour)})
	}
	_, err = s.AddItems(ctx, src.ID, items, now)
	must(err)
	id := func(name string) int64 {
		t.Helper()
		got, err := s.ItemOf(ctx, src.ID, name)
		must(err)
		return got
	}
	at := func(hours int) time.Time { return now.Add(time.Duration(hours) * time.Hour) }
	must(s.Opened(ctx, id("read"), at(1)))
	must(s.SetRead(ctx, id("read"), true, at(1)))
	must(s.SetLater(ctx, id("later"), at(2), time.Time{}))
	must(s.SetRead(ctx, id("skipped"), true, at(3)))
	must(s.Opened(ctx, id("opened"), at(4)))
	// Many at once, and what a rule does, are not the person's touch.
	_, err = s.MarkItems(ctx, []int64{id("swept")}, true, at(5))
	must(err)
	_, err = s.db.ExecContext(ctx, "INSERT INTO item_states (item_id, later_at) VALUES (?, ?)", id("rule"), at(6).Unix())
	must(err)

	list := func(q Query) (titles []string) {
		t.Helper()
		q.Now, q.Limit = at(9), 2 // by pages
		for {
			page, err := s.Items(ctx, q)
			must(err)
			for _, it := range page {
				titles = append(titles, it.Title)
			}
			if len(page) < q.Limit {
				return titles
			}
			c := page[len(page)-1].Cursor()
			q.Before = &c
		}
	}
	expect := func(shelf string, want ...string) {
		t.Helper()
		if got := list(Query{Shelf: shelf}); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", shelf, got, want)
		}
	}
	expect(ShelfRecent, "opened", "skipped", "later", "read")
	expect(ShelfToRead, "rule", "opened", "later")
	expect(ShelfRead, "read")
	expect(ShelfNew, "skipped", "swept", "untouched")
	state := func(name, want string) {
		t.Helper()
		it, err := s.Item(ctx, id(name))
		must(err)
		if it.State() != want {
			t.Errorf("%s is %s, want %s", name, it.State(), want)
		}
	}
	for name, want := range map[string]string{"opened": StateStarted, "read": StateRead, "skipped": StateSkipped, "later": StateLater, "swept": StateSkipped, "rule": StateLater, "untouched": StateNew} {
		state(name, want)
	}
	// Opened after it was put off, it is started, and still under Later.
	must(s.Opened(ctx, id("later"), at(7)))
	state("later", StateStarted)
	if got := list(Query{Later: true}); !slices.Equal(got, []string{"later", "rule"}) {
		t.Errorf("later: %v", got)
	}

	// The person says where it is, whatever happened before.
	for _, want := range []string{StateRead, StateStarted, StateSkipped, StateNew} {
		must(s.SetState(ctx, id("untouched"), want, at(8)))
		state("untouched", want)
	}
	expect(ShelfRecent, "later", "opened", "skipped", "read") // new is as if never touched
	if err := s.SetState(ctx, id("read"), StateLater, now); !errors.Is(err, ErrState) {
		t.Errorf("later without a time: %v", err)
	}
	if err := s.SetState(ctx, 999, StateRead, now); !errors.Is(err, ErrNotFound) {
		t.Errorf("no such article: %v", err)
	}

	// A collection with an order of its own is listed in it, and a new one comes last.
	for _, n := range []string{"read", "opened", "swept"} {
		must(s.SetLabel(ctx, id(n), "Simple things", true, now))
	}
	if own, err := s.OwnOrder(ctx, "Simple things"); own || err != nil {
		t.Errorf("an order nobody gave: %v %v", own, err)
	}
	_, err = s.db.ExecContext(ctx, "UPDATE item_labels SET place = CASE item_id WHEN ? THEN 1 WHEN ? THEN 2 ELSE 3 END", id("swept"), id("read"))
	must(err)
	must(s.SetLabel(ctx, id("later"), "Simple things", true, now))
	if own, err := s.OwnOrder(ctx, "Simple things"); !own || err != nil {
		t.Errorf("its order: %v %v", own, err)
	}
	if got := list(Query{Label: "Simple things", ByPlace: true}); !slices.Equal(got, []string{"swept", "read", "opened", "later"}) {
		t.Errorf("in its order: %v", got)
	}
	// What was only opened, of a source not followed any more, is found and not expected.
	must(s.Unsubscribe(ctx, src.ID))
	expect(ShelfRead, "read")
	if got := list(Query{Unread: true}); len(got) != 0 {
		t.Errorf("unread of a source not followed: %v", got)
	}
}

// A route becomes a collection in the same order; what was written along it goes to notes, and nothing is lost.
func TestRoutesBecomeCollections(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	recent := time.Now().Add(-time.Hour).Unix()
	oldDatabase(t, dir, collectionsVersion-1,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES ('s', 'https://s.example/feed', 'S', '', 1800, 0, 1)`,
		`INSERT INTO subscriptions (source_id, created_at) VALUES ('s', 1)`,
		`INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
		 (1, 's', '1', 'u1', 'One', '', '', '', 5, 5), (2, 's', '2', 'u2', 'Two', '', '', '', 6, 5), (3, 's', '3', 'u3', 'Left halfway', '', '', '', 7, 5)`,
		`INSERT INTO memory (id, item_id, url, title, published, content, text, note, kept_at) VALUES
		 (1, 1, 'u1', 'One', 5, '', 'one', 'my note', 10), (2, 2, 'u2', 'Two', 6, '', 'two', '', 11), (3, 0, 'https://web.example/page', 'A page', 0, '<p>whales</p>', 'whales', '', 12)`,
		`INSERT INTO item_states (item_id, read_at, opened_at, place) VALUES (1, 20, 20, 0), (3, `+fmt.Sprint(recent)+`, `+fmt.Sprint(recent)+`, 900)`,
		`INSERT INTO routes (id, title, created_at, changed_at) VALUES (1, 'Do simple things last?', 30, 40), (2, 'Only thoughts', 31, 41), (3, 'Empty', 32, 42)`,
		`INSERT INTO route_steps (route_id, place, memory_id, bond, text, created_at) VALUES
		 (1, 0, NULL, '', 'I think so', 30), (1, 1, 2, 'contradicts', 'It broke', 31), (1, 2, 3, '', '', 32), (1, 3, 1, 'supports', '', 33), (1, 4, NULL, '', 'Not always', 34),
		 (2, 0, NULL, '', 'a <b>thought</b>', 31), (2, 1, NULL, '', 'another', 31)`)
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	const name = "Do simple things last?"
	list, err := s.Items(ctx, Query{Label: name, ByPlace: true})
	if err != nil || len(list) != 3 || list[0].Title != "Two" || list[1].Title != "A page" || list[2].Title != "One" {
		t.Fatalf("the collection: %+v %v", list, err)
	}
	if list[1].Kept != 3 || list[1].State() != StateRead || list[1].URL != "https://web.example/page" {
		t.Errorf("the page, an article now: %+v", list[1])
	}
	for id, want := range map[int64]string{
		1: "my note\n\n" + name + " (supports)\n\n" + name + ": Not always",
		2: name + ": I think so\n\n" + name + " (contradicts): It broke", 3: "",
	} {
		if k, err := s.KeptOne(ctx, id); err != nil || k.Note != want {
			t.Errorf("the note of %d: %q %v", id, k.Note, err)
		}
	}
	found, err := s.Memory(ctx, MemoryQuery{Search: "broke"})
	if err != nil || len(found) != 1 || found[0].ID != 2 {
		t.Errorf("a thought is found: %+v %v", found, err)
	}
	found, err = s.Memory(ctx, MemoryQuery{Search: "another thought"})
	if err != nil || len(found) != 1 || found[0].Title != "Only thoughts" {
		t.Errorf("the thoughts of a route without articles: %+v %v", found, err)
	}
	if l, err := s.Labels(ctx); err != nil || len(l) != 1 {
		t.Errorf("collections: %+v %v", l, err)
	}
	// Left halfway before opening stopped being reading, it is still to finish.
	if half, err := s.Items(ctx, Query{Shelf: ShelfToRead}); err != nil || len(half) != 1 || half[0].Title != "Left halfway" {
		t.Errorf("to finish: %+v %v", half, err)
	}
}
