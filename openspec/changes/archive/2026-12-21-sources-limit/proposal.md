## Why

Findings M7 and L4 of the architecture review: no limit on sources (an OPML file of 2 MB is about 20,000 feeds, each
then fetched on a schedule) and an import that kept private addresses the fetcher refuses later.

## What Changes

- At most 2,000 sources (`store.MaxSources`), checked when following and importing.
- An import checks each address as the fetcher will (`Client.Check`).

## Impact

`internal/store/sources.go`, `internal/server/sources.go`, threat model.
