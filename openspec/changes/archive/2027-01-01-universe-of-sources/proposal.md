## Why

pixari wants Read to be about organizing, reading, managing articles and adding sources, "roba tipo galassia" (2027-01-01). With a
hundred sources nobody knows any more which of them say the same, which one is the only window on a subject, and where a new one
would help. By source, the galaxy only gave each source a colour, with more sources than colours.

## What Changes

- By source, the stars fly into their source: each is a small galaxy made of its articles, its arms in the colours of what it writes
  about, near the sources that write about the same. The sources that are alike are joined.
- Beside it: the pairs that carry the same news, the subjects and collections that only one or two sources write about, and the
  subjects of Read's own selections that none writes about.
- A source says what it is made of, which are most like it, and how much of it one reads elsewhere too; there it changes folder or
  room in the five, and is unfollowed. Drawing around sources does it for many.
- A subject missing opens its selection; one that leans on a source looks for more on the web, with the person's own key.

## Impact

- `internal/galaxy/worlds.go`, `internal/server/worlds.go` (one route that reads), `internal/store/galaxy.go`,
  `internal/starters` (words of each subject), `web/src/galaxy/`.
- MCP `source_map`, `otr galaxy -sources`.
- No migration, no dependency, no AI, no request to anyone.
