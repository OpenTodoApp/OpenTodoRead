## Why

Episodes were lost among the articles, and the memory opened as a tree beside a list, with numbers: a place to file things and
not to come back to. The last part of "A · La soglia" (`Proposals/calm`, chosen by the maintainer on 2026-12-24).

## What Changes

- Listen, the fifth place: the episode to go on with, the new ones, today's articles read aloud, those half heard.
- The memory opens on a search, highlights given back and shelves; the list is behind them.
- `show=episodes` on the API and MCP, `otr listen -unread`; categories say what came last.

Advances the reading and memory stages of PLAN.md.

## Impact

`web/src/reader/ListenPage.tsx`, `web/src/memory/MemoryFront.tsx`, `internal/store`. No migration, no new dependency.
