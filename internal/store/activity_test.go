package store

import (
	"testing"
	"time"
)

// A database of before the statistics begins them with what its articles tell, without the archives sources brought.
func TestActivityBeginsWithTheArticlesThereAre(t *testing.T) {
	dir := t.TempDir()
	oldDatabase(t, dir, 20,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES ('s', 'https://s.example/feed', 'S', '', 1800, 0, 1)`,
		`INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
		 (1, 's', '1', 'u', 'New', '', '', '', 1000000, 1003600), (2, 's', '2', 'u', 'Also new', '', '', '', 1003000, 1003600),
		 (3, 's', '3', 'u', 'From the archive', '', '', '', 5, 1003600)`,
		`INSERT INTO item_states (item_id, opened_at) VALUES (1, 1010000), (2, 0)`)
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	got, err := s.ActivityByKey(t.Context(), time.Unix(0, 0), time.Unix(2000000, 0))
	if err != nil || len(got) != 2 || got[0] != (Happened{Kind: ActArrived, Key: "s", N: 2}) || got[1] != (Happened{Kind: ActOpened, Key: "s", N: 1, Amount: 1}) {
		t.Fatalf("%+v %v", got, err)
	}
	// Opening again what was opened before is not another one.
	if err := s.Opened(t.Context(), 1, time.Unix(1500000, 0)); err != nil {
		t.Fatal(err)
	}
	if n, err := s.Count(t.Context(), time.Unix(0, 0)); err != nil || n.First.Unix() != 1003600/3600*3600 {
		t.Fatalf("%+v %v", n, err)
	}
	if got, _ := s.ActivityByKey(t.Context(), time.Unix(0, 0), time.Unix(2000000, 0)); len(got) != 2 || got[1].N != 1 {
		t.Fatalf("opened twice: %+v", got)
	}
}
