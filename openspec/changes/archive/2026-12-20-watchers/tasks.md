## 1. Server

- [x] 1.1 Migration 9 `watchers`; store: add, change, remove, list with new counts, mark seen, items
- [x] 1.2 Routes `/api/v1/watchers` (list, add, change, remove, seen) and `watcher=` on `/api/v1/items`
- [x] 1.3 Notifier: a pass every minute, one POST per watcher at most every 5 minutes, through `internal/outbound`
- [x] 1.4 MCP `list_watchers`, `watch`, `watcher_news`; `otr watch`
- [x] 1.5 Tests

## 2. Screens

- [x] 2.1 Proposals in `web/src/proposals/watchers.stories.tsx` for the maintainer to choose
- [x] 2.2 Build the screen the maintainer chooses
