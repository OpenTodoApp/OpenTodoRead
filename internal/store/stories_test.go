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

// What a source shares with another is counted once per article, and only among those followed.
func TestSourcesOnSameNews(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	now := time.Unix(1_800_000_000, 0)
	ids := map[string][]int64{}
	var src []string
	for _, name := range []string{"a", "b", "c"} {
		one, err := s.Subscribe(ctx, "https://"+name+".example/feed", name, "", "", now)
		if err != nil {
			t.Fatal(err)
		}
		src = append(src, one.ID)
		for i := range 2 {
			guid := fmt.Sprint(name, i)
			if _, err := s.AddItems(ctx, one.ID, []NewItem{{GUID: guid, URL: "https://" + name + ".example/" + guid, Title: guid, Published: now.Add(-time.Hour)}}, now); err != nil {
				t.Fatal(err)
			}
			var id int64
			if err := s.db.QueryRowContext(ctx, "SELECT id FROM items WHERE guid = ?", guid).Scan(&id); err != nil {
				t.Fatal(err)
			}
			ids[name] = append(ids[name], id)
		}
	}
	// The first of a and both of b are one piece of news; the second of a is one with the first of c.
	for _, pair := range [][2]int64{{ids["b"][0], ids["a"][0]}, {ids["b"][1], ids["a"][0]}, {ids["c"][0], ids["a"][1]}} {
		if err := s.JoinStory(ctx, pair[0], pair[1], now); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.SourcesOnSameNews(ctx, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	a, b, c := src[0], src[1], src[2]
	if got[a][b] != 1 || got[b][a] != 2 || got[a][c] != 1 || got[a][""] != 2 || got[b][c] != 0 {
		t.Errorf("shared %v", got)
	}
	if got, _ := s.SourcesOnSameNews(ctx, now); len(got) != 0 {
		t.Errorf("older ones are counted: %v", got)
	}
}
