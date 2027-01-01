package store

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// What a person chose outlives the KeepItems of its source and the source itself (OpenSpec: reading, "What a person
// chose is kept").
func TestRetentionKeepsWhatAPersonChose(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	src, err := s.Subscribe(ctx, "https://busy.example/feed", "Busy", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	batch := func(from, n int, at time.Time) []NewItem {
		var items []NewItem
		for i := from; i < from+n; i++ {
			items = append(items, NewItem{GUID: fmt.Sprint(i), URL: fmt.Sprintf("https://busy.example/%d", i), Title: fmt.Sprint("post ", i),
				Published: at.Add(time.Duration(i) * time.Second)})
		}
		return items
	}
	if _, err := s.AddItems(ctx, src.ID, batch(0, 11, now), now); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for i, name := range []string{"kept", "later", "collection", "picked", "opentodo", "plain", "read-later", "rule-label", "done-opentodo", "ai-label", "opened"} {
		var id int64
		if err := s.db.QueryRowContext(ctx, "SELECT id FROM items WHERE guid = ?", fmt.Sprint(i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[name] = id
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	it, err := s.Item(ctx, ids["kept"])
	must(err)
	copied, err := s.Keep(ctx, it, "", "", now)
	must(err)
	must(s.SetLater(ctx, ids["later"], now, time.Time{}))
	must(s.SetLater(ctx, ids["read-later"], now, time.Time{}))
	must(s.SetRead(ctx, ids["read-later"], true, now)) // read since: nothing to wait for
	must(s.SetLabel(ctx, ids["collection"], "Weekend", true, now))
	_, err = s.db.ExecContext(ctx, "INSERT INTO item_labels (item_id, label, rule_id) VALUES (?, 'Go', 'r1')", ids["rule-label"])
	must(err)
	must(s.Collect(ctx, map[int64][]string{ids["ai-label"]: {"Databases"}}, "Databases", now))
	must(s.SetPicks(ctx, []Pick{{ItemID: ids["picked"]}}, "rules", now))
	_, err = s.db.ExecContext(ctx, `INSERT INTO otd_tasks (item_id, task_id, sent_at) VALUES (?, 't1', ?), (?, 't2', ?)`,
		ids["opentodo"], now.Unix(), ids["done-opentodo"], now.Unix())
	must(err)
	_, err = s.db.ExecContext(ctx, "UPDATE otd_tasks SET closed_at = ? WHERE task_id = 't2'", now.Unix())
	must(err)

	must(s.Opened(ctx, ids["opened"], now))
	must(s.SetRead(ctx, ids["opened"], true, now)) // read: to be found again

	// A busy source: KeepItems newer articles push the first eleven out, but not what was chosen.
	later := now.Add(time.Hour)
	if _, err := s.AddItems(ctx, src.ID, batch(100, KeepItems, later), later); err != nil {
		t.Fatal(err)
	}
	kept := func() map[string]bool {
		t.Helper()
		out := map[string]bool{}
		for name, id := range ids {
			var n int
			must(s.db.QueryRowContext(ctx, "SELECT count(*) FROM items WHERE id = ?", id).Scan(&n))
			out[name] = n == 1
		}
		return out
	}
	want := map[string]bool{"kept": true, "later": true, "collection": true, "picked": true, "opentodo": true, "opened": true,
		"plain": false, "read-later": false, "rule-label": false, "ai-label": false, "done-opentodo": false}
	if got := kept(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("after a busy fetch kept %v, want %v", got, want)
	}

	// Unfollowed: the sweep keeps the source while it holds a chosen article, never fetches it, and the kept one is
	// still there to read.
	must(s.Unsubscribe(ctx, src.ID))
	must(s.RemoveExpired(ctx, later.Add(time.Hour)))
	var left int
	must(s.db.QueryRowContext(ctx, "SELECT count(*) FROM items WHERE source_id = ?", src.ID).Scan(&left))
	if left != 6 {
		t.Fatalf("after unfollowing %d articles left, want the 6 chosen", left)
	}
	due, err := s.DueSources(ctx, later.Add(48*time.Hour), 10)
	must(err)
	if len(due) != 0 {
		t.Fatalf("a source not followed is still fetched: %v", due)
	}
	list, err := s.Items(ctx, Query{})
	must(err)
	if len(list) != 2 || list[0].ID != ids["opened"] || list[1].ID != ids["kept"] {
		t.Fatalf("listed after unfollowing: %v", list)
	}

	// Once nothing is chosen, the source goes with its articles.
	must(s.Forget(ctx, copied.ID))
	_, err = s.db.ExecContext(ctx, "DELETE FROM item_states; DELETE FROM item_labels; DELETE FROM picks; DELETE FROM otd_tasks")
	must(err)
	must(s.RemoveExpired(ctx, later.Add(2*time.Hour)))
	var sources int
	must(s.db.QueryRowContext(ctx, "SELECT count(*) FROM sources").Scan(&sources))
	if sources != 0 {
		t.Fatalf("%d sources left, want none", sources)
	}
}

// A feed with more articles than are kept gives each of them once: what was read does not come back as new, whether its
// articles have a date or not (issue 323).
func TestALongFeedGivesEachArticleOnce(t *testing.T) {
	for _, dated := range []bool{false, true} {
		t.Run(fmt.Sprintf("dated %v", dated), func(t *testing.T) {
			ctx := t.Context()
			s, err := Open(ctx, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = s.Close() })
			now := time.Unix(1_800_000_000, 0)
			src, err := s.Subscribe(ctx, "https://long.example/feed", "Long", "", "", now)
			if err != nil {
				t.Fatal(err)
			}
			const inFeed = KeepItems + 300
			fetch := func(newest int) int {
				t.Helper()
				var items []NewItem
				for i := newest - inFeed + 1; i <= newest; i++ {
					it := NewItem{GUID: fmt.Sprint(i), URL: fmt.Sprintf("https://long.example/%d", i), Title: fmt.Sprint("post ", i)}
					if dated {
						it.Published = now.Add(time.Duration(i-10_000) * time.Hour)
					}
					items = append(items, it)
				}
				now = now.Add(time.Hour)
				added, err := s.AddItems(ctx, src.ID, items, now)
				if err != nil {
					t.Fatal(err)
				}
				return added
			}
			unread := func() (n int) {
				t.Helper()
				n, err := s.CountItems(ctx, Query{Unread: true, Now: now})
				if err != nil {
					t.Fatal(err)
				}
				return n
			}
			if added := fetch(1000); added != KeepItems {
				t.Fatalf("%d came at first, want the newest %d", added, KeepItems)
			}
			if _, err := s.ItemOf(ctx, src.ID, "1000"); err != nil {
				t.Fatal("the newest is not among them:", err)
			}
			if _, err := s.MarkAllRead(ctx, Query{}, 1<<40, now); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				if added := fetch(1000); added != 0 || unread() != 0 {
					t.Fatalf("the same feed again: %d came, %d unread", added, unread())
				}
			}
			if added := fetch(1002); added != 2 || unread() != 2 {
				t.Fatalf("two new ones: %d came, %d unread", added, unread())
			}
			if added := fetch(1002); added != 0 || unread() != 2 {
				t.Fatalf("again: %d came, %d unread", added, unread())
			}
		})
	}
}

// A feed that names its articles anew at every fetch does not fill the disk: what is noted of those there was no room for
// has an end, and those the feed still has are still known.
func TestAFeedOfNewNamesHasAnEnd(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	src, err := s.Subscribe(ctx, "https://anew.example/feed", "Anew", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 30_000)
	fetch := func(at int) (added int) {
		items := make([]NewItem, KeepItems+100)
		for i := range items {
			items[i] = NewItem{GUID: fmt.Sprint(at, " ", i, long), URL: "https://anew.example/", Title: "post"}
		}
		if added, err = s.AddItems(ctx, src.ID, items, now.Add(time.Duration(at)*time.Hour)); err != nil {
			t.Fatal(err)
		}
		return added
	}
	for at := range 4 {
		fetch(at)
	}
	var noted int
	if err := s.db.QueryRowContext(ctx, "SELECT sum(length(url)) FROM page_links").Scan(&noted); err != nil {
		t.Fatal(err)
	}
	if noted == 0 || noted > mostLeft {
		t.Fatalf("%d bytes noted of a source, want some and at most %d", noted, mostLeft)
	}
	if added := fetch(3); added != 0 {
		t.Fatalf("%d articles came back as new", added)
	}
}
