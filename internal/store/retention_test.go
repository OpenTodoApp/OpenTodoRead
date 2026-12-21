package store

import (
	"fmt"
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
	u, err := s.CreateUser(ctx, "ada@example.com", "Ada", "", "owner", now, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	src, err := s.Subscribe(ctx, u.ID, "https://busy.example/feed", "Busy", "", "", now)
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
	if _, err := s.AddItems(ctx, src.ID, batch(0, 10, now), now); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	for i, name := range []string{"saved", "later", "collection", "picked", "opentodo", "plain", "read-later", "rule-label", "done-opentodo"} {
		var id int64
		if err := s.db.QueryRowContext(ctx, "SELECT id FROM items WHERE guid = ?", fmt.Sprint(i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[name] = id
	}
	yes := true
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(s.SetState(ctx, u.ID, ids["saved"], nil, &yes, now))
	must(s.SetLater(ctx, u.ID, ids["later"], now, time.Time{}))
	must(s.SetLater(ctx, u.ID, ids["read-later"], now, time.Time{}))
	must(s.SetState(ctx, u.ID, ids["read-later"], &yes, nil, now)) // read since: nothing to wait for
	must(s.SetLabel(ctx, u.ID, ids["collection"], "Weekend", true))
	_, err = s.db.ExecContext(ctx, "INSERT INTO item_labels (user_id, item_id, label, rule_id) VALUES (?, ?, 'Go', 'r1')", u.ID, ids["rule-label"])
	must(err)
	must(s.SetPicks(ctx, u.ID, []Pick{{ItemID: ids["picked"]}}, "rules", now))
	_, err = s.db.ExecContext(ctx, `INSERT INTO otd_tasks (user_id, item_id, task_id, sent_at) VALUES (?, ?, 't1', ?), (?, ?, 't2', ?)`,
		u.ID, ids["opentodo"], now.Unix(), u.ID, ids["done-opentodo"], now.Unix())
	must(err)
	_, err = s.db.ExecContext(ctx, "UPDATE otd_tasks SET closed_at = ? WHERE task_id = 't2'", now.Unix())
	must(err)

	// A busy source: KeepItems newer articles push the first ten out, but not what was chosen.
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
	want := map[string]bool{"saved": true, "later": true, "collection": true, "picked": true, "opentodo": true,
		"plain": false, "read-later": false, "rule-label": false, "done-opentodo": false}
	if got := kept(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("after a busy fetch kept %v, want %v", got, want)
	}

	// Unfollowed: the sweep keeps the source while it holds a chosen article, never fetches it, and the saved one is
	// still under Saved.
	must(s.Unsubscribe(ctx, u.ID, src.ID))
	must(s.RemoveExpired(ctx, later.Add(time.Hour)))
	var left int
	must(s.db.QueryRowContext(ctx, "SELECT count(*) FROM items WHERE source_id = ?", src.ID).Scan(&left))
	if left != 5 {
		t.Fatalf("after unfollowing %d articles left, want the 5 chosen", left)
	}
	due, err := s.DueSources(ctx, later.Add(48*time.Hour), 10)
	must(err)
	if len(due) != 0 {
		t.Fatalf("a source no one follows is still fetched: %v", due)
	}
	saved, err := s.Items(ctx, Query{UserID: u.ID, Saved: true})
	must(err)
	if len(saved) != 1 || saved[0].ID != ids["saved"] {
		t.Fatalf("saved after unfollowing: %v", saved)
	}

	// Once nothing is chosen, the source goes with its articles.
	no := false
	must(s.SetState(ctx, u.ID, ids["saved"], nil, &no, later))
	_, err = s.db.ExecContext(ctx, "DELETE FROM item_states; DELETE FROM item_labels; DELETE FROM picks; DELETE FROM otd_tasks")
	must(err)
	must(s.RemoveExpired(ctx, later.Add(2*time.Hour)))
	var sources int
	must(s.db.QueryRowContext(ctx, "SELECT count(*) FROM sources").Scan(&sources))
	if sources != 0 {
		t.Fatalf("%d sources left, want none", sources)
	}
}
