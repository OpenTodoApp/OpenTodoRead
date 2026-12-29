## Why

Issue #289, and what was left of #146: to hear several episodes one has to start each by hand. A person wants to line up a walk or a commute
before leaving, episodes and articles together.

## What Changes

- A queue on the server, the same on every device, with a page of its own under the podcasts and in the player.
- Hearing goes on by itself to the next, or stops after the one that plays.
- Episodes that fit in some minutes; everything of a podcast, a collection or a search at once; a rule that adds at the end.
- The same on the API, MCP and `otr`.

## Impact

- Migration 57 (`queue`), `internal/store/queue.go`, `internal/server/queue.go`, `web/src/player/queue.ts`, `web/src/podcasts/QueuePage.tsx`.
- Left out: a rule that adds at the start, as it would put itself before what the person chose; a mode that reads the queue as text.
