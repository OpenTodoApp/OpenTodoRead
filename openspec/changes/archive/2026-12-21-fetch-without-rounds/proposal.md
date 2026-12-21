## Why

The fetcher took sources in rounds of 16 and waited for the slowest of each round: one slow feed held 15 others, and a
server could not fetch more than 32 sources a minute (finding S2 of the architecture review, measured by the scale
test: 200 unchanged feeds took 15 s because 10 of them answered in 1.5 s).

## What Changes

- Workers take the next due source as soon as one is free; a source is claimed when it is handed out, so it is never
  queued or fetched twice.
- The scale test measures the fetcher as it runs, and the fetch loop has a test (finding L7).

## Impact

`internal/fetch` (Run), `internal/server/scale_test.go`, `docs/observability.md`.
