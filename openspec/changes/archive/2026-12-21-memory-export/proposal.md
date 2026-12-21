## Why

The review of 2026-12-21 (`docs/review/2026-12-21-architecture-review.md`, H5) found no way to take the memory away,
against the project's own principle "full export, no lock-in" (`openspec/config.yaml`). OPML takes the sources; what a
person kept for years, with their highlights and notes, stayed locked in Read.

## What Changes

- `GET /api/v1/memory/export?format=json`: one JSON file, `{"format":"opentodoread-memory","version":1,...,"kept":[...]}`,
  every thing kept with its HTML, plain text, note, category, dates and every highlight with its note. Streamed, read in
  pages of 100, so years of memory are never in memory at once.
- `format=markdown`: a zip of one `.md` per thing in folders by category, with front matter (title, url, author,
  source, dates, category, id), the note, the highlights with their notes, and the text. Names keep only letters,
  digits and a few marks, so no entry can leave its folder.
- MCP `export_memory` (20 at a time with `next`), CLI `otr export [-markdown] [-o FILE]`; the skills say when.

Out of scope: importing an export back, and a button in the app (a screen change starts as a workbench proposal).

## Impact

- `internal/store/export.go`, `internal/server/export.go`, `internal/server/mcp.go`, `cmd/otr`, the skills. No migration.
