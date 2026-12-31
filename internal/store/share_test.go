package store

import (
	"errors"
	"testing"
	"time"
)

// A copy of the database alone opens no feed: the address needs the key in the secrets folder too.
func TestShareNeedsTheKey(t *testing.T) {
	ctx, now := t.Context(), time.Now()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := s.ShareLabel(ctx, "Nothing", nil, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a name nothing uses: %v", err)
	}
	if _, err := s.AddRule(ctx, &Rule{Field: "any", Words: []string{"go"}, Action: "label", Label: "Go"}, now); err != nil {
		t.Fatal(err)
	}
	if err := s.ShareLabel(ctx, "Go", nil, now); err != nil {
		t.Fatal(err)
	}
	sh, err := s.Shared(ctx, "Go")
	if err != nil {
		t.Fatal(err)
	}
	if at, err := s.SharedAt(ctx, sh.Secret); err != nil || at.Label != "Go" {
		t.Fatalf("%+v %v", at, err)
	}
	var id string
	if err := s.db.QueryRow("SELECT id FROM shared_labels").Scan(&id); err != nil || id != sh.Secret[:shareID] {
		t.Fatalf("%q %v", id, err)
	}
	if _, err := s.RenewKey(ctx, shareKey); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SharedAt(ctx, sh.Secret); !errors.Is(err, ErrNotFound) {
		t.Fatalf("signed with another key: %v", err)
	}
}

// A feed shared before what is kept was in the collections does not begin to tell what is kept there.
func TestShareFromBeforeStaysAsItWas(t *testing.T) {
	ctx, now := t.Context(), time.Now()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if _, err := s.db.Exec(`INSERT INTO sources (id, url, site_url, title, every, next_fetch, created_at) VALUES ('s', 'https://s.example/feed', '', 'S', 3600, 0, 1);
		INSERT INTO subscriptions (source_id, created_at) VALUES ('s', 1);
		INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
			(1, 's', '1', 'https://s.example/1', 'Put there', '', '', '', 1, 1), (2, 's', '2', 'https://s.example/2', 'Kept there', '', '', '', 2, 2);
		INSERT INTO item_labels (item_id, label) VALUES (1, 'Home')`); err != nil {
		t.Fatal(err)
	}
	it, err := s.Item(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Keep(ctx, it, "Home/Garden", "", now); err != nil {
		t.Fatal(err)
	}
	if err := s.ShareLabel(ctx, "Home", nil, now); err != nil {
		t.Fatal(err)
	}
	titles := func() (all []string) {
		sh, err := s.Shared(ctx, "Home")
		if err != nil {
			t.Fatal(err)
		}
		items, err := s.SharedItems(ctx, sh)
		if err != nil {
			t.Fatal(err)
		}
		for _, it := range items {
			all = append(all, it.Title)
		}
		return all
	}
	if got := titles(); len(got) != 2 {
		t.Fatalf("shared now: %v", got)
	}
	if _, err := s.db.Exec("UPDATE shared_labels SET all_in = 0"); err != nil { // as the migration leaves the old ones
		t.Fatal(err)
	}
	whole := true
	if err := s.ShareLabel(ctx, "Home", &whole, now); err != nil {
		t.Fatal(err)
	}
	if got := titles(); len(got) != 1 || got[0] != "Put there" {
		t.Fatalf("shared before: %v", got)
	}
}
