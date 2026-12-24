## Why

pixari (2026-12-24): "a section that shows a fantastic graph with clusters of meaning of all the articles, like a galaxy, to
move in and zoom", then "build everything I pointed out and merge it". Read already knows how much articles say the same
(the vectors of search by meaning), but shows it only one article at a time. A person with two hundred sources cannot see what
they follow, find again what they kept by its neighbourhood, or let go of a whole subject at once.

## What Changes

- A page, Galaxy, beside Memory and Routes: every article is a star near those that say much the same; the groups are themes
  named by the words their articles share. Zooming, searching by meaning, looking at only what is unread or kept, going from an
  article to its closest, and marking a theme read with undo.
- It differs from the pages near it: the Statistics' field shows how much and when, without meaning; a route is a path the
  person draws through a few kept articles; the galaxy draws itself, from everything.
- The map is drawn only when someone looks at it, in pure Go, from the vectors there are; no AI, no dependency.
- The vectors of Hacker News articles no longer hold the lines its feed writes under each of them.

Out of scope: names written by an AI, a time-lapse, choosing stars with a lasso.

## Impact

- `internal/galaxy` (new), `internal/server/galaxy.go`, `internal/store/galaxy.go`, `web/src/galaxy`, one migration.
