// Package store keeps everything OpenTodo Read knows in one SQLite file.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/OpenTodoApp/OpenTodoRead/internal/secrets"

	_ "modernc.org/sqlite" // the "sqlite" driver
)

// Store is safe for use by several goroutines.
type Store struct {
	// db is the writer: one connection, so this process never contends with itself for SQLite's one write lock. rd is
	// the reader pool: query-only connections that, in WAL mode, read a consistent snapshot while the writer commits,
	// so lists and searches do not queue behind a fetch. A pure read (no write in the same transaction) uses rd; a
	// reader sees every transaction committed before its read began, so a read after one's own write sees it. This is
	// OpenTodo's split (its internal/store/store.go).
	db, rd *sql.DB
	// file is the database's address for the driver, up to its options; dir is the data folder.
	file, dir string
	// Keys and tokens live outside the database (package secrets): the AI's keys, the OpenTodo token, the
	// mailbox's password, the names and passwords of sources, the tokens of other services and the server's own keys.
	aiKeys, webKeys, otdTokens, serverKeys, mailPasswords, sourceLogins, serviceTokens *secrets.File
	// files is over the folder of originals and what the database says is in it; alone is since when a file there has no article.
	files sync.Mutex
	alone map[string]time.Time
	// away is the owner's storage for the originals, nil without one; bringing is over what comes from it.
	away     Storage
	bringing sync.Mutex
}

// ErrNotFound says that there is no such row.
var ErrNotFound = errors.New("not found")

// migrations run in order, once each. Add after main's last one; never change one that is on main.
var migrations = []string{
	`CREATE TABLE settings (name TEXT PRIMARY KEY, value BLOB NOT NULL) STRICT;`,
	`CREATE TABLE users (
	   id TEXT PRIMARY KEY,
	   email TEXT NOT NULL UNIQUE COLLATE NOCASE,
	   name TEXT NOT NULL,
	   password TEXT NOT NULL, -- argon2id, encoded; empty for a demo visitor, who cannot sign in with one
	   role TEXT NOT NULL CHECK (role IN ('owner', 'member')),
	   created_at INTEGER NOT NULL,
	   demo_until INTEGER NOT NULL DEFAULT 0 -- a demo visitor and everything theirs goes after this second
	 ) STRICT;
	 CREATE TABLE sessions (
	   hash BLOB PRIMARY KEY, -- sha256 of the cookie's secret
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   device TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   used_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX sessions_user ON sessions(user_id);
	 CREATE TABLE invites (
	   hash BLOB PRIMARY KEY,
	   made_by TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   created_at INTEGER NOT NULL,
	   until INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE sources (
	   id TEXT PRIMARY KEY,
	   url TEXT NOT NULL UNIQUE, -- the feed, fetched once for everyone who follows it
	   title TEXT NOT NULL,
	   site_url TEXT NOT NULL,
	   etag TEXT NOT NULL DEFAULT '',
	   last_modified TEXT NOT NULL DEFAULT '',
	   every INTEGER NOT NULL, -- seconds between fetches
	   next_fetch INTEGER NOT NULL,
	   last_fetch INTEGER NOT NULL DEFAULT 0,
	   failures INTEGER NOT NULL DEFAULT 0,
	   last_error TEXT NOT NULL DEFAULT '',
	   created_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX sources_next ON sources(next_fetch);
	 CREATE TABLE subscriptions (
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   source_id TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
	   title TEXT NOT NULL DEFAULT '', -- the person's own name for it, or empty
	   folder TEXT NOT NULL DEFAULT '',
	   created_at INTEGER NOT NULL,
	   PRIMARY KEY (user_id, source_id)
	 ) STRICT;
	 CREATE INDEX subscriptions_source ON subscriptions(source_id);
	 CREATE TABLE items (
	   id INTEGER PRIMARY KEY,
	   source_id TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
	   guid TEXT NOT NULL,
	   url TEXT NOT NULL,
	   title TEXT NOT NULL,
	   author TEXT NOT NULL,
	   content TEXT NOT NULL, -- sanitised HTML, safe to show
	   summary TEXT NOT NULL, -- plain text, the start of the content
	   published INTEGER NOT NULL, -- seconds; when the feed gives none, when it was first seen
	   fetched_at INTEGER NOT NULL,
	   enclosure_url TEXT NOT NULL DEFAULT '',
	   enclosure_type TEXT NOT NULL DEFAULT '',
	   UNIQUE (source_id, guid)
	 ) STRICT;
	 CREATE INDEX items_source_published ON items(source_id, published);
	 CREATE INDEX items_published ON items(published);
	 CREATE TABLE item_states (
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   read_at INTEGER NOT NULL DEFAULT 0,
	   saved_at INTEGER NOT NULL DEFAULT 0,
	   PRIMARY KEY (user_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX item_states_saved ON item_states(user_id, saved_at) WHERE saved_at > 0;`,
	`CREATE VIRTUAL TABLE items_fts USING fts5(title, body, content='', contentless_delete=1, tokenize='unicode61 remove_diacritics 2');
	 INSERT INTO items_fts (rowid, title, body) SELECT id, title, summary FROM items;
	 CREATE TRIGGER items_fts_delete AFTER DELETE ON items BEGIN DELETE FROM items_fts WHERE rowid = old.id; END;
	 ALTER TABLE item_states ADD COLUMN opened_at INTEGER NOT NULL DEFAULT 0; -- the article was opened, not only marked
	 CREATE TABLE rules (
	   id TEXT PRIMARY KEY,
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   source_id TEXT NOT NULL DEFAULT '', -- empty: every source
	   field TEXT NOT NULL CHECK (field IN ('title', 'text', 'author', 'any')),
	   words TEXT NOT NULL, -- a JSON list; any of them matches
	   action TEXT NOT NULL CHECK (action IN ('read', 'save', 'label')),
	   label TEXT NOT NULL DEFAULT '',
	   hits INTEGER NOT NULL DEFAULT 0,
	   created_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX rules_user ON rules(user_id);
	 CREATE TABLE item_labels (
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   label TEXT NOT NULL,
	   rule_id TEXT NOT NULL DEFAULT '', -- which rule put it, or empty when the person did
	   PRIMARY KEY (user_id, item_id, label)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX item_labels_label ON item_labels(user_id, label);
	 CREATE TABLE dismissed ( -- suggestions a person said no to
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   key TEXT NOT NULL,
	   PRIMARY KEY (user_id, key)
	 ) STRICT, WITHOUT ROWID;`,
	`CREATE TABLE summaries ( -- what the model wrote of an article, the same for everyone who reads it
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   lang TEXT NOT NULL,
	   text TEXT NOT NULL,
	   model TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   PRIMARY KEY (item_id, lang)
	 ) STRICT, WITHOUT ROWID;`,
	`CREATE TABLE tokens ( -- for scripts, the CLI and agents: like a session, named, until removed
	   id TEXT PRIMARY KEY,
	   hash BLOB NOT NULL UNIQUE, -- sha256 of the secret
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   name TEXT NOT NULL,
	   created_at INTEGER NOT NULL,
	   used_at INTEGER NOT NULL DEFAULT 0
	 ) STRICT;
	 CREATE INDEX tokens_user ON tokens(user_id);`,
	`CREATE TABLE entities ( -- who and what articles are about, found by the model, the same for everyone
	   id INTEGER PRIMARY KEY,
	   kind TEXT NOT NULL CHECK (kind IN ('person', 'org', 'place', 'topic')),
	   name TEXT NOT NULL, -- as first written
	   key TEXT NOT NULL, -- the name without case or accents
	   UNIQUE (kind, key)
	 ) STRICT;
	 CREATE TABLE item_entities (
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   entity_id INTEGER NOT NULL REFERENCES entities(id) ON DELETE CASCADE,
	   PRIMARY KEY (item_id, entity_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX item_entities_entity ON item_entities(entity_id);
	 CREATE TABLE tagged ( -- articles the model has read for entities, found or not
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   model TEXT NOT NULL,
	   tagged_at INTEGER NOT NULL
	 ) STRICT;`,
	`CREATE TABLE vectors ( -- an article as a vector, made by the embedder named in model
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   model TEXT NOT NULL,
	   vec BLOB NOT NULL -- little-endian float32
	 ) STRICT;`,
	`CREATE TABLE stories ( -- articles of different sources on the same news, the same for everyone
	   id INTEGER PRIMARY KEY,
	   created_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE story_items (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   story_id INTEGER NOT NULL REFERENCES stories(id) ON DELETE CASCADE
	 ) STRICT;
	 CREATE INDEX story_items_story ON story_items(story_id);
	 ALTER TABLE users ADD COLUMN edition_at INTEGER NOT NULL DEFAULT 0; -- when the person last finished an edition`,
	`CREATE TABLE watchers ( -- a person's standing questions over what arrives
	   id TEXT PRIMARY KEY,
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   name TEXT NOT NULL,
	   words TEXT NOT NULL DEFAULT '', -- as search finds them
	   entity_id INTEGER NOT NULL DEFAULT 0,
	   hook TEXT NOT NULL DEFAULT '', -- an address told of new matches
	   created_at INTEGER NOT NULL,
	   seen_id INTEGER NOT NULL, -- the newest item when the person last looked: what came after is new
	   told_id INTEGER NOT NULL, -- the newest item the hook was told of
	   told_at INTEGER NOT NULL -- when the hook was last told
	 ) STRICT;
	 CREATE INDEX watchers_user ON watchers(user_id);`,
	`ALTER TABLE users ADD COLUMN fetch_every INTEGER NOT NULL DEFAULT 0; -- seconds between fetches of their sources; 0 is DefaultEvery
	 ALTER TABLE subscriptions ADD COLUMN every INTEGER NOT NULL DEFAULT 0; -- seconds for this source; 0 is the person's`,
	`ALTER TABLE item_states ADD COLUMN later_at INTEGER NOT NULL DEFAULT 0; -- put off to read later, when
	 ALTER TABLE item_states ADD COLUMN later_until INTEGER NOT NULL DEFAULT 0; -- back among the unread then; 0 when there is time`,
	`CREATE TABLE memory ( -- what a person keeps for good: a copy of the article, which outlives its source
	   id INTEGER PRIMARY KEY,
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL DEFAULT 0, -- the article it was kept from; it may be gone since
	   url TEXT NOT NULL,
	   title TEXT NOT NULL,
	   author TEXT NOT NULL DEFAULT '',
	   source TEXT NOT NULL DEFAULT '', -- the source's name then
	   published INTEGER NOT NULL,
	   content TEXT NOT NULL, -- sanitised HTML, safe to show
	   text TEXT NOT NULL, -- plain text, for search and highlights
	   category TEXT NOT NULL DEFAULT '', -- a path, "Tecnologia/Database"; empty when not placed yet
	   placed_by TEXT NOT NULL DEFAULT '', -- '' the person, 'rule' or 'ai'
	   note TEXT NOT NULL DEFAULT '',
	   kept_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE UNIQUE INDEX memory_item ON memory(user_id, item_id) WHERE item_id > 0;
	 CREATE INDEX memory_user ON memory(user_id, kept_at);
	 CREATE TABLE marks ( -- what a person highlighted in something kept, and what they noted beside it
	   id INTEGER PRIMARY KEY,
	   memory_id INTEGER NOT NULL REFERENCES memory(id) ON DELETE CASCADE,
	   quote TEXT NOT NULL,
	   at INTEGER NOT NULL DEFAULT 0, -- where the quote starts in the plain text, to tell it from the same words elsewhere
	   note TEXT NOT NULL DEFAULT '',
	   created_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX marks_memory ON marks(memory_id);
	 CREATE VIRTUAL TABLE memory_fts USING fts5(title, body, marks, content='', contentless_delete=1, tokenize='unicode61 remove_diacritics 2');
	 CREATE TRIGGER memory_fts_delete AFTER DELETE ON memory BEGIN DELETE FROM memory_fts WHERE rowid = old.id; END;`,
	`ALTER TABLE users ADD COLUMN pick_prompt TEXT NOT NULL DEFAULT ''; -- what the person asks the AI to choose their five by
	 CREATE TABLE picks ( -- the few articles chosen for a person today, and why
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   rank INTEGER NOT NULL,
	   why TEXT NOT NULL DEFAULT '',
	   picked_by TEXT NOT NULL, -- 'rules', 'ai' or 'agent'
	   picked_at INTEGER NOT NULL,
	   PRIMARY KEY (user_id, item_id)
	 ) STRICT, WITHOUT ROWID;`,
	`ALTER TABLE subscriptions ADD COLUMN pick_weight INTEGER NOT NULL DEFAULT 0; -- -2..2: more or fewer of this source in the five
	 ALTER TABLE subscriptions ADD COLUMN pick_weight_at INTEGER NOT NULL DEFAULT 0; -- when the person last changed it
	 CREATE TABLE pick_feedback ( -- "more like this" or "less like this" on an article chosen for the person
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL, -- the article may be gone since; what is needed is kept here
	   source_id TEXT NOT NULL,
	   title TEXT NOT NULL,
	   more INTEGER NOT NULL, -- 1 more like this, 0 less
	   why TEXT NOT NULL DEFAULT '', -- why it had been chosen
	   at INTEGER NOT NULL,
	   PRIMARY KEY (user_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX pick_feedback_at ON pick_feedback(user_id, at);
	 CREATE TABLE pick_dismissed ( -- proposals from the corrections that the person answered
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   key TEXT NOT NULL,
	   at INTEGER NOT NULL,
	   PRIMARY KEY (user_id, key)
	 ) STRICT, WITHOUT ROWID;`,
	`ALTER TABLE memory ADD COLUMN vec BLOB; -- what it is about, to place it and to find what relates to it
	 ALTER TABLE memory ADD COLUMN vec_model TEXT NOT NULL DEFAULT '';
	 ALTER TABLE memory ADD COLUMN ordered_at INTEGER NOT NULL DEFAULT 0; -- when the reader last tried to place it
	 CREATE TABLE memory_echoes ( -- new articles related to something a person kept
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   memory_id INTEGER NOT NULL REFERENCES memory(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   score REAL NOT NULL,
	   found_at INTEGER NOT NULL,
	   PRIMARY KEY (memory_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX memory_echoes_user ON memory_echoes(user_id, found_at);
	 CREATE INDEX memory_echoes_item ON memory_echoes(item_id);`,
	`ALTER TABLE users ADD COLUMN pick_signals TEXT NOT NULL DEFAULT '{}'; -- how much each signal weighs in the five`,
	`CREATE TABLE otd_links ( -- a person's own OpenTodo, where what they choose to read becomes tasks
	   user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	   url TEXT NOT NULL,
	   token TEXT NOT NULL, -- an API token made in that OpenTodo; never shown again
	   account TEXT NOT NULL, -- the name of the OpenTodo account, as it said
	   choices TEXT NOT NULL DEFAULT '{}', -- what goes, in which shape, where, and what comes back
	   created_at INTEGER NOT NULL, -- only what happens after this is sent
	   checked_at INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT '' -- what went wrong at the last pass, for the person
	 ) STRICT;
	 CREATE TABLE otd_tasks ( -- an article sent to OpenTodo: its task, or the digest it is an item of
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   task_id TEXT NOT NULL,
	   digest TEXT NOT NULL DEFAULT '', -- the day (2026-12-21) or week (2026-W52) of a digest; empty for a task of its own
	   sent_at INTEGER NOT NULL,
	   closed_at INTEGER NOT NULL DEFAULT 0,
	   closed_by TEXT NOT NULL DEFAULT '', -- 'opentodo' (done there) or 'read' (read here)
	   PRIMARY KEY (user_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX otd_tasks_task ON otd_tasks(user_id, task_id);`,
	// 18: newsletters from a person's own mailbox, read over IMAP. The password is in the secrets file "mail".
	`CREATE TABLE mailboxes (
	   user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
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
	 CREATE TABLE mail_senders ( -- who sends newsletters to the mailbox, followed or not
	   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	   address TEXT NOT NULL, -- lowercased
	   name TEXT NOT NULL,
	   source_id TEXT REFERENCES sources(id) ON DELETE SET NULL, -- its source once followed
	   letters TEXT NOT NULL DEFAULT '[]', -- seconds of the letters of the last 30 days, to tell how often it writes
	   last_subject TEXT NOT NULL DEFAULT '',
	   last_at INTEGER NOT NULL DEFAULT 0,
	   dismissed_at INTEGER NOT NULL DEFAULT 0, -- the person said no
	   PRIMARY KEY (user_id, address)
	 ) STRICT, WITHOUT ROWID;`,
	// 19: long articles and kept things are searched passage by passage (embed.Packed: the vectors of their passages).
	`ALTER TABLE vectors ADD COLUMN passages BLOB;
	 ALTER TABLE memory ADD COLUMN passages BLOB;`,
	// 20: Read has one person. The owner stays, or the first account when there is no owner; the others go with all
	// that was theirs (prepare writes a copy of the database first, when there are others). Then no table says whose a
	// row is.
	singlePerson,
	// 21: what happened, hour by hour, for the statistics.
	activityTable,
	// 22: a story spans at most StorySpan (72 hours). Joined article by article, some grew into a topic of the year,
	// and lists counted thousands of articles for each row; those are broken up, and the articles of the last days
	// find a story again at the next pass of the vectorizer.
	`DELETE FROM story_items WHERE story_id IN (SELECT si.story_id FROM story_items si JOIN items i ON i.id = si.item_id
	   GROUP BY si.story_id HAVING max(i.published) - min(i.published) > 259200);
	 DELETE FROM stories WHERE id NOT IN (SELECT story_id FROM story_items);`,
	// 23: the AI puts articles in collections (collect.go): which it put there, which collections it made, and which
	// articles it looked at.
	`ALTER TABLE item_labels ADD COLUMN by_ai INTEGER NOT NULL DEFAULT 0;
	 CREATE TABLE ai_labels (
	   label TEXT PRIMARY KEY,
	   made_at INTEGER NOT NULL,
	   kept_at INTEGER NOT NULL DEFAULT 0, -- the person made it theirs; 0 while it is temporary
	   refused_at INTEGER NOT NULL DEFAULT 0 -- the person emptied it
	 ) STRICT, WITHOUT ROWID;
	 CREATE TABLE collected (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   at INTEGER NOT NULL
	 ) STRICT;`,
	// 24: the routes a person carries, with the kept articles that bear on them and what they thought along the way.
	`CREATE TABLE routes (
	   id INTEGER PRIMARY KEY,
	   title TEXT NOT NULL, -- a question or a subject, in the person's words
	   created_at INTEGER NOT NULL,
	   changed_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE route_steps ( -- in order of place: a kept article, or a thought when memory_id is null
	   id INTEGER PRIMARY KEY AUTOINCREMENT,
	   route_id INTEGER NOT NULL REFERENCES routes(id) ON DELETE CASCADE,
	   place INTEGER NOT NULL,
	   memory_id INTEGER REFERENCES memory(id) ON DELETE CASCADE,
	   bond TEXT NOT NULL DEFAULT '', -- how the article bears on it: supports, deepens, contradicts
	   text TEXT NOT NULL DEFAULT '', -- why it does, or the thought
	   added_by TEXT NOT NULL DEFAULT '', -- ai when an agent added it
	   created_at INTEGER NOT NULL,
	   UNIQUE (route_id, memory_id)
	 ) STRICT;
	 CREATE INDEX route_steps_memory ON route_steps(memory_id);`,
	// 25: the text of an article read from its own page, beside what its feed gave (pages.go).
	`CREATE TABLE item_pages (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   content TEXT NOT NULL DEFAULT '', -- sanitised HTML, safe to show; empty while there is none
	   text TEXT NOT NULL DEFAULT '', -- its plain text, for search
	   tries INTEGER NOT NULL DEFAULT 0,
	   tried_at INTEGER NOT NULL DEFAULT 0,
	   refused INTEGER NOT NULL DEFAULT 0 -- the person went back to the feed's text
	 ) STRICT;
	 ALTER TABLE subscriptions ADD COLUMN pages TEXT NOT NULL DEFAULT ''; -- when its articles are read whole: '' opened or kept, always, never`,
	// 26: a pick keeps what the signals said of it when it was chosen, so it still explains itself once read.
	`ALTER TABLE picks ADD COLUMN reason TEXT NOT NULL DEFAULT '';
	ALTER TABLE picks ADD COLUMN signals TEXT NOT NULL DEFAULT '';`,
	// 27: saving is keeping. keepSaved then copies what was saved into the memory and drops saved_at.
	`ALTER TABLE memory ADD COLUMN from_saved INTEGER NOT NULL DEFAULT 0; -- it was only saved, before 27: not sent to OpenTodo nor placed by the AI unasked
	CREATE TABLE new_rules (
	  id TEXT PRIMARY KEY,
	  source_id TEXT NOT NULL DEFAULT '', -- empty: every source
	  field TEXT NOT NULL CHECK (field IN ('title', 'text', 'author', 'any')),
	  words TEXT NOT NULL, -- a JSON list; any of them matches
	  action TEXT NOT NULL CHECK (action IN ('read', 'keep', 'label')),
	  label TEXT NOT NULL DEFAULT '',
	  hits INTEGER NOT NULL DEFAULT 0,
	  created_at INTEGER NOT NULL
	) STRICT;
	INSERT INTO new_rules SELECT id, source_id, field, words, CASE action WHEN 'save' THEN 'keep' ELSE action END, label, hits, created_at FROM rules;
	DROP TABLE rules;
	ALTER TABLE new_rules RENAME TO rules;`,
	// 28: a summary remembers the instructions it was made with, so that changing them makes it anew when asked.
	`ALTER TABLE summaries ADD COLUMN made_with TEXT NOT NULL DEFAULT ''; -- a mark of the person's instructions; empty: Read's own`,
	// 29: the sources read through the owner's proxy (OTR_PROXY).
	`ALTER TABLE subscriptions ADD COLUMN proxy INTEGER NOT NULL DEFAULT 0;`,
	// 30: how the app looks: light, dark or as the device, and a theme for each side (empty is OpenTodo's own look).
	`ALTER TABLE owner ADD COLUMN theme_mode TEXT NOT NULL DEFAULT 'system';
	ALTER TABLE owner ADD COLUMN theme_light TEXT NOT NULL DEFAULT ''; -- builtin:ID or user:ID
	ALTER TABLE owner ADD COLUMN theme_dark TEXT NOT NULL DEFAULT '';
	CREATE TABLE themes ( -- the person's own, made in OpenTodo or found elsewhere
	  id TEXT PRIMARY KEY,
	  doc TEXT NOT NULL UNIQUE, -- an OpenTodo theme document without its id, with sorted keys: the same theme is here once
	  created_at INTEGER NOT NULL
	) STRICT;`,
	// 31: podcasts: how long an episode lasts, and where the person stopped in it.
	`ALTER TABLE items ADD COLUMN enclosure_seconds INTEGER NOT NULL DEFAULT 0; -- as the feed says, or a player measured; 0 unknown
	ALTER TABLE item_states ADD COLUMN heard INTEGER NOT NULL DEFAULT 0; -- seconds, where to go on from; 0 from the start
	ALTER TABLE item_states ADD COLUMN heard_at INTEGER NOT NULL DEFAULT 0;`,
	// 32: the collections shared as a feed (share.go), and when an article was put in a collection.
	`ALTER TABLE item_labels ADD COLUMN added_at INTEGER NOT NULL DEFAULT 0; -- 0: before this was noted
	CREATE TABLE shared_labels (
	  label TEXT PRIMARY KEY,
	  id TEXT NOT NULL UNIQUE, -- half of the secret in the feed's address; the other half is its signature
	  whole INTEGER NOT NULL DEFAULT 0, -- whole articles, or only how they begin
	  shared_at INTEGER NOT NULL
	) STRICT;`,
	// 33: words a rule leaves out, exact words in quotes, and searches with a way of writing (words.Parse). What was
	// written before keeps its meaning: a rule's word already in quotes looked for the quotes too, so it gets a pair
	// around it; to a watcher every mark was a space.
	`ALTER TABLE rules ADD COLUMN but_not TEXT NOT NULL DEFAULT '[]'; -- a JSON list; none of them may be there
	UPDATE rules SET words = (SELECT json_group_array(iif(value GLOB '"?*"', '"' || value || '"', value)) FROM (SELECT value FROM json_each(rules.words) ORDER BY key))
	  WHERE words LIKE '%"\"%\""%';
	UPDATE watchers SET words = trim(replace(replace(replace(replace(replace(replace(replace(replace(words,
	    '"', ' '), '“', ' '), '”', ' '), '„', ' '), '«', ' '), '»', ' '), ':', ' '), '-', ' '))
	  WHERE words GLOB '*[":“”„«»]*' OR ' ' || words GLOB '*[^a-zA-Z0-9]-*';`,
	// 34: a web page is kept by its address, once, and an article is found by it.
	`CREATE INDEX memory_url ON memory(url);
	CREATE INDEX items_url ON items(url);`,
	// 35: passwords for other RSS apps, beside the tokens: they open the Google Reader API and nothing else.
	`ALTER TABLE tokens ADD COLUMN app INTEGER NOT NULL DEFAULT 0;`,
	// 36: pages without a feed: the path of the list of links followed on the page, and the links seen in it, so that
	// one that is still there is not new again when its article is gone.
	`ALTER TABLE sources ADD COLUMN list TEXT NOT NULL DEFAULT '';
	 CREATE TABLE page_links (
	   source_id TEXT NOT NULL REFERENCES sources (id) ON DELETE CASCADE,
	   url       TEXT NOT NULL,
	   PRIMARY KEY (source_id, url)
	 ) STRICT, WITHOUT ROWID;`,
	// 37: subjects muted for a while (mutes.go), and the articles each hides.
	`CREATE TABLE mutes (
	  id TEXT PRIMARY KEY,
	  words TEXT NOT NULL, -- a search (words.Parse)
	  until INTEGER NOT NULL, -- 0: until the person ends it
	  created_at INTEGER NOT NULL
	) STRICT;
	CREATE TABLE muted (
	  item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	  mute_id TEXT NOT NULL REFERENCES mutes(id) ON DELETE CASCADE,
	  PRIMARY KEY (item_id, mute_id)
	) STRICT, WITHOUT ROWID;
	CREATE INDEX muted_mute ON muted(mute_id);`,
	// 38: the sources and folders whose lists the person wants oldest first.
	`ALTER TABLE subscriptions ADD COLUMN oldest_first INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE oldest_first_folders (folder TEXT PRIMARY KEY) STRICT;`,
	// 39: watchers that notify the person's devices, and the devices (push.go).
	`ALTER TABLE watchers ADD COLUMN notify INTEGER NOT NULL DEFAULT 0;
	CREATE TABLE push_devices ( -- the browsers the person allowed to be notified
	  id TEXT PRIMARY KEY,
	  session BLOB NOT NULL UNIQUE REFERENCES sessions(hash) ON DELETE CASCADE, -- the sign-in that allowed it, and ends it
	  name TEXT NOT NULL,
	  endpoint TEXT NOT NULL UNIQUE, -- its address at its maker's push service
	  p256dh TEXT NOT NULL,
	  auth TEXT NOT NULL,
	  allowed_at INTEGER NOT NULL,
	  sent_at INTEGER NOT NULL DEFAULT 0, -- when a notification last went through
	  problem TEXT NOT NULL DEFAULT '' -- why the last one did not
	) STRICT;`,
	// 40: what came from a file of another app, and the kept things whose text is still to be read from their page.
	`ALTER TABLE memory ADD COLUMN imported_at INTEGER NOT NULL DEFAULT 0; -- 0: kept in Read
	CREATE TABLE kept_waiting (
	  memory_id INTEGER PRIMARY KEY REFERENCES memory(id) ON DELETE CASCADE,
	  quotes TEXT NOT NULL DEFAULT '[]', -- highlights to put in the text once it is there, as JSON
	  tries INTEGER NOT NULL DEFAULT 0,
	  try_at INTEGER NOT NULL DEFAULT 0
	) STRICT;`,
	// 41: what is said in an episode: the file its feed names (podcast:transcript), read into item_pages.
	`ALTER TABLE items ADD COLUMN transcript_url TEXT NOT NULL DEFAULT '';
	ALTER TABLE item_pages ADD COLUMN said INTEGER NOT NULL DEFAULT 0; -- the text is an episode's transcript`,
	// 42: where the person stopped reading an article: a character of its plain text, where a paragraph starts.
	`ALTER TABLE item_states ADD COLUMN place INTEGER NOT NULL DEFAULT 0; -- 0 from the start`,
	`ALTER TABLE item_pages ADD COLUMN said_by TEXT NOT NULL DEFAULT ''; -- the model that wrote what is said; '' the podcast`,
	// 44: the sound of an article, made by a service the owner set up. The sound itself is a file in the data folder.
	`CREATE TABLE item_sounds (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   file TEXT NOT NULL,
	   text_hash TEXT NOT NULL, -- of the text it says: another text has no sound
	   model TEXT NOT NULL,
	   voice TEXT NOT NULL,
	   seconds REAL NOT NULL,
	   marks TEXT NOT NULL, -- JSON: the place and the second each paragraph starts at
	   made_at INTEGER NOT NULL
	 )`,
	// 45: what was put off after it was opened was still marked read, so Later did not list it. It is still to read.
	`UPDATE item_states SET read_at = 0 WHERE read_at > 0 AND later_at > read_at`,
	// 46: a rule is a list of conditions, all to be met, and a list of actions, and can be paused. What a rule said in
	// columns (its words in a field, those left out, a source, one action) becomes the same lists.
	`CREATE TABLE new_rules (
	  id TEXT PRIMARY KEY,
	  conditions TEXT NOT NULL, -- JSON, a list of Condition
	  actions TEXT NOT NULL, -- JSON, a list of Action
	  paused INTEGER NOT NULL DEFAULT 0,
	  hits INTEGER NOT NULL DEFAULT 0,
	  created_at INTEGER NOT NULL
	) STRICT;
	INSERT INTO new_rules (id, conditions, actions, hits, created_at) SELECT id,
	  '[' || json_object('field', field, 'values', json(words))
	    || iif(but_not = '[]', '', ',' || json_object('field', field, 'not', json('true'), 'values', json(but_not)))
	    || iif(source_id = '', '', ',' || json_object('field', 'source', 'values', json_array(source_id))) || ']',
	  '[' || iif(action = 'label', json_object('do', action, 'label', label), json_object('do', action)) || ']',
	  hits, created_at FROM rules ORDER BY created_at, rowid;
	DROP TABLE rules;
	ALTER TABLE new_rules RENAME TO rules;`,
	// 47: the vectors of Hacker News articles were made of the lines its feed writes under each, so they all looked
	// alike: they are made again, without them.
	`DELETE FROM vectors WHERE item_id IN (SELECT id FROM items WHERE content LIKE '%Comments URL: %# Comments: %')`,
	// 48: the person's own accent, #rrggbb, in place of the theme's.
	`ALTER TABLE owner ADD COLUMN theme_accent TEXT NOT NULL DEFAULT ''`,
	// 49: where the app asks for the picture that stands for an article. Those there already take the first of their
	// text, except letters (no address), whose first picture is a logo.
	`ALTER TABLE items ADD COLUMN picture TEXT NOT NULL DEFAULT '';
	 UPDATE items SET picture = replace('/api/v1/image?' || substr(content, instr(content, 'src="/api/v1/image?') + 19,
	   instr(substr(content, instr(content, 'src="/api/v1/image?') + 19), '"') - 1), '&amp;', '&')
	 WHERE url != '' AND instr(content, 'src="/api/v1/image?') > 0;`,
	// 50: when a highlight comes back to the person, and what they want to be asked before they see it again.
	`ALTER TABLE marks ADD COLUMN question TEXT NOT NULL DEFAULT '';
	 ALTER TABLE marks ADD COLUMN hide TEXT NOT NULL DEFAULT '[]'; -- JSON: the words of the quote to cover, by their place
	 ALTER TABLE marks ADD COLUMN rests_days INTEGER NOT NULL DEFAULT 0; -- how long it rests; -1 for good, 0 never answered
	 ALTER TABLE marks ADD COLUMN rests_until INTEGER NOT NULL DEFAULT 0;`,
	// 51: the originals of what came from a file, in parts of 256 KB.
	`CREATE TABLE item_files (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   name TEXT NOT NULL,
	   type TEXT NOT NULL,
	   hash TEXT NOT NULL UNIQUE, -- SHA-256
	   size INTEGER NOT NULL
	 );
	 CREATE TABLE item_file_parts (
	   item_id INTEGER NOT NULL REFERENCES item_files(item_id) ON DELETE CASCADE,
	   n INTEGER NOT NULL,
	   data BLOB NOT NULL,
	   PRIMARY KEY (item_id, n)
	 );`,
	// 52: articles translated by the AI, as far as it got: what was paid for once is not asked for again.
	`CREATE TABLE translations (
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   lang TEXT NOT NULL,
	   text_hash TEXT NOT NULL, -- of the title and the text translated: another text is translated anew
	   parts TEXT NOT NULL, -- JSON: each run of words, by its place (content.Split)
	   model TEXT NOT NULL,
	   made_at INTEGER NOT NULL,
	   PRIMARY KEY (item_id, lang)
	 );`,
	// 53: what changed in the memory, in order, so that a copy elsewhere takes only that. The order is a count and not a
	// moment: two changes in a second have an order, and no clock is asked. And the pages of kept things a person shares.
	`CREATE TABLE memory_clock (n INTEGER NOT NULL);
	 INSERT INTO memory_clock VALUES (1);
	 ALTER TABLE memory ADD COLUMN changed INTEGER NOT NULL DEFAULT 1; -- the count when it, or a highlight in it, last changed
	 CREATE INDEX memory_changed ON memory(changed);
	 CREATE TABLE memory_gone ( -- what was kept and is no longer
	   id INTEGER PRIMARY KEY,
	   changed INTEGER NOT NULL
	 );
	 CREATE TRIGGER memory_added AFTER INSERT ON memory BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   DELETE FROM memory_gone WHERE id = new.id;
	   UPDATE memory SET changed = (SELECT n FROM memory_clock) WHERE id = new.id;
	 END;
	 CREATE TRIGGER memory_edited AFTER UPDATE OF url, title, author, source, published, content, category, note ON memory
	 WHEN (old.url, old.title, old.author, old.source, old.published, old.content, old.category, old.note)
	   IS NOT (new.url, new.title, new.author, new.source, new.published, new.content, new.category, new.note) BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   UPDATE memory SET changed = (SELECT n FROM memory_clock) WHERE id = new.id;
	 END;
	 CREATE TRIGGER memory_removed AFTER DELETE ON memory BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   INSERT INTO memory_gone SELECT old.id, n FROM memory_clock;
	 END;
	 CREATE TRIGGER marks_added AFTER INSERT ON marks BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   UPDATE memory SET changed = (SELECT n FROM memory_clock) WHERE id = new.memory_id;
	 END;
	 CREATE TRIGGER marks_edited AFTER UPDATE OF quote, note, question, hide ON marks
	 WHEN (old.quote, old.note, old.question, old.hide) IS NOT (new.quote, new.note, new.question, new.hide) BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   UPDATE memory SET changed = (SELECT n FROM memory_clock) WHERE id = new.memory_id;
	 END;
	 CREATE TRIGGER marks_removed AFTER DELETE ON marks BEGIN
	   UPDATE memory_clock SET n = n + 1;
	   UPDATE memory SET changed = (SELECT n FROM memory_clock) WHERE id = old.memory_id;
	 END;
	 CREATE TABLE shared_memory (
	   memory_id INTEGER PRIMARY KEY REFERENCES memory(id) ON DELETE CASCADE,
	   id TEXT NOT NULL UNIQUE, -- the half of the address that finds it (share.go)
	   shared_at INTEGER NOT NULL
	 );`,
	// 54: one library (OpenSpec change one-library). When the person last did something with an article, by hand and not
	// through a rule or "mark all read", and the place of an article in a collection that has an order of its own.
	// What they opened in the last two weeks and left before its end was marked read all the same: it is still to
	// finish. routesIntoCollections then makes the routes collections, and drops them.
	`ALTER TABLE item_states ADD COLUMN touched_at INTEGER NOT NULL DEFAULT 0;
	 INSERT INTO item_states (item_id, touched_at) SELECT item_id, kept_at FROM memory WHERE item_id IN (SELECT id FROM items)
	   ON CONFLICT DO UPDATE SET touched_at = excluded.touched_at;
	 UPDATE item_states SET touched_at = max(touched_at, opened_at, heard_at, later_at, iif(opened_at > 0 OR heard_at > 0, read_at, 0));
	 UPDATE item_states SET read_at = 0 WHERE place >= 400 AND read_at > 0 AND opened_at > unixepoch() - 14 * 86400
	   AND item_id IN (SELECT id FROM items WHERE enclosure_url = '');
	 CREATE INDEX item_states_touched ON item_states(touched_at) WHERE touched_at > 0;
	 ALTER TABLE item_labels ADD COLUMN place INTEGER NOT NULL DEFAULT 0; -- from 1; 0: it has none`,
	// 55: an area for podcasts (OpenSpec change podcast-area): the cover and the description of a source. A feed that did
	// not change would never bring them, so the podcasts are read once more. Their episodes leave the five of today.
	`ALTER TABLE sources ADD COLUMN picture TEXT NOT NULL DEFAULT '';
	 ALTER TABLE sources ADD COLUMN about TEXT NOT NULL DEFAULT '';
	 UPDATE sources SET etag = '', last_modified = '', next_fetch = 0
	   WHERE id IN (SELECT source_id FROM items WHERE enclosure_url != '' AND lower(enclosure_type) LIKE 'audio/%');
	 DELETE FROM picks WHERE item_id IN (SELECT id FROM items WHERE enclosure_url != '' AND lower(enclosure_type) LIKE 'audio/%');`,
	// 56: the contents a book gives of itself.
	`ALTER TABLE item_files ADD COLUMN chapters TEXT NOT NULL DEFAULT ''; -- JSON: content.Chapter; empty: it gives none`,
	// 57: what is lined up to hear.
	`CREATE TABLE queue (
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE,
	   place INTEGER NOT NULL, -- the next one first
	   added_at INTEGER NOT NULL
	 ) STRICT;`,
	// 58: the person's own order of what they follow, and what each list shows.
	`ALTER TABLE subscriptions ADD COLUMN place INTEGER; -- in its folder; NULL: after those with one, by name
	 ALTER TABLE subscriptions ADD COLUMN shows TEXT NOT NULL DEFAULT ''; -- unread, all or read; empty: not chosen
	 CREATE TABLE folder_ways (
	   folder TEXT PRIMARY KEY,
	   place INTEGER, -- among the folders; NULL: after those with one, by name
	   shows TEXT NOT NULL DEFAULT ''
	 ) STRICT;`,
	// 59: an address made for newsletters, in the mailbox.
	`ALTER TABLE mailbox ADD COLUMN letters TEXT NOT NULL DEFAULT '';`,
	// 60: the keys of the phones' widgets, which open today's five only.
	`CREATE TABLE widget_keys (
	   session BLOB PRIMARY KEY REFERENCES sessions(hash) ON DELETE CASCADE, -- the sign-in of the phone, which ends it
	   hash BLOB NOT NULL UNIQUE,
	   made_at INTEGER NOT NULL
	 ) STRICT;`,
	// 61: the articles the AI has still to read for a rule on what they are about (asking.go).
	`CREATE TABLE rule_waiting (
	   rule_id TEXT NOT NULL REFERENCES rules(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   PRIMARY KEY (rule_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX rule_waiting_item ON rule_waiting (item_id);`,
	// 62: the lists show each piece of news once (OpenSpec change news-once), so a story must hold one alone. Those made
	// before were found by the vectors only; the articles of the last days find theirs again at the next pass.
	`DELETE FROM stories;`,
	// 63: the other services what is kept goes to (OpenSpec change other-services). Their tokens are in secrets/services.json.
	`CREATE TABLE services (
	   name TEXT PRIMARY KEY,
	   address TEXT NOT NULL, -- empty for Notion
	   account TEXT NOT NULL, -- the workspace, or the name to sign in with
	   place TEXT NOT NULL, -- JSON: services.Database, for Notion
	   choices TEXT NOT NULL, -- JSON, read by the server
	   start INTEGER NOT NULL, -- memory_clock when it was connected, or 0 when what was kept before goes too
	   cursor INTEGER NOT NULL, -- memory_clock of the last change looked at
	   checked_at INTEGER NOT NULL DEFAULT 0,
	   problem TEXT NOT NULL DEFAULT '' -- why the last pass stopped, as a word the app knows
	 ) STRICT;
	 CREATE TABLE service_things (
	   service TEXT NOT NULL REFERENCES services(name) ON DELETE CASCADE,
	   memory_id INTEGER NOT NULL,
	   ref TEXT NOT NULL DEFAULT '', -- where it is there; empty: its sending began, and no answer came
	   stamp TEXT NOT NULL DEFAULT '',
	   marks TEXT NOT NULL DEFAULT '[]',
	   sum TEXT NOT NULL DEFAULT '', -- of what was sent
	   sent_at INTEGER NOT NULL DEFAULT 0,
	   removed INTEGER NOT NULL DEFAULT 0, -- the person deleted it there
	   refused TEXT NOT NULL DEFAULT '', -- what the service said of it
	   PRIMARY KEY (service, memory_id)
	 ) STRICT, WITHOUT ROWID;`,
	// 64: what an article said before it was edited (OpenSpec change what-changed), and when its page is looked at again.
	`CREATE TABLE item_edits (
	   id INTEGER PRIMARY KEY,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   page INTEGER NOT NULL, -- 1: the text of its page, 0: of its feed
	   title TEXT NOT NULL,
	   text TEXT NOT NULL, -- plain, one paragraph a line
	   since INTEGER NOT NULL,
	   until INTEGER NOT NULL
	 ) STRICT;
	 CREATE INDEX item_edits_item ON item_edits (item_id, page, until);
	 ALTER TABLE item_pages ADD COLUMN look_at INTEGER NOT NULL DEFAULT 0; -- 0: not again; 1: at the next pass
	 CREATE INDEX item_pages_look ON item_pages (look_at) WHERE look_at > 0;`,
	// 65: watchers that look on the web too (webwatch.go), and what each was given there, by a sum of its address: 0 for
	// what was not an article for it.
	`ALTER TABLE watchers ADD COLUMN web INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE watchers ADD COLUMN lang TEXT NOT NULL DEFAULT '';
	 ALTER TABLE watchers ADD COLUMN web_at INTEGER NOT NULL DEFAULT 0; -- when it last looked there
	 ALTER TABLE watchers ADD COLUMN web_problem TEXT NOT NULL DEFAULT ''; -- why it could not, as a code of the API
	 CREATE TABLE web_seen (
	   watcher_id TEXT NOT NULL REFERENCES watchers(id) ON DELETE CASCADE,
	   sum BLOB NOT NULL,
	   item_id INTEGER NOT NULL,
	   seen_at INTEGER NOT NULL,
	   PRIMARY KEY (watcher_id, sum)
	 ) STRICT, WITHOUT ROWID;`,
	// 66: sources that notify, phone apps that are notified by asking, and what they are told (notices.go).
	`ALTER TABLE subscriptions ADD COLUMN notify INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE subscriptions ADD COLUMN notify_from INTEGER NOT NULL DEFAULT 0; -- the last item told, or -1 until its first fetch
	 ALTER TABLE push_devices ADD COLUMN app INTEGER NOT NULL DEFAULT 0; -- a phone app: it asks, and has no address
	 CREATE TABLE notices (
	   id INTEGER PRIMARY KEY AUTOINCREMENT, -- counts on, so that a phone asks for what comes after the last it had
	   watcher TEXT NOT NULL DEFAULT '', -- of a watcher, else of a source
	   source TEXT NOT NULL DEFAULT '',
	   item INTEGER NOT NULL, -- the newest article it tells of
	   more INTEGER NOT NULL DEFAULT 0, -- how many others
	   title TEXT NOT NULL,
	   body TEXT NOT NULL,
	   made_at INTEGER NOT NULL
	 ) STRICT;`,
	// 67: pages followed for what changes in them (OpenSpec change page-changes), and what they said at the last look.
	`ALTER TABLE sources ADD COLUMN watch TEXT NOT NULL DEFAULT ''; -- the part: page, price or a path; empty: not one of them
	 CREATE TABLE watched_pages (
	   source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
	   text TEXT NOT NULL, -- plain, a line for each block
	   doubt INTEGER NOT NULL DEFAULT 0, -- 1: the last look found nearly nothing of it
	   looked_at INTEGER NOT NULL
	 ) STRICT;`,
	// 68: the whole archive of a source (OpenSpec change whole-archive): how far it was read (archive.go), and which
	// items it brought.
	`CREATE TABLE archives (
	   source_id TEXT PRIMARY KEY REFERENCES sources(id) ON DELETE CASCADE,
	   state TEXT NOT NULL DEFAULT 'reading',
	   next TEXT NOT NULL DEFAULT '',
	   way INTEGER NOT NULL DEFAULT 0,
	   last TEXT NOT NULL DEFAULT '',
	   pages INTEGER NOT NULL DEFAULT 0,
	   added INTEGER NOT NULL DEFAULT 0,
	   failures INTEGER NOT NULL DEFAULT 0,
	   error TEXT NOT NULL DEFAULT '',
	   delay INTEGER NOT NULL DEFAULT 0, -- seconds between two pages, when the site wants more than usual
	   next_at INTEGER NOT NULL
	 ) STRICT, WITHOUT ROWID;
	 CREATE TABLE archive_pages ( -- articles that a map of the site names, to read one by one
	   source_id TEXT NOT NULL REFERENCES archives(source_id) ON DELETE CASCADE,
	   place INTEGER NOT NULL,
	   url TEXT NOT NULL,
	   tries INTEGER NOT NULL DEFAULT 0,
	   PRIMARY KEY (source_id, place)
	 ) STRICT, WITHOUT ROWID;
	 ALTER TABLE items ADD COLUMN archive INTEGER NOT NULL DEFAULT 0;`,
	// 69: one way to file (OpenSpec change one-way-to-file): whether a shared feed has all that its collection holds,
	// what is kept in it and what is below it too. Those shared before keep to what they had (share.go).
	`ALTER TABLE shared_labels ADD COLUMN all_in INTEGER NOT NULL DEFAULT 0;`,
	// 70: the collections the person made, named, coloured or moved (OpenSpec change shape-collections), which are there when
	// they are empty too (shape.go).
	`CREATE TABLE collections (
	   label TEXT PRIMARY KEY,
	   place INTEGER, -- among those beside it; NULL: after those with one, by name
	   hue TEXT NOT NULL DEFAULT '', -- empty: the one of its name
	   made_at INTEGER NOT NULL
	 ) STRICT, WITHOUT ROWID;`,
	// 71: the front pages a person made (OpenSpec change front-pages), and the articles chosen for each.
	`CREATE TABLE fronts (
	   id TEXT PRIMARY KEY,
	   name TEXT NOT NULL,
	   draws TEXT NOT NULL, -- JSON: FrontDraws
	   created_at INTEGER NOT NULL,
	   chosen_at INTEGER NOT NULL DEFAULT 0, -- when its articles were chosen; 0: they are to be chosen
	   chosen_by TEXT NOT NULL DEFAULT ''
	 ) STRICT;
	 CREATE TABLE front_picks (
	   front_id TEXT NOT NULL REFERENCES fronts(id) ON DELETE CASCADE,
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   rank INTEGER NOT NULL,
	   why TEXT NOT NULL DEFAULT '',
	   reason TEXT NOT NULL DEFAULT '',
	   signals TEXT NOT NULL DEFAULT '[]',
	   PRIMARY KEY (front_id, item_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX front_picks_item ON front_picks (item_id);`,
	// 72: the tables (OpenSpec change tables): where a person lays out articles, highlights and notes, and writes of them. A card
	// has its own copy of what it says; off_at is when it was taken off the table.
	`CREATE TABLE tabletops (
	   id TEXT PRIMARY KEY,
	   name TEXT NOT NULL,
	   page TEXT NOT NULL DEFAULT '[]', -- the person's text, as JSON: []Block
	   page_n INTEGER NOT NULL DEFAULT 0,
	   made_at INTEGER NOT NULL,
	   changed_at INTEGER NOT NULL
	 ) STRICT;
	 CREATE TABLE table_cards (
	   table_id TEXT NOT NULL REFERENCES tabletops(id) ON DELETE CASCADE,
	   id TEXT NOT NULL,
	   kind TEXT NOT NULL CHECK (kind IN ('article', 'quote', 'note', 'heading')),
	   x INTEGER NOT NULL,
	   y INTEGER NOT NULL,
	   z INTEGER NOT NULL DEFAULT 0,
	   hue TEXT NOT NULL DEFAULT '',
	   words TEXT NOT NULL DEFAULT '',
	   item_id INTEGER NOT NULL DEFAULT 0,
	   memory_id INTEGER NOT NULL DEFAULT 0,
	   mark_id INTEGER NOT NULL DEFAULT 0,
	   title TEXT NOT NULL DEFAULT '',
	   author TEXT NOT NULL DEFAULT '',
	   source TEXT NOT NULL DEFAULT '',
	   url TEXT NOT NULL DEFAULT '',
	   published INTEGER NOT NULL DEFAULT 0,
	   off_at INTEGER NOT NULL DEFAULT 0,
	   PRIMARY KEY (table_id, id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX table_cards_item ON table_cards(item_id) WHERE item_id > 0;
	 CREATE TABLE table_links (
	   table_id TEXT NOT NULL,
	   a TEXT NOT NULL,
	   b TEXT NOT NULL,
	   says TEXT NOT NULL DEFAULT '',
	   PRIMARY KEY (table_id, a, b),
	   FOREIGN KEY (table_id, a) REFERENCES table_cards(table_id, id) ON DELETE CASCADE,
	   FOREIGN KEY (table_id, b) REFERENCES table_cards(table_id, id) ON DELETE CASCADE
	 ) STRICT, WITHOUT ROWID;`,
	// 73: the atlas (OpenSpec change atlas): names found without a model, in articles and in what is kept, and what the person
	// says of them. rekeyEntities then gives the names there were the keys of package names.
	`CREATE TABLE names (
	   id INTEGER PRIMARY KEY,
	   kind TEXT NOT NULL CHECK (kind IN ('', 'person', 'org', 'place', 'topic')), -- empty: nothing says what it is
	   name TEXT NOT NULL, -- as most articles write it
	   key TEXT NOT NULL, -- what makes two writings the same (names.Key)
	   sure INTEGER NOT NULL DEFAULT 0, -- who says what it is: 0 a guess, 1 the model, 2 the person
	   votes INTEGER NOT NULL DEFAULT 0, -- of its writing, over the others (see vote)
	   same_as INTEGER NOT NULL DEFAULT 0, -- the name the person says it is another writing of; 0 none
	   hidden INTEGER NOT NULL DEFAULT 0, -- the person says it is not a name
	   UNIQUE (key, kind)
	 ) STRICT;
	 INSERT INTO names (id, kind, name, key, sure) SELECT id, kind, name, key, 1 FROM entities;
	 CREATE INDEX names_same ON names(same_as) WHERE same_as != 0;
	 CREATE TABLE item_names (
	   item_id INTEGER NOT NULL REFERENCES items(id) ON DELETE CASCADE,
	   name_id INTEGER NOT NULL REFERENCES names(id) ON DELETE CASCADE,
	   times INTEGER NOT NULL DEFAULT 0, -- how often the text has it
	   main INTEGER NOT NULL DEFAULT 0, -- the article is about it, rather than naming it in passing
	   told INTEGER NOT NULL DEFAULT 0, -- the model says so
	   PRIMARY KEY (item_id, name_id)
	 ) STRICT, WITHOUT ROWID;
	 INSERT INTO item_names (item_id, name_id, main, told) SELECT item_id, entity_id, 1, 1 FROM item_entities;
	 CREATE INDEX item_names_name ON item_names(name_id, item_id);
	 DROP TABLE item_entities;
	 DROP TABLE entities;
	 CREATE TABLE kept_names (
	   memory_id INTEGER NOT NULL REFERENCES memory(id) ON DELETE CASCADE,
	   name_id INTEGER NOT NULL REFERENCES names(id) ON DELETE CASCADE,
	   times INTEGER NOT NULL,
	   main INTEGER NOT NULL,
	   PRIMARY KEY (memory_id, name_id)
	 ) STRICT, WITHOUT ROWID;
	 CREATE INDEX kept_names_name ON kept_names(name_id, memory_id);
	 CREATE TABLE items_named ( -- the articles read for names
	   item_id INTEGER PRIMARY KEY REFERENCES items(id) ON DELETE CASCADE
	 ) STRICT;
	 CREATE TABLE kept_named (
	   memory_id INTEGER PRIMARY KEY REFERENCES memory(id) ON DELETE CASCADE
	 ) STRICT;
	 CREATE TRIGGER kept_named_again AFTER UPDATE OF title, text ON memory
	 WHEN (old.title, old.text) IS NOT (new.title, new.text) BEGIN DELETE FROM kept_named WHERE memory_id = new.id; END;
	 CREATE TRIGGER items_named_again AFTER UPDATE OF title, content ON items
	 WHEN (old.title, old.content) IS NOT (new.title, new.content) BEGIN DELETE FROM items_named WHERE item_id = new.id; END;
	 CREATE TRIGGER items_named_page AFTER INSERT ON item_pages WHEN new.content != '' BEGIN DELETE FROM items_named WHERE item_id = new.item_id; END;
	 CREATE TRIGGER items_named_paged AFTER UPDATE OF content ON item_pages WHEN old.content IS NOT new.content
	 BEGIN DELETE FROM items_named WHERE item_id = new.item_id; END;
	 CREATE TRIGGER items_named_unpaged AFTER DELETE ON item_pages WHEN old.content != '' BEGIN DELETE FROM items_named WHERE item_id = old.item_id; END;`,
	// 74: the person's own service that gives the whole text of a source's articles; of those, item_pages.said_by is 'service'.
	`ALTER TABLE subscriptions ADD COLUMN text_service TEXT NOT NULL DEFAULT '';`,
	// 75: who may read an article, as its page says (access.go), and when that was looked for; rule_waiting also holds what a
	// rule waits for that.
	`ALTER TABLE item_pages ADD COLUMN access TEXT NOT NULL DEFAULT '';
	 ALTER TABLE item_pages ADD COLUMN looked_at INTEGER NOT NULL DEFAULT 0;`,
}

const databaseFile = "read.db"

// Open opens or creates the database in dir.
func Open(ctx context.Context, dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := writable(dir); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, databaseFile)
	file := "file:" + (&url.URL{Path: path}).EscapedPath() + "?"
	// temp_store(MEMORY): sorts and temporary tables need no writable temp folder (the image is read-only).
	// synchronous(NORMAL) is safe in WAL mode: a power cut can lose the last commits, never corrupt the file.
	query := url.Values{"_pragma": {"busy_timeout(5000)", "foreign_keys(1)", "journal_mode(WAL)", "secure_delete(1)",
		"synchronous(NORMAL)", "temp_store(MEMORY)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", file+query.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, file: file, dir: dir, aiKeys: secrets.Open(dir, "ai"), webKeys: secrets.Open(dir, "web"), otdTokens: secrets.Open(dir, "opentodo"), serverKeys: secrets.Open(dir, "server"), mailPasswords: secrets.Open(dir, "mail"),
		sourceLogins: secrets.Open(dir, "sources"), serviceTokens: secrets.Open(dir, "services")}
	if err := s.prepare(ctx); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	// The reader opens after the writer made and migrated the file.
	read := url.Values{"_pragma": {"busy_timeout(5000)", "query_only(1)", "temp_store(MEMORY)"}}
	if s.rd, err = sql.Open("sqlite", file+read.Encode()); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	s.rd.SetMaxOpenConns(ReaderConns)
	s.rd.SetMaxIdleConns(ReaderConns)
	if err := s.rd.PingContext(ctx); err != nil {
		return nil, errors.Join(err, s.rd.Close(), db.Close())
	}
	if err := s.moveSecrets(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("moving keys out of the database: %w", err), s.rd.Close(), db.Close())
	}
	return s, os.Chmod(path, 0o600)
}

// writable says what to do when the folder belongs to someone else, as a folder of the host does that Docker made.
func writable(dir string) error {
	f, err := os.CreateTemp(dir, ".try-")
	if errors.Is(err, fs.ErrPermission) {
		me := fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())
		return fmt.Errorf("cannot write to %s, because this app runs as user %s and the folder is not theirs. "+
			"If it is a folder of your server, run there: sudo chown -R %s <the folder>. Or use a Docker volume instead", dir, me, me)
	}
	if err != nil {
		return err
	}
	return errors.Join(f.Close(), os.Remove(f.Name()))
}

func (s *Store) prepare(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return fmt.Errorf("the database is from a newer version of the app (%d, this one knows %d)", version, len(migrations))
	}
	if version > 1 && version < singlePersonVersion {
		if err := s.copyOthers(ctx); err != nil {
			return fmt.Errorf("copying the database before it becomes one person's: %w", err)
		}
	}
	for i, migration := range migrations[version:] {
		err := s.inTx(ctx, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, migration); err != nil {
				return err
			}
			if version+i+1 == savedVersion {
				if err := keepSaved(ctx, tx); err != nil {
					return err
				}
			}
			if version+i+1 == atlasVersion {
				if err := rekeyNames(ctx, tx); err != nil {
					return err
				}
			}
			if version+i+1 == collectionsVersion {
				if err := routesIntoCollections(ctx, tx); err != nil {
					return err
				}
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version+i+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %d: %w", version+i+1, err)
		}
	}
	return nil
}

// File is the name of the database file in the data folder.
const File = databaseFile

// Dir is the data folder the store was opened in.
func (s *Store) Dir() string { return s.dir }

// SchemaVersion is the version of the database this app makes: the number of its migrations.
func SchemaVersion() int { return len(migrations) }

// Snapshot writes a consistent copy of the database to path (VACUUM INTO), which must not exist. It reads a snapshot
// on a connection of its own, so the writer and the readers go on meanwhile.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", s.file+url.Values{"_pragma": {"busy_timeout(5000)", "temp_store(MEMORY)"}}.Encode())
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	_, err = db.ExecContext(ctx, "VACUUM INTO ?", path)
	return err
}

// ReaderConns is the size of the reader pool.
const ReaderConns = 4

// Close closes the database.
func (s *Store) Close() error { return errors.Join(s.rd.Close(), s.db.Close()) }

// Ping says whether the database answers.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func (s *Store) inTx(ctx context.Context, do func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done { // do panicked: the one connection that writes must not stay in this transaction
			_ = tx.Rollback()
		}
	}()
	err = do(tx)
	done = true
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// Setting reads one setting.
func (s *Store) Setting(ctx context.Context, name string) (value []byte, err error) {
	err = s.rd.QueryRowContext(ctx, "SELECT value FROM settings WHERE name = ?", name).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return value, err
}

// SetSetting writes one setting.
func (s *Store) SetSetting(ctx context.Context, name string, value []byte) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO settings VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET value = excluded.value", name, value)
	return err
}

// Key returns the random key stored under name, making it the first time.
func (s *Store) Key(_ context.Context, name string) ([]byte, error) {
	key, err := s.serverKeys.Get(name)
	if err != nil || key != "" {
		return []byte(key), err
	}
	if err := s.serverKeys.Set(name, Secret()); err != nil {
		return nil, err
	}
	key, err = s.serverKeys.Get(name)
	return []byte(key), err
}

// RenewKey replaces the random key stored under name with a new one, and returns it.
func (s *Store) RenewKey(_ context.Context, name string) ([]byte, error) {
	if err := s.serverKeys.Set(name, Secret()); err != nil {
		return nil, err
	}
	key, err := s.serverKeys.Get(name)
	return []byte(key), err
}

// DeleteSetting removes one setting.
func (s *Store) DeleteSetting(ctx context.Context, name string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM settings WHERE name = ?", name)
	return err
}
