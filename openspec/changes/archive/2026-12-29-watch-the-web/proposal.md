## Why

A watcher finds only what the followed sources write. Somebody who cares about a subject wants every new article on it,
also from sites they never heard of. The search engine they connected for new sites (PR 298) can find them.

## What Changes

- A watcher can look on the whole web too. Three times a day it asks the person's own engine for the pages of the last
  week; Read opens them, and those that are articles with its words come in, each under the name of its site.
- "Follow this subject on the whole web", under the sites found in Explore, and in a watcher's list with nothing in it.
- The same in the API, over MCP and in `otr watch`.

## Impact

- Migration 64: `watchers.web`, `lang`, `web_at`, `web_problem`, and `web_seen` (hashes of the addresses looked at).
- `internal/server/webwatch.go`, `internal/store/webwatch.go`, `internal/discover`; guide, threat model.
- Left out: a rhythm to choose, feeds of a news engine (Google News forbids it), an engine that comes with Read.
