# A good reader, before any AI

## Why

Stage 1 of PLAN.md: OpenTodo Read has to replace a person's current reader for a week before rules or AI matter.

## What Changes

- Accounts like OpenTodo's: the owner is made with the code in the server's log; the owner invites people with a link
  that works once for a week; everyone signs in with an email address and a password.
- Sources: the address of a site or a feed; the feed a page names is found. RSS 0.9x, 1.0 and 2.0, Atom and JSON Feed.
  OPML in and out. A source is fetched once for everyone who follows it.
- Fetching: politely (conditional requests, longer waits after failures), only public addresses unless the owner
  allows the local network, sanitised HTML, images through this server.
- Reading: everything, a folder or a source; unread, all or saved; mark read, save, mark all read; a list and an
  article side by side on a computer, one after the other on a phone; j, k, m, s and v on a keyboard.
- The public demo: a sandbox per visitor with a fixed list of public feeds.

Out of scope: rules, search, AI, CLI, MCP, offline reading, the native apps.

## Capabilities

### New Capabilities

- `accounts`: setup, invites, signing in and out, passwords, the demo's sandboxes.
- `sources`: adding, finding, fetching and removing sources; OPML.
- `reading`: listing, reading and marking items.

## Impact

New tables (users, sessions, invites, sources, subscriptions, items, item_states) in a new migration. New dependencies:
`golang.org/x/crypto` (argon2id), `golang.org/x/net` (HTML and charsets), `github.com/microcosm-cc/bluemonday`
(sanitiser). New variables, all optional: `OTR_SETUP_CODE`, `OTR_ALLOW_PRIVATE`.
