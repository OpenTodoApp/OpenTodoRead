package store

import (
	"fmt"
	"testing"
	"time"
)

// A story is a few days of news: an article near the last one of a long chain does not join it, so that no story
// grows into a topic of the year (finding S5 of docs/review/2026-12-21-architecture-review.md).
func TestStoriesEndAfterAFewDays(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	src, err := s.Subscribe(ctx, "https://news.example/feed", "News", "", "", now)
	if err != nil {
		t.Fatal(err)
	}
	var items []NewItem
	for day := range 6 {
		items = append(items, NewItem{GUID: fmt.Sprint(day), URL: fmt.Sprintf("https://news.example/%d", day), Title: fmt.Sprint("day ", day),
			Published: now.Add(time.Duration(day-6) * 24 * time.Hour)})
	}
	if _, err := s.AddItems(ctx, src.ID, items, now); err != nil {
		t.Fatal(err)
	}
	id := func(day int) int64 {
		var id int64
		if err := s.db.QueryRowContext(ctx, "SELECT id FROM items WHERE guid = ?", fmt.Sprint(day)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	// Each day's article is closest to the day before: a chain.
	for day := 1; day < 6; day++ {
		if err := s.JoinStory(ctx, id(day), id(day-1), now); err != nil {
			t.Fatal(err)
		}
	}
	of, err := s.Stories(ctx, []int64{id(0), id(1), id(2), id(3), id(4), id(5)})
	if err != nil {
		t.Fatal(err)
	}
	if of[id(0)] == 0 || of[id(1)] != of[id(0)] || of[id(2)] != of[id(0)] || of[id(3)] != of[id(0)] {
		t.Errorf("the first three days are one story: %v", of)
	}
	if of[id(4)] == of[id(0)] {
		t.Errorf("day 4 is %s after day 0, yet joined its story: %v", 4*24*time.Hour, of)
	}
	if of[id(5)] == 0 || of[id(5)] != of[id(4)] {
		t.Errorf("days 4 and 5 begin a story of their own: %v", of)
	}
}
