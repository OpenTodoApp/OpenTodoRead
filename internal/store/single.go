package store

import (
	"context"
	"os"
	"path/filepath"
)

// singlePersonVersion is the version of the database from which Read has one person.
const singlePersonVersion = 20

// OthersFile is the copy of the database made in the data folder before the accounts of other people were removed.
// The app never reads it: it is there to give those people their data, and can be deleted.
const OthersFile = "read-before-single-user.db"

// copyOthers copies the database aside when more than one person has an account, since the migration that follows
// removes the others. A copy already there, of a migration that stopped, is made again.
func (s *Store) copyOthers(ctx context.Context) error {
	var people int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users WHERE demo_until = 0").Scan(&people); err != nil || people < 2 {
		return err
	}
	path := filepath.Join(s.dir, OthersFile)
	if err := os.RemoveAll(path); err != nil {
		return err
	}
	if err := s.Snapshot(ctx, path); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// singlePerson is migration 20. Tables whose key had the person in it are made again; the others lose the column.
const singlePerson = `
	CREATE TEMP TABLE kept_person AS SELECT id FROM users WHERE demo_until = 0
	  ORDER BY role = 'owner' DESC, created_at, rowid LIMIT 1;
	-- The newsletters of the others are letters to them: they go first, whoever else could see a source.
	DELETE FROM sources WHERE url LIKE 'mail:%' AND NOT EXISTS
	  (SELECT 1 FROM kept_person k WHERE substr(sources.url, 1, length(k.id) + 6) = 'mail:' || k.id || ':');
	UPDATE sources SET url = 'mail:' || substr(url, (SELECT length(id) + 7 FROM kept_person)) WHERE url LIKE 'mail:%';
	DELETE FROM users WHERE id NOT IN (SELECT id FROM kept_person);
	DROP TABLE kept_person;

	CREATE TABLE owner ( -- the person this server belongs to: one row, or none before the server is set up
	  one INTEGER NOT NULL UNIQUE DEFAULT 1 CHECK (one = 1),
	  id TEXT NOT NULL, -- tells this server's owner from another's, to a service both talk to
	  email TEXT NOT NULL COLLATE NOCASE,
	  name TEXT NOT NULL,
	  password TEXT NOT NULL, -- argon2id, encoded; empty on the demo, where nobody signs in with one
	  created_at INTEGER NOT NULL,
	  edition_at INTEGER NOT NULL DEFAULT 0, -- when they last finished an edition
	  fetch_every INTEGER NOT NULL DEFAULT 0, -- seconds between fetches of their sources; 0 is DefaultEvery
	  pick_prompt TEXT NOT NULL DEFAULT '', -- what they ask the AI to choose their five by
	  pick_signals TEXT NOT NULL DEFAULT '{}' -- how much each signal weighs in the five
	) STRICT;
	INSERT INTO owner (id, email, name, password, created_at, edition_at, fetch_every, pick_prompt, pick_signals)
	  SELECT id, email, name, password, created_at, edition_at, fetch_every, pick_prompt, pick_signals FROM users;

	DROP TABLE invites;
	DROP INDEX sessions_user; ALTER TABLE sessions DROP COLUMN user_id;
	DROP INDEX tokens_user; ALTER TABLE tokens DROP COLUMN user_id;
	DROP INDEX rules_user; ALTER TABLE rules DROP COLUMN user_id;
	DROP INDEX watchers_user; ALTER TABLE watchers DROP COLUMN user_id;
	DROP INDEX memory_item; DROP INDEX memory_user; ALTER TABLE memory DROP COLUMN user_id;
	CREATE UNIQUE INDEX memory_item ON memory(item_id) WHERE item_id > 0;
	CREATE INDEX memory_kept ON memory(kept_at);

	CREATE TABLE new_subscriptions ( -- the sources followed
	  source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
	  title TEXT NOT NULL DEFAULT '', -- the person's own name for it, or empty
	  folder TEXT NOT NULL DEFAULT '',
	  created_at INTEGER NOT NULL,
	  every INTEGER NOT NULL DEFAULT 0, -- seconds between fetches of this source; 0 is the person's
	  pick_weight INTEGER NOT NULL DEFAULT 0, -- -2..2: more or fewer of this source in the five
	  pick_weight_at INTEGER NOT NULL DEFAULT 0 -- when the person last changed it
	) STRICT;
	INSERT INTO new_subscriptions SELECT source_id, title, folder, created_at, every, pick_weight, pick_weight_at FROM subscriptions;
	DROP TABLE subscriptions; ALTER TABLE new_subscriptions RENAME TO subscriptions;

	CREATE TABLE new_item_states (
	  item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	  read_at INTEGER NOT NULL DEFAULT 0,
	  saved_at INTEGER NOT NULL DEFAULT 0,
	  opened_at INTEGER NOT NULL DEFAULT 0, -- the article was opened, not only marked
	  later_at INTEGER NOT NULL DEFAULT 0, -- put off to read later, when
	  later_until INTEGER NOT NULL DEFAULT 0 -- back among the unread then; 0 when there is time
	) STRICT;
	INSERT INTO new_item_states SELECT item_id, read_at, saved_at, opened_at, later_at, later_until FROM item_states;
	DROP TABLE item_states; ALTER TABLE new_item_states RENAME TO item_states;
	CREATE INDEX item_states_saved ON item_states(saved_at) WHERE saved_at > 0;

	CREATE TABLE new_item_labels (
	  item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	  label TEXT NOT NULL,
	  rule_id TEXT NOT NULL DEFAULT '', -- which rule put it, or empty when the person did
	  PRIMARY KEY (item_id, label)
	) STRICT, WITHOUT ROWID;
	INSERT INTO new_item_labels SELECT item_id, label, rule_id FROM item_labels;
	DROP TABLE item_labels; ALTER TABLE new_item_labels RENAME TO item_labels;
	CREATE INDEX item_labels_label ON item_labels(label);

	CREATE TABLE new_dismissed (key TEXT PRIMARY KEY) STRICT, WITHOUT ROWID; -- suggestions the person said no to
	INSERT INTO new_dismissed SELECT key FROM dismissed;
	DROP TABLE dismissed; ALTER TABLE new_dismissed RENAME TO dismissed;

	CREATE TABLE new_picks ( -- the few articles chosen for today, and why
	  item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	  rank INTEGER NOT NULL,
	  why TEXT NOT NULL DEFAULT '',
	  picked_by TEXT NOT NULL, -- 'rules', 'ai' or 'agent'
	  picked_at INTEGER NOT NULL
	) STRICT;
	INSERT INTO new_picks SELECT item_id, rank, why, picked_by, picked_at FROM picks;
	DROP TABLE picks; ALTER TABLE new_picks RENAME TO picks;

	CREATE TABLE new_pick_feedback ( -- "more like this" or "less like this" on an article chosen
	  item_id INTEGER PRIMARY KEY, -- the article may be gone since; what is needed is kept here
	  source_id TEXT NOT NULL,
	  title TEXT NOT NULL,
	  more INTEGER NOT NULL, -- 1 more like this, 0 less
	  why TEXT NOT NULL DEFAULT '', -- why it had been chosen
	  at INTEGER NOT NULL
	) STRICT;
	INSERT INTO new_pick_feedback SELECT item_id, source_id, title, more, why, at FROM pick_feedback;
	DROP TABLE pick_feedback; ALTER TABLE new_pick_feedback RENAME TO pick_feedback;
	CREATE INDEX pick_feedback_at ON pick_feedback(at);

	CREATE TABLE new_pick_dismissed ( -- proposals from the corrections that the person answered
	  key TEXT PRIMARY KEY,
	  at INTEGER NOT NULL
	) STRICT, WITHOUT ROWID;
	INSERT INTO new_pick_dismissed SELECT key, at FROM pick_dismissed;
	DROP TABLE pick_dismissed; ALTER TABLE new_pick_dismissed RENAME TO pick_dismissed;

	DROP INDEX memory_echoes_user; ALTER TABLE memory_echoes DROP COLUMN user_id;
	CREATE INDEX memory_echoes_found ON memory_echoes(found_at);

	CREATE TABLE otd_link ( -- the person's own OpenTodo: one row, or none
	  one INTEGER NOT NULL UNIQUE DEFAULT 1 CHECK (one = 1),
	  url TEXT NOT NULL,
	  token TEXT NOT NULL, -- empty: the token is in the secrets file "opentodo"
	  account TEXT NOT NULL, -- the name of the OpenTodo account, as it said
	  choices TEXT NOT NULL DEFAULT '{}', -- what goes, in which shape, where, and what comes back
	  created_at INTEGER NOT NULL, -- only what happens after this is sent
	  checked_at INTEGER NOT NULL DEFAULT 0,
	  problem TEXT NOT NULL DEFAULT '' -- what went wrong at the last pass
	) STRICT;
	INSERT INTO otd_link (url, token, account, choices, created_at, checked_at, problem)
	  SELECT url, token, account, choices, created_at, checked_at, problem FROM otd_links;
	DROP TABLE otd_links;

	CREATE TABLE new_otd_tasks ( -- an article sent to OpenTodo: its task, or the digest it is an item of
	  item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	  task_id TEXT NOT NULL,
	  digest TEXT NOT NULL DEFAULT '', -- the day (2026-12-21) or week (2026-W52) of a digest; empty for a task of its own
	  sent_at INTEGER NOT NULL,
	  closed_at INTEGER NOT NULL DEFAULT 0,
	  closed_by TEXT NOT NULL DEFAULT '' -- 'opentodo' (done there) or 'read' (read here)
	) STRICT;
	INSERT INTO new_otd_tasks SELECT item_id, task_id, digest, sent_at, closed_at, closed_by FROM otd_tasks;
	DROP TABLE otd_tasks; ALTER TABLE new_otd_tasks RENAME TO otd_tasks;
	CREATE INDEX otd_tasks_task ON otd_tasks(task_id);

	CREATE TABLE mailbox ( -- the mailbox newsletters are read from: one row, or none. The password is in the secrets file "mail"
	  one INTEGER NOT NULL UNIQUE DEFAULT 1 CHECK (one = 1),
	  address TEXT NOT NULL,
	  host TEXT NOT NULL, -- host:port
	  login TEXT NOT NULL,
	  folder TEXT NOT NULL DEFAULT 'INBOX',
	  mode TEXT NOT NULL CHECK (mode IN ('senders', 'folder')), -- only the senders followed, or all of the folder
	  validity INTEGER NOT NULL DEFAULT 0, -- the folder's UIDVALIDITY when last_uid was read
	  last_uid INTEGER NOT NULL DEFAULT 0, -- the last message looked at
	  created_at INTEGER NOT NULL,
	  checked_at INTEGER NOT NULL DEFAULT 0,
	  problem TEXT NOT NULL DEFAULT ''
	) STRICT;
	INSERT INTO mailbox (address, host, login, folder, mode, validity, last_uid, created_at, checked_at, problem)
	  SELECT address, host, login, folder, mode, validity, last_uid, created_at, checked_at, problem FROM mailboxes;
	DROP TABLE mailboxes;

	CREATE TABLE new_mail_senders ( -- who sends newsletters to the mailbox, followed or not
	  address TEXT PRIMARY KEY, -- lowercased
	  name TEXT NOT NULL,
	  source_id TEXT REFERENCES sources(id) ON DELETE SET NULL, -- its source once followed
	  letters TEXT NOT NULL DEFAULT '[]', -- seconds of the letters of the last 30 days, to tell how often it writes
	  last_subject TEXT NOT NULL DEFAULT '',
	  last_at INTEGER NOT NULL DEFAULT 0,
	  dismissed_at INTEGER NOT NULL DEFAULT 0 -- the person said no
	) STRICT, WITHOUT ROWID;
	INSERT INTO new_mail_senders SELECT address, name, source_id, letters, last_subject, last_at, dismissed_at FROM mail_senders;
	DROP TABLE mail_senders; ALTER TABLE new_mail_senders RENAME TO mail_senders;

	DROP TABLE users;`
