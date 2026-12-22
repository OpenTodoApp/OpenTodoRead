package store

import (
	"testing"
	"time"
)

// What was saved up to 0.3 is in the memory after the upgrade, once, with the day it was saved, and rules that saved
// keep.
func TestSavedArticlesMoveToTheMemory(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	oldDatabase(t, dir, savedVersion-1,
		`INSERT INTO owner (id, email, name, password, created_at) VALUES ('ada', 'ada@example.com', 'Ada', 'x', 1)`,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES
		 ('f', 'https://f.example/feed', 'Followed', '', 1800, 0, 1), ('left', 'https://left.example/feed', 'Left', '', 1800, 0, 1)`,
		`INSERT INTO subscriptions (source_id, title, created_at) VALUES ('f', 'My name', 1)`,
		`INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
		 (1, 'f', '1', 'https://f.example/1', 'From its page', 'Bo', '<p>Only the start</p>', 'start', 5, 5),
		 (2, 'left', '2', 'https://left.example/2', 'Not followed any more', '', '<p>Some <b>bold</b> words</p>', '', 6, 5),
		 (3, 'f', '3', 'https://f.example/3', 'Kept too', '', '<p>x</p>', '', 7, 5),
		 (4, 'f', '4', 'https://f.example/4', 'Only read', '', '<p>x</p>', '', 8, 5),
		 (5, 'f', '5', 'https://f.example/5', 'Without a text', '', '', 'Its summary', 9, 5)`,
		`INSERT INTO item_pages (item_id, content, text) VALUES (1, '<p>The whole of it, with whales</p>', 'The whole of it, with whales')`,
		`INSERT INTO item_states (item_id, read_at, saved_at) VALUES (1, 0, 300), (2, 9, 100), (3, 0, 400), (4, 9, 0), (5, 0, 200)`,
		`INSERT INTO item_labels (item_id, label) VALUES (2, 'Weekend')`,
		`INSERT INTO memory (item_id, url, title, published, content, text, note, kept_at) VALUES (3, 'u', 'Kept too', 7, '<p>x</p>', 'x', 'my note', 250)`,
		`INSERT INTO rules (id, field, words, action, hits, created_at) VALUES ('r1', 'title', '["whale"]', 'save', 7, 1), ('r2', 'title', '["ad"]', 'read', 3, 1)`,
	)
	for range 2 { // the second time there is nothing left to do
		s, err := Open(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		list, err := s.Memory(ctx, MemoryQuery{})
		if err != nil {
			t.Fatal(err)
		}
		// Newest first by the day, not by when it was copied.
		want := []struct {
			title, source string
			at            int64
		}{{"From its page", "My name", 300}, {"Kept too", "", 250}, {"Without a text", "My name", 200}, {"Not followed any more", "Left", 100}}
		if len(list) != len(want) {
			t.Fatalf("%d in the memory, want %d: %+v", len(list), len(want), list)
		}
		for i, w := range want {
			if k := list[i]; k.Title != w.title || k.Source != w.source || !k.KeptAt.Equal(time.Unix(w.at, 0)) {
				t.Errorf("%d: %q from %q at %v, want %+v", i, k.Title, k.Source, k.KeptAt.Unix(), w)
			}
		}
		// The next page goes on by the day too.
		if rest, err := s.Memory(ctx, MemoryQuery{Before: list[1].ID}); err != nil || len(rest) != 2 || rest[0].Title != "Without a text" {
			t.Errorf("the next page: %+v %v", rest, err)
		}
		// With the text of the page, found by its words; the note of what was kept already is still there.
		if found, err := s.Memory(ctx, MemoryQuery{Search: "whales"}); err != nil || len(found) != 1 || found[0].Title != "From its page" {
			t.Errorf("found %+v %v", found, err)
		}
		if list[1].Note != "my note" {
			t.Errorf("the note is %q", list[1].Note)
		}
		// Still listed with its label, though its source is not followed any more.
		if l, err := s.Items(ctx, Query{Label: "Weekend"}); err != nil || len(l) != 1 || l[0].Kept != list[3].ID {
			t.Errorf("with the label: %+v %v", l, err)
		}
		// Nothing goes to OpenTodo, and nothing waits for an AI to place it.
		if w, err := s.OTDWaiting(ctx, []string{MomentKept}, time.Unix(260, 0), 10); err != nil || len(w) != 0 {
			t.Errorf("to OpenTodo: %+v %v", w, err)
		}
		if u, err := s.Unordered(ctx, "", 10); err != nil || len(u) != 1 || u[0].Title != "Kept too" {
			t.Errorf("to place: %+v %v", u, err)
		}
		rules, err := s.Rules(ctx)
		if err != nil || len(rules) != 2 {
			t.Fatalf("rules %+v %v", rules, err)
		}
		for _, r := range rules {
			if r.ID == "r1" && (r.Action != "keep" || r.Hits != 7) {
				t.Errorf("the rule that saved: %+v", r)
			}
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
