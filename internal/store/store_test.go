package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenMigratesAndReopens(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Setting(t.Context(), "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing setting: %v", err)
	}
	if err := s.SetSetting(t.Context(), "x", []byte("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting(t.Context(), "x", []byte("2")); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if v, err := s.Setting(t.Context(), "x"); err != nil || string(v) != "2" {
		t.Fatalf("got %q, %v", v, err)
	}
	info, err := os.Stat(filepath.Join(dir, databaseFile))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", info.Mode().Perm())
	}
}

func TestOpenRefusesANewerDatabase(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if _, err := Open(t.Context(), dir); err == nil {
		t.Fatal("a newer database was opened")
	}
}

func TestMentions(t *testing.T) {
	text := "Ursula von der Leyen met Google in Zürich; going nowhere."
	for name, want := range map[string]bool{"Ursula von der Leyen": true, "google": true, "Zurich": true, "Go": false, "": false, "Leyen met": true, "Ursula von": true, "rsula": false} {
		if got := Mentions(text, name); got != want {
			t.Errorf("Mentions(%q) = %v", name, got)
		}
	}
}

func TestSecretsLeaveTheDatabase(t *testing.T) {
	dir := t.TempDir()
	ctx := t.Context()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := s.SetupOwner(ctx, "a@example.com", "A", "a long password", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	member, err := s.CreateUser(ctx, "b@example.com", "B", "a long password", "member", time.Now(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	// As 0.1.0 kept them: in the database.
	for _, q := range []string{
		`INSERT INTO settings VALUES ('ai', CAST('{"provider":"openai","model":"m","key":"sk-old","embedKey":"ek-old"}' AS BLOB))`,
		`INSERT INTO settings VALUES ('image_key', CAST('img-old' AS BLOB))`,
		`INSERT INTO otd_links (user_id, url, token, account, created_at) VALUES ('` + owner.ID + `', 'https://todo.example', 'ot-owner', 'A', 1)`,
		`INSERT INTO otd_links (user_id, url, token, account, created_at) VALUES ('` + member.ID + `', 'https://todo.example', 'ot-member', 'B', 1)`,
	} {
		if _, err := s.db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	_ = s.Close()
	if s, err = Open(ctx, dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()

	var left int
	if err := s.db.QueryRow(`SELECT (SELECT count(*) FROM settings WHERE CAST(value AS TEXT) LIKE '%-old%' OR name = 'image_key')
		+ (SELECT count(*) FROM otd_links WHERE token != '')`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d secrets left in the database, %v", left, err)
	}
	if raw, _ := s.Setting(ctx, "ai"); string(raw) != `{"model":"m","provider":"openai"}` {
		t.Fatalf("the rest of the AI setting: %s", raw)
	}
	if key, embed, err := s.AIKeys(); key != "sk-old" || embed != "ek-old" || err != nil {
		t.Fatalf("AI keys %q %q %v", key, embed, err)
	}
	if key, err := s.Key(ctx, "image_key"); string(key) != "img-old" || err != nil {
		t.Fatalf("image key %q %v", key, err)
	}
	if l, err := s.OTDLink(ctx, owner.ID); err != nil || l.Token != "ot-owner" {
		t.Fatalf("owner's link %+v %v", l, err)
	}
	for _, f := range []string{"ai", "opentodo", "server"} {
		if info, err := os.Stat(filepath.Join(dir, "secrets", f+".json")); err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v", f, err)
		}
	}

	// A new token goes to the file; the account's removal takes its token with it; reopening moves nothing twice.
	if err := s.SetOTDLink(ctx, OTDLink{UserID: owner.ID, URL: "https://todo.example", Token: "ot-new", Account: "A", Choices: "{}", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, member.ID); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if s, err = Open(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.OTDLink(ctx, owner.ID); l.Token != "ot-new" {
		t.Fatalf("token %q", l.Token)
	}
	if v, _ := s.otdTokens.Load(); len(v) != 1 {
		t.Fatalf("tokens of %d people", len(v))
	}
	if key, _, _ := s.AIKeys(); key != "sk-old" {
		t.Fatalf("AI key %q after reopening", key)
	}
	if err := s.DeleteOTDLink(ctx, owner.ID); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.otdTokens.Load(); len(v) != 0 {
		t.Fatalf("an unlinked token is kept")
	}
}

func TestMailboxPasswordIsASecret(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	s, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	u, err := s.CreateUser(ctx, "a@example.com", "A", "a long password", "owner", time.Now(), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	m := Mailbox{UserID: u.ID, Address: "a@example.com", Host: "imap.example.com:993", Login: "a@example.com",
		Password: "app-password-1", Folder: "INBOX", Mode: MailSenders}
	if err := s.SetMailbox(ctx, m, time.Now()); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "secrets", "mail.json"))
	if err != nil || !strings.Contains(string(raw), "app-password-1") {
		t.Fatalf("in the secrets file: %v", err)
	}
	var inDB int
	if err := s.db.QueryRow("SELECT count(*) FROM mailboxes WHERE address LIKE '%app-password%' OR login LIKE '%app-password%'").Scan(&inDB); err != nil || inDB != 0 {
		t.Fatalf("in the database: %d %v", inDB, err)
	}
	if err := s.RemoveMailbox(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, "secrets", "mail.json")); strings.Contains(string(raw), "app-password-1") {
		t.Fatal("left in the secrets file")
	}
}
