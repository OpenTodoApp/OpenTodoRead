## Why

Read knows a great deal of how a person reads, and shows almost none of it. The maintainer asked for a page of
statistics and insights with all the data there is. Articles are deleted as sources publish, so what was read of them
has to be counted apart to be told a year later.

## What Changes

- What happens is counted by the hour in a table of its own: articles arrived and opened, the five, searches, questions,
  agents' tools, tokens, fetches, the size of the database. Numbers only, on the person's server.
- A page at `/statistics`, "Il campo" (proposal A of `Proposals/stats`, chosen on 2026-12-21): every article a dot, what
  Read noticed, and a chapter per subject, over 7, 30 or 365 days or all of it.
- `GET /api/v1/stats`, `PUT /api/v1/stats/prices`; MCP `reading_stats`, `set_ai_prices`; `otr stats`.
- On the demo each visitor gets an example of two months of reading, and the page says so.

Out of scope: comparing people, goals and streaks; looking prices up; an AI that writes the insights. Stage: after the
memory, before the public launch.

## Impact

- `internal/store/activity.go` with migration 21; `internal/server/stats.go`; `cmd/otr/stats.go`; `web/src/stats`. The
  standard library's time zones go into the binary (about 450 KB). No new dependency.
