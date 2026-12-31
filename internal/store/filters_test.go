package store

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// The filters of a search (words.Filter), in the lists, in a watcher that is a view, and in the memory.
func TestFilters(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	long := "<p>" + strings.Repeat("a word ", 230*12) + "</p>" // 12 minutes
	oldDatabase(t, dir, 52,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES
		 ('s', 'https://s.example/feed', 'S', '', 1800, 0, 1), ('m', 'mail:a@b.example', 'M', '', 1800, 0, 1)`,
		`INSERT INTO subscriptions (source_id, created_at) VALUES ('s', 1), ('m', 1)`)
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	ago := func(days int) time.Time { return now.AddDate(0, 0, -days) }
	if _, err := s.AddItems(ctx, "s", []NewItem{
		{GUID: "1", Title: "long", Content: long, Published: ago(1)},
		{GUID: "2", Title: "start", Content: "<p>only the start</p>", Published: ago(10)},
		{GUID: "3", Title: "episode", EnclosureURL: "https://s.example/a.mp3", EnclosureType: "audio/mpeg", Seconds: 25 * 60, Published: ago(20)},
	}, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddItems(ctx, "m", []NewItem{{GUID: "4", Title: "letter", Content: long, Published: ago(40)}}, now); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{
		`INSERT INTO item_states (item_id, read_at) SELECT id, 1 FROM items WHERE title = 'start'`,
		`INSERT INTO item_states (item_id, later_at) SELECT id, 1 FROM items WHERE title = 'episode'`,
		`INSERT INTO memory (item_id, url, title, published, content, text, kept_at) SELECT id, 'https://s.example/letter', title, 7, content, 'x', ` +
			`unixepoch('2026-12-20') FROM items WHERE title = 'letter'`,
	} {
		if _, err := s.db.ExecContext(ctx, change); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddItems(ctx, "s", []NewItem{
		{GUID: "b", Title: "book", Content: long, Published: ago(400)},
		{GUID: "p", Title: "paper", URL: "https://export.arxiv.org/abs/1", Content: long, Published: ago(401)},
		{GUID: "v", Title: "video", URL: "https://www.youtube.com/watch?v=abcdefghijk", Published: ago(402)},
		{GUID: "c", Title: "channel", URL: "https://www.youtube.com/@somebody", Published: ago(403)},
	}, now); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{
		`INSERT INTO item_files (item_id, name, type, hash, size) SELECT id, title, iif(title = 'book', 'application/epub+zip', 'application/pdf'), title, 1
		 FROM items WHERE title IN ('book', 'paper')`,
		`INSERT INTO item_labels (item_id, label) SELECT id, 'To Cité' FROM items WHERE title IN ('book', 'video')`,
		`INSERT INTO item_labels (item_id, label) SELECT id, 'to cite later' FROM items WHERE title = 'paper'`,
		`INSERT INTO item_states (item_id, opened_at, read_at) SELECT id, iif(title = 'channel', 0, 1), iif(title = 'video', 1, 0)
		 FROM items WHERE title IN ('book', 'video', 'channel')`,
	} {
		if _, err := s.db.ExecContext(ctx, change); err != nil {
			t.Fatal(err)
		}
	}
	for typed, want := range map[string]string{
		"kind:book": "book", "kind:pdf": "paper", "kind:video": "video", "kind:book,pdf": "book paper", "-kind:book,pdf,video before:2026": "channel",
		"kind:podcast,video": "episode video", "kind:article before:2026": "book paper video channel",
		`collection:"to cite"`: "book video", "collection:to": "", `collection:"to cite","to cite later" -kind:video`: "book paper",
		"is:started": "book", "is:new before:2026": "paper channel", "stato:maiaperto before:2026": "paper channel", "is:started,read": "start book video", "site:arxiv.org": "paper", "site:youtube.com kind:video": "video", "-site:youtube.com before:2026": "book paper",
	} {
		list, err := s.Items(ctx, Query{Search: typed, Now: now})
		var got []string
		for _, it := range list {
			got = append(got, it.Title)
		}
		if g := strings.Join(got, " "); err != nil || g != want {
			t.Errorf("%q finds %q, want %q (%v)", typed, g, want, err)
		}
	}
	// What follows is about the first four.
	if _, err := s.db.ExecContext(ctx, "DELETE FROM items WHERE title IN ('book', 'paper', 'video', 'channel')"); err != nil {
		t.Fatal(err)
	}
	titles := map[string]string{
		"kind:podcast": "episode", "kind:newsletter": "letter", "kind:article": "long start", "-kind:article": "episode letter",
		"is:unread": "long letter", "is:read": "start", "is:later": "episode", "is:kept": "letter", "-is:kept is:unread": "long",
		"minutes:10-15": "long letter", "minutes:<10": "", "minutes:>20": "episode", "minutes:25": "long episode letter",
		"-minutes:>5": "start", "after:14d": "long start", "before:2026-12-01": "letter", "after:2026-12 before:2026-12-10": "episode",
		"kind:article long": "long",
	}
	for typed, want := range titles {
		list, err := s.Items(ctx, Query{Search: typed, Now: now})
		if err != nil {
			t.Fatal(typed, err)
		}
		var got []string
		for _, it := range list {
			got = append(got, it.Title)
		}
		if g := strings.Join(got, " "); g != want {
			t.Errorf("%q finds %q, want %q", typed, g, want)
		}
	}
	for typed, want := range map[string]int{"after:7d": 1, "after:2d": 0, "before:2026-12-21": 1, "minutes:>10": 1, "minutes:<5": 0, "site:s.example": 1, "site:example.com": 0, "kind:newsletter": 0, "collection:x": 0, "is:unread": 0} {
		list, err := s.Memory(ctx, MemoryQuery{Terms: words.Parse(typed), Now: now})
		if err != nil || len(list) != want {
			t.Errorf("memory %q finds %d, want %d (%v)", typed, len(list), want, err)
		}
	}
	// A view of filters alone has nothing new to say; one that names something does.
	for _, w := range []string{"kind:podcast", "kind:podcast after:7d fresh"} {
		if err := s.AddWatcher(ctx, &Watcher{Words: w}, now); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.AddWatcher(ctx, &Watcher{Words: "-kind:podcast"}, now); !errors.Is(err, ErrWatcher) {
		t.Errorf("a view of nothing: %v", err)
	}
	if _, err := s.AddItems(ctx, "s", []NewItem{{GUID: "5", Title: "fresh", EnclosureURL: "https://s.example/b.mp3", EnclosureType: "audio/mpeg", Published: now}}, now); err != nil {
		t.Fatal(err)
	}
	if all, err := s.Watchers(ctx, now); err != nil || len(all) != 2 || all[0].New != 0 || all[1].New != 1 {
		t.Errorf("watchers %+v %v", all, err)
	}
	if _, _, err := s.AddMute(ctx, "kind:podcast", time.Time{}, now); !errors.Is(err, ErrMute) {
		t.Errorf("a whole kind muted: %v", err)
	}
	// What is muted stays out of a view, and a search by name finds it.
	if _, _, err := s.AddMute(ctx, "fresh", time.Time{}, now); err != nil {
		t.Fatal(err)
	}
	for typed, want := range map[string]int{"kind:podcast": 1, "kind:podcast fresh": 1} {
		if n, err := s.CountItems(ctx, Query{Search: typed, Now: now}); err != nil || n != want {
			t.Errorf("muted, %q: %d %v", typed, n, err)
		}
	}
}

// What a watcher found since then is what a search finds, of what came after it.
func TestASearchAfterAnArticle(t *testing.T) {
	ctx := t.Context()
	s := opened(t)
	now := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	followed, err := s.Subscribe(ctx, "https://s.example/feed", "S", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	src := followed.ID
	add := func(titles ...string) {
		for _, title := range titles {
			if _, err := s.AddItems(ctx, src, []NewItem{{GUID: title, Title: title, Published: now}}, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	add("old whale", "old whale harbour")
	from, err := s.newest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	add("new whale", "new whale harbour", "new harbour")
	for typed, want := range map[string]int{"whale": 2, "whale -harbour": 1, "-whale": 1, "title:harbour": 2, "old": 0} {
		list, err := s.Items(ctx, Query{Search: typed, After: from, Now: now})
		if err != nil || len(list) != want {
			t.Errorf("%q lists %d, want %d (%v)", typed, len(list), want, err)
		}
		if n, err := s.CountItems(ctx, Query{Search: typed, After: from, Now: now}); err != nil || n != want {
			t.Errorf("%q counts %d, want %d (%v)", typed, n, want, err)
		}
	}
}
