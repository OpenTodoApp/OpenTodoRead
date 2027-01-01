## Why

Who works through a list of unread articles had to go back to it after each one, above all on a phone, where there are no keys; and nothing
said how many were left (issue 322).

## What Changes

- An article has the next one of its list and the one before: two arrows with how many are left between them, and a swipe on a phone.
- Read, Later and Skip in an article open the next one. A switch goes back to the list instead, as before.
- A second switch, off at first, marks an article read on going to the next.
- With the counts in the sidebar on, Unread, Podcasts and what is pinned have theirs.

## Impact

- `web/src/Reader.tsx`, `web/src/reader/ArticleView.tsx`, `web/src/reader/Sidebar.tsx`, `internal/server/appearance.go`, MCP and `otr`.
- Left out: a count beside the library, which would be that of Unread again, and a count on Today, which ends by itself.
