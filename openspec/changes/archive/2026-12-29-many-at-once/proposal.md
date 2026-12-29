## Why

pixari, 2026-12-29: they want to choose several articles, by hand or by saying "all those of this source", and decide on them
together. Today every decision is on one article, and only "mark all read" reaches many, without a way back.

## What Changes

- A list, and each part of the library, can be chosen from: some rows one by one or a run of them, everything in the list, or
  everything one source has in it, also what is not on the screen yet.
- What is chosen is decided on together with the decisions every article has: read, later, keep, skip, and a collection.
- One Undo gives all of them back exactly as they were.
- The API, MCP and `otr` do the same, by ids or by a list.

Out of scope: Today, Explore and the podcasts' own pages (the page of a podcast marks all its episodes heard); kept things in the
memory; changing the text or the title of articles. Stage of PLAN.md: triage.

## Impact

- `GET /api/v1/items/ids`, `POST /api/v1/items/bulk`, `POST /api/v1/items/bulk/undo` (`internal/server/bulk.go`,
  `internal/store/bulk.go`); the tool `change_articles`; `otr change`.
- `web/src/reader/useSelection.ts`, `SelectionBar.tsx`, the rows and the cards.
- No stored data changes: the last change waits in the server's memory to be taken back, until the next one or a restart.
