package store

import (
	"testing"
	"time"
)

// An article has the picture its feed gives, or the page's when the feed gave none; migration 49 finds those of the
// articles there already in their text, and leaves letters without.
func TestThePictureOfAnArticle(t *testing.T) {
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
	const inText = `<p>Words</p><img src="/api/v1/image?u=https%3A%2F%2Fa.example%2F1.jpg&amp;s=x"/><p>More</p>`
	const picture = "/api/v1/image?u=https%3A%2F%2Fa.example%2F1.jpg&s=x"
	give := func(picture string) {
		t.Helper()
		if _, err := s.AddItems(ctx, src.ID, []NewItem{
			{GUID: "article", URL: "https://a.example/1", Title: "article", Content: inText, Published: now, Picture: picture},
			{GUID: "letter", Title: "letter", Content: inText, Published: now},
			{GUID: "plain", URL: "https://a.example/2", Title: "plain", Content: "<p>Words</p>", Published: now},
		}, now); err != nil {
			t.Fatal(err)
		}
	}
	ids := map[string]int64{}
	want := func(when string, pictures map[string]string) {
		t.Helper()
		list, err := s.Items(ctx, Query{Now: now})
		if err != nil || len(list) != 3 {
			t.Fatalf("%s: %d %v", when, len(list), err)
		}
		for _, it := range list {
			ids[it.Title] = it.ID
			if it.Picture != pictures[it.Title] {
				t.Errorf("%s, %s: got %q, want %q", when, it.Title, it.Picture, pictures[it.Title])
			}
		}
	}
	give("")
	want("new", map[string]string{})
	if _, err := s.db.ExecContext(ctx, "ALTER TABLE items DROP COLUMN picture"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, migrations[48]); err != nil {
		t.Fatal(err)
	}
	want("migrated", map[string]string{"article": picture})
	give("/api/v1/image?u=other&s=y")
	want("the feed gives another", map[string]string{"article": "/api/v1/image?u=other&s=y"})
	give("")
	want("the feed stops giving it", map[string]string{"article": "/api/v1/image?u=other&s=y"})
	for _, title := range []string{"article", "plain"} {
		if err := s.SetPage(ctx, ids[title], inText, "Words More", false, "", now); err != nil {
			t.Fatal(err)
		}
	}
	want("read from the page", map[string]string{"article": "/api/v1/image?u=other&s=y", "plain": picture})
}
