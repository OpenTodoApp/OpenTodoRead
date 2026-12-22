## Why

Someone new to Read finds three ways to put an article aside, Later, Save and Keep, and two places, Saved and Memory,
that seem the same. The list to read is called Unread in the sidebar and Today on a phone. The maintainer chose on
2026-12-22 (`Proposals/first-use`, "Oggi, e Salvati dentro Memoria"): one name, and one place for what stays.

## What Changes

- The sidebar has three groups: Today, Later, Everything; Memory, Routes; Sources, Statistics. Today counts the five
  still to decide, Everything all that is unread.
- **BREAKING** The star and Saved are gone. What was saved moves into the memory at the update (migration 27), with the
  day it was saved. The key `s` keeps.
- **BREAKING** `saved` leaves the API: `PATCH /api/v1/items/{id}` and `show=saved` answer where to go, and articles say
  `kept`. The MCP tool `save_articles` and `otr save` go; `keep_articles` and `otr keep` do it.
- Rules keep in the memory where they saved. The action is `keep`; `save` is still understood.
- The memory lists by the day something was kept.

## Impact

`internal/store` (migration 27, `saved.go`), `internal/server`, `cmd/otr`, `web/src`, both skills, the guide. An older
version cannot open the database after the update, as after any migration.
