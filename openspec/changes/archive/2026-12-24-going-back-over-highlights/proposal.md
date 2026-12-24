## Why

A highlight comes back only by chance: one a day, the same chance for one that no longer matters as for one a person wants to
remember. The maintainer agreed (2026-12-24) to do what Readwise's review does in Read's own way: no streaks, no counts, nothing
overdue.

## What Changes

- A sitting: up to five highlights, one at a time, each with when it should come back: soon, in a while, not again.
- A highlight can be asked before it is shown: some of its words hidden, or a question first.
- A sitting can be about one category.
- **BREAKING** for nobody: "Another one" on Today gives way to the sitting.

Out of scope: streaks, scores, reminders, an email digest. Advances the memory stage of PLAN.md.

## Impact

`internal/store/{store,memory,back}.go` (four columns on `marks`), `internal/server/{back,memory,mcp}.go`, `cmd/otr`,
`web/src/memory/`. No new dependency.
