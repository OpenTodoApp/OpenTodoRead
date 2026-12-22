package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"
)

// oldDatabase makes the database of an earlier version in dir, with what the queries put in it.
func oldDatabase(t *testing.T, dir string, version int, queries ...string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, File)+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	for i, q := range append(append([]string{}, migrations[:version]...), append(queries, fmt.Sprintf("PRAGMA user_version = %d", version))...) {
		if _, err := db.ExecContext(t.Context(), q); err != nil {
			t.Fatalf("query %d: %v", i, err)
		}
	}
}

// twoPeople is a server of version 19 with an owner, Ada, a member, Bo, who joined before her account's row was
// written, and a demo visitor. Each of the two has a row in every table that had a person.
func twoPeople() []string {
	q := []string{
		`INSERT INTO users (id, email, name, password, role, created_at, demo_until, edition_at, fetch_every, pick_prompt, pick_signals) VALUES
		 ('bo', 'bo@example.com', 'Bo', 'pw-bo', 'member', 1, 0, 0, 0, '', '{}'),
		 ('ada', 'Ada@example.com', 'Ada', '` + HashPassword("a long password") + `', 'owner', 2, 0, 77, 3600, 'databases first', '{"taste":2}'),
		 ('guest', 'v@demo.invalid', 'Visitor', '', 'member', 3, 9999999999, 0, 0, '', '{}')`,
		`INSERT INTO invites VALUES (x'01', 'ada', 1, 9999999999)`,
		`INSERT INTO sources (id, url, title, site_url, every, next_fetch, created_at) VALUES
		 ('both', 'https://both.example/feed', 'Both', '', 1800, 0, 1), ('hers', 'https://hers.example/feed', 'Hers', '', 1800, 0, 1),
		 ('his', 'https://his.example/feed', 'His', '', 1800, 0, 1),
		 ('mail-ada', 'mail:ada:news@x.example', 'News', '', 1800, 0, 1), ('mail-bo', 'mail:bo:news@x.example', 'News', '', 1800, 0, 1)`,
		`INSERT INTO items (id, source_id, guid, url, title, author, content, summary, published, fetched_at) VALUES
		 (1, 'both', '1', 'u', 'One', '', '', '', 5, 5), (2, 'both', '2', 'u', 'Two', '', '', '', 5, 5), (3, 'his', '3', 'u', 'Three', '', '', '', 5, 5),
		 (4, 'mail-ada', '4', 'u', 'Letter to Ada', '', '', '', 5, 5), (5, 'mail-bo', '5', 'u', 'Letter to Bo', '', '', '', 5, 5)`,
		`INSERT INTO subscriptions (user_id, source_id, title, folder, created_at, every, pick_weight, pick_weight_at) VALUES
		 ('ada', 'both', 'Mine', 'Tech', 9, 900, 2, 8), ('ada', 'hers', '', '', 9, 0, 0, 0), ('ada', 'mail-ada', '', 'Mail', 9, 0, 0, 0),
		 ('bo', 'both', 'Bo''s', '', 9, 0, -2, 8), ('bo', 'his', '', '', 9, 0, 0, 0), ('bo', 'mail-bo', '', '', 9, 0, 0, 0), ('guest', 'both', '', '', 9, 0, 0, 0)`,
	}
	for i, u := range []string{"ada", "bo"} {
		n := i + 1 // Ada has article 1, Bo 2
		q = append(q, strings.NewReplacer("$u", u, "$n", fmt.Sprint(n)).Replace(`
			INSERT INTO sessions VALUES (x'0$n', '$u', 'Mac', 1, 1);
			INSERT INTO tokens VALUES ('t-$u', x'0$n', '$u', 'cli of $u', 1, 0);
			INSERT INTO item_states (user_id, item_id, read_at, saved_at, opened_at, later_at, later_until) VALUES ('$u', $n, 11, 12, 13, 14, 15);
			INSERT INTO item_labels VALUES ('$u', $n, 'label $u', '');
			INSERT INTO rules (id, user_id, field, words, action, created_at) VALUES ('r-$u', '$u', 'title', '["x"]', 'read', 1);
			INSERT INTO dismissed VALUES ('$u', 'd-$u');
			INSERT INTO watchers (id, user_id, name, words, created_at, seen_id, told_id, told_at) VALUES ('w-$u', '$u', 'w', 'x', 1, 1, 1, 1);
			INSERT INTO memory (id, user_id, item_id, url, title, published, content, text, note, kept_at) VALUES ($n, '$u', 1, 'u', 'kept by $u', 5, '', 'text', 'note', 6);
			INSERT INTO marks (memory_id, quote, created_at) VALUES ($n, 'quote of $u', 1);
			INSERT INTO memory_fts (rowid, title, body, marks) VALUES ($n, 'kept by $u', 'text', '');
			INSERT INTO memory_echoes VALUES ('$u', $n, 2, 0.5, 1);
			INSERT INTO picks VALUES ('$u', $n, 0, 'why $u', 'ai', 7);
			INSERT INTO pick_feedback VALUES ('$u', $n, 'both', 'T', 1, 'why $u', 7);
			INSERT INTO pick_dismissed VALUES ('$u', 'p-$u', 7);
			INSERT INTO otd_links (user_id, url, token, account, choices, created_at) VALUES ('$u', 'https://todo.example', '', '$u', '{"shape":"day"}', 1);
			INSERT INTO otd_tasks (user_id, item_id, task_id, sent_at) VALUES ('$u', $n, 'task-$u', 1);
			INSERT INTO mailboxes (user_id, address, host, login, mode, validity, last_uid, created_at) VALUES ('$u', '$u@x.example', 'imap.x.example:993', '$u', 'senders', 3, 42, 1);
			INSERT INTO mail_senders (user_id, address, name, source_id) VALUES ('$u', 'news@x.example', 'News for $u', 'mail-$u');`))
	}
	return q
}

// The owner of a server that had several people keeps all that was theirs; nothing of the others is left but the copy
// (OpenSpec: accounts, "A server with several people becomes the owner's").
func TestSeveralPeopleBecomeTheOwner(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	oldDatabase(t, dir, 19, twoPeople()...)
	for file, value := range map[string]string{"opentodo": "ot-", "mail": "pw-"} {
		f := secrets.Open(dir, file)
		for _, u := range []string{"ada", "bo"} {
			if err := f.Set(u, value+u); err != nil {
				t.Fatal(err)
			}
		}
	}
	for range 2 { // the second time there is nothing left to do
		s, err := Open(ctx, dir)
		if err != nil {
			t.Fatal(err)
		}
		checkAda(t, s)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}

	path := filepath.Join(dir, OthersFile)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("the copy: %v %v", info, err)
	}
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var kept, version int
	if err := db.QueryRowContext(ctx, "SELECT (SELECT count(*) FROM memory WHERE user_id = 'bo'), (SELECT user_version FROM pragma_user_version)").Scan(&kept, &version); err != nil || kept != 1 || version != 19 {
		t.Fatalf("the copy has %d of Bo's, version %d: %v", kept, version, err)
	}
}

func checkAda(t *testing.T, s *Store) {
	t.Helper()
	ctx := t.Context()
	o, err := s.SignIn(ctx, "ada@example.com", "a long password")
	if err != nil || o.ID != "ada" || o.Name != "Ada" {
		t.Fatalf("Ada signs in: %+v %v", o, err)
	}
	// Every table that had a person, with what is left in it.
	for query, want := range map[string]string{
		"SELECT edition_at || '|' || fetch_every || '|' || pick_prompt || '|' || pick_signals FROM owner": `77|3600|databases first|{"taste":2}`,
		"SELECT group_concat(hex(hash)) FROM sessions":                                                    "01",
		"SELECT group_concat(name) FROM tokens":                                                           "cli of ada",
		"SELECT group_concat(source_id || title || folder || every || pick_weight || pick_weight_at, ' ') FROM (SELECT * FROM subscriptions ORDER BY source_id)": "bothMineTech90028 hers000 mail-adaMail000",
		"SELECT group_concat(item_id || '|' || read_at || '|' || opened_at || '|' || later_at || '|' || later_until) FROM item_states":                           "1|11|13|14|15",
		"SELECT group_concat(item_id || label) FROM item_labels":                                                                                                 "1label ada",
		"SELECT group_concat(id) FROM rules":                                                            "r-ada",
		"SELECT group_concat(key) FROM dismissed":                                                       "d-ada",
		"SELECT group_concat(id) FROM watchers":                                                         "w-ada",
		"SELECT group_concat(item_id || title || note) FROM memory":                                     "1kept by adanote",
		"SELECT group_concat(quote) FROM marks":                                                         "quote of ada",
		"SELECT group_concat(rowid) FROM memory_fts WHERE memory_fts MATCH 'text'":                      "1",
		"SELECT group_concat(memory_id || '>' || item_id) FROM memory_echoes":                           "1>2",
		"SELECT group_concat(item_id || why) FROM picks":                                                "1why ada",
		"SELECT group_concat(item_id || why) FROM pick_feedback":                                        "1why ada",
		"SELECT group_concat(key) FROM pick_dismissed":                                                  "p-ada",
		"SELECT group_concat(account || choices) FROM otd_link":                                         `ada{"shape":"day"}`,
		"SELECT group_concat(item_id || task_id) FROM otd_tasks":                                        "1task-ada",
		"SELECT group_concat(address || last_uid) FROM mailbox":                                         "ada@x.example42",
		"SELECT group_concat(name || source_id) FROM mail_senders":                                      "News for adamail-ada",
		"SELECT group_concat(url) FROM sources WHERE url LIKE 'mail:%'":                                 "mail:news@x.example",
		"SELECT count(*) FROM items WHERE title = 'Letter to Bo'":                                       "0",
		"SELECT count(*) FROM items WHERE title = 'Letter to Ada'":                                      "1",
		"SELECT count(*) FROM pragma_foreign_key_check":                                                 "0",
		"SELECT count(*) FROM sqlite_master WHERE sql LIKE '%user_id%' OR name IN ('users', 'invites')": "0",
	} {
		var got sql.NullString
		if err := s.db.QueryRowContext(ctx, query).Scan(&got); err != nil || got.String != want {
			t.Errorf("%s\n got %q, want %q (%v)", query, got.String, want, err)
		}
	}
	if l, err := s.OTDLink(ctx); err != nil || l.Token != "ot-ada" {
		t.Errorf("the OpenTodo token: %v", err)
	}
	if m, err := s.Mailbox(ctx); err != nil || m.Password != "pw-ada" {
		t.Errorf("the mailbox's password: %v", err)
	}
	for _, f := range []*secrets.File{s.otdTokens, s.mailPasswords} {
		if v, err := f.Load(); err != nil || len(v) != 1 {
			t.Errorf("%s holds %d secrets, %v", f.Path(), len(v), err)
		}
	}
	// A source only Bo followed goes at the first clean-up.
	if err := s.RemoveExpired(ctx, time.Unix(100, 0)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Source(ctx, "his"); !errors.Is(err, ErrNotFound) {
		t.Errorf("a source only Bo followed: %v", err)
	}
	if _, err := s.Source(ctx, "both"); err != nil {
		t.Errorf("a source both followed: %v", err)
	}
}

// Without an owner the oldest account stays; with only demo visitors, or no one, nobody does. No copy is made then.
func TestWhoStays(t *testing.T) {
	add := `INSERT INTO users (id, email, name, password, role, created_at, demo_until) VALUES `
	for name, c := range map[string]struct {
		users []string
		want  string
		copy  bool
	}{
		"one":        {[]string{add + `('a', 'a@x', 'A', '', 'owner', 1, 0)`}, "a", false},
		"no owner":   {[]string{add + `('b', 'b@x', 'B', '', 'member', 2, 0), ('a', 'a@x', 'A', '', 'member', 1, 0)`}, "a", true},
		"the demo":   {[]string{add + `('a', 'a@x', 'A', '', 'member', 1, 99), ('b', 'b@x', 'B', '', 'member', 1, 99)`}, "", false},
		"not set up": {nil, "", false},
	} {
		dir := t.TempDir()
		oldDatabase(t, dir, 19, c.users...)
		s, err := Open(t.Context(), dir)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got := ""
		if o, err := s.Owner(t.Context()); err == nil {
			got = o.ID
		}
		_, err = os.Stat(filepath.Join(dir, OthersFile))
		if got != c.want || (err == nil) != c.copy {
			t.Errorf("%s: %q stays, copy: %v", name, got, err)
		}
		_ = s.Close()
	}
}

func TestOneOwner(t *testing.T) {
	s, err := Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if _, err := s.SetOwner(t.Context(), "a@example.com", "A", "a long password", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetOwner(t.Context(), "b@example.com", "B", "a long password", time.Now()); !errors.Is(err, ErrTaken) {
		t.Fatalf("a second owner: %v", err)
	}
	if o, err := s.Owner(t.Context()); err != nil || o.Name != "A" {
		t.Fatalf("%+v %v", o, err)
	}
}
