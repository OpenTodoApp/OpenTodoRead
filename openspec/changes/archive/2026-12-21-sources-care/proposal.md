## Why

pixari found Sources "estremamente basic e limitato": people will follow about two hundred sources. He chose "D · Tutto
insieme": a sentence on the whole, the groups that need care, search and folders, a list that shows how each source
writes and how much of it is read, many changed at once, a card that explains one, and a dialog that shows a source
before following it. Everything on API, MCP and CLI.

## What Changes

- Each source carries its articles in each of the last 8 weeks and those opened, articles and opened in 30 days, when
  its newest came out, its weight in the five and its care group (broken, quiet, never, loved).
- `GET /api/v1/sources` adds a summary: how many sources and folders, the care groups, the last week (articles, opened,
  how many sources gave 80% of those opened).
- `POST /api/v1/sources/bulk`: one change to up to 500 sources (folder, how often, weight, unfollow).
- `POST /api/v1/sources/preview`: what an address would bring, without following it (feed, description, articles a day
  and minutes, latest articles, the folder it fits by vectors, the sites it cites).
- MCP `source_care`, `preview_source`, `change_sources`; CLI `otr sources [-care GROUP]`, `otr sources ID… -folder |
  -every | -weight | -unfollow`, `otr preview URL`.
- Settings › Sources becomes the care page; "Add a source" in the reader and in Settings shows the preview first;
  `/?source=ID` opens the reader on one source.

## Impact

- Server: `internal/server/care.go`, `internal/store/care.go`. No migration.
- App: `web/src/sources/`, `web/src/settings/Sources.tsx`.
