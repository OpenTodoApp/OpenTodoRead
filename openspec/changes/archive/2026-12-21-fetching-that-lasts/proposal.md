## Why

The review of 2026-12-21 (`docs/review/2026-12-21-architecture-review.md`, H3, M1 to M4, L2, L3) found behaviours every
mature feed reader has and Read lacked: a feed that moved for good was redirected on every fetch and died with its old
domain; a feed that said "gone" (410) was retried every day for ever; a server asking to wait (`Retry-After`) was not
heard; sources added together stayed in lockstep; a fetch stopped by a restart counted as a failure; "Refresh" and the
background could fetch one source twice at once. And a JSON Feed with numeric ids lost articles: ids 10 and 100 were
read as 1, so each new article replaced the first.

## What Changes

- A permanent redirect (301 or 308 at every step) moves the source to its new address, unless another source has it.
- 410 waits a day before the next try and says the feed is gone; 429 and 503 wait at least what `Retry-After` asks
  (seconds or a date), up to a day.
- Each wait gets up to a tenth more, at random.
- A fetch stopped before it ends records nothing; one source is fetched once at a time.
- JSON Feed numeric ids are kept as written.
- The outbound client also refuses Teredo (`2001::/32`) and IPv4-compatible (`::/96`) addresses.

Out of scope: a limit on sources per person (M7). Stage: hardening before the public launch.

## Impact

- `internal/fetch`, `internal/outbound`, `internal/feed`, `internal/store/sources.go` (`Fetched` takes a new address).
  No migration, no route.
