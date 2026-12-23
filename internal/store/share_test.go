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
