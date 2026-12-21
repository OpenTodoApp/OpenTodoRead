## Why

The review of 2026-12-21 (`docs/review/2026-12-21-architecture-review.md`, H1 and H2) found that Read deletes what a
person chose. The background sweep removes a source no one follows within ten minutes, with every article of it, so
"Unfollowing keeps what was saved" held only in the tests. And a busy source keeps its newest 500 articles, protecting
only the saved ones: an article put in a collection, put off until the weekend or chosen among today's five could be
gone before the person came back to it. Read promises a memory; it must not lose what a person picked.

## What Changes

- One rule for what a person chose: saved, put in a collection by the person (not by a rule), put off until later and
  not read yet, among today's five, or sent to OpenTodo and not done there yet.
- A busy source drops its oldest articles beyond 500 except those chosen.
- A source no one follows loses its other articles at the next sweep; it stays, never fetched, while it holds a chosen
  article, and goes when none is left.
- What a person may see does not change: what they follow and what they saved.

Out of scope: backups and exporting the memory (H4, H5), which are changes of their own. Stage: hardening before the
public launch; no stage of PLAN.md.

## Impact

- `internal/store/items.go`, `internal/store/users.go`, `internal/store/sources.go`. No migration, no route.
