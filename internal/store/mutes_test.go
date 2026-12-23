package store

import (
	"testing"
	"time"
)

// A site without a feed gives only titles, and many feeds a few lines: the muted subject may be only in the page, read
// after the article arrived.
func TestAMuteReadsThePageToo(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	src, err := s.Subscribe(ctx, "https://a.example/feed", "A", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddMute(ctx, "octopus", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	var items []NewItem
	for _, n := range []string{"1", "2", "3", "4"} {
		items = append(items, NewItem{GUID: n, URL: "https://a.example/" + n, Title: "Title " + n, Published: now})
	}
	if _, err := s.AddItems(ctx, src.ID, items, now); err != nil {
		t.Fatal(err)
	}
	unread := func() map[string]int64 {
		t.Helper()
		list, err := s.Items(ctx, Query{Unread: true, Now: now})
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]int64{}
		for _, it := range list {
			ids[it.Title] = it.ID
		}
		return ids
	}
	ids := unread()
	if len(ids) != 4 {
		t.Fatalf("arrived %v", ids)
	}
	if _, err := s.db.ExecContext(ctx, "INSERT INTO picks (item_id, rank, picked_by, picked_at) VALUES (?, 1, 'rules', ?)", ids["Title 3"], now.Unix()); err != nil {
		t.Fatal(err)
	}
	page := func(title, text string, at time.Time) {
		t.Helper()
		if err := s.SetPage(ctx, ids[title], "<p>"+text+"</p>", text, false, "", at); err != nil {
			t.Fatal(err)
		}
	}
	page("Title 1", "about the octopus", now)
	page("Title 2", "about the squid", now)
	page("Title 3", "one of today's, about the octopus", now)
	page("Title 4", "the octopus again, once the mute has ended", now.Add(2*time.Hour))
	if left := unread(); len(left) != 3 || left["Title 1"] != 0 {
		t.Errorf("unread %v, want all but the first", left)
	}
}
