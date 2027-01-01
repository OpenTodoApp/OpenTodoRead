## Why

Only the page of one podcast could mark its episodes heard. Who follows thirty had to do it thirty times (issue 324).

## What Changes

- The menu at the top of the podcasts marks heard every new episode, or those of one folder.
- A folder with articles and podcasts has it in its menu, beside marking the articles read.
- `POST /api/v1/items/read` takes `episodes`. Agents and `otr` already could, with a change to many articles.

## Impact

- `internal/store/items.go`, `internal/server/items.go`, `web/src/reader/MarkAllDialog.tsx`, `PodcastsPage.tsx`, `ListHeader.tsx`.
