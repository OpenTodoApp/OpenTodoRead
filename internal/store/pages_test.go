package store

import (
	"testing"
	"time"
)

// An edit of the feed changes the title and leaves the page's text, still found by search and still what is read; the
// feed's text is kept beside it.
func TestThePageOutlivesAnEditOfTheFeed(t *testing.T) {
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
	give := func(title, text string) {
		t.Helper()
		if _, err := s.AddItems(ctx, src.ID, []NewItem{{GUID: "1", URL: "https://a.example/1", Title: title, Content: text, Text: text, Published: now}}, now); err != nil {
			t.Fatal(err)
		}
	}
	found := func(words string) *Item {
		t.Helper()
		list, err := s.Items(ctx, Query{Search: words})
		if err != nil {
			t.Fatal(err)
		}
		if len(list) == 0 {
			return nil
		}
		return &list[0]
	}
	give("First title", "first lines")
	id := found("lines").ID
	if err := s.SetPage(ctx, id, "<p>first lines and the octopus</p>", "first lines and the octopus", false, "", now); err != nil {
		t.Fatal(err)
	}
	give("Second title", "other lines")
	it := found("octopus")
	if it == nil || it.Title != "Second title" || !it.FromPage || it.Content != "" || it.Size != len("<p>first lines and the octopus</p>") {
		t.Fatalf("after an edit %+v", it)
	}
	if it, err := s.Item(ctx, id); err != nil || it.Content != "<p>first lines and the octopus</p>" {
		t.Fatalf("read %+v %v", it, err)
	}
	if feed, err := s.FeedContent(ctx, id); err != nil || feed != "other lines" {
		t.Fatalf("the feed's text %q %v", feed, err)
	}
	if err := s.RefusePage(ctx, id, "other lines"); err != nil {
		t.Fatal(err)
	}
	if found("octopus") != nil || found("other") == nil {
		t.Fatal("search did not follow back to the feed's text")
	}
}

func TestPageDue(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for _, c := range []struct {
		p    PageState
		want bool
	}{
		{PageState{}, true},
		{PageState{Refused: true}, false},
		{PageState{Tries: 1, TriedAt: now.Add(-59 * time.Minute)}, false},
		{PageState{Tries: 1, TriedAt: now.Add(-time.Hour)}, true},
		{PageState{Tries: 2, TriedAt: now.Add(-3 * time.Hour)}, false},
		{PageState{Tries: 2, TriedAt: now.Add(-4 * time.Hour)}, true},
		{PageState{Tries: PageTries}, false},
	} {
		if got := c.p.Due(now); got != c.want {
			t.Errorf("%+v due %v", c.p, got)
		}
	}
}
