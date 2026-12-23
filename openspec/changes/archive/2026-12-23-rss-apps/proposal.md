## Why

People have an RSS app they like, on a phone or a computer. Such apps cannot read from Read, while they can from FreshRSS,
Miniflux and others, through the Google Reader API (issue 121).

## What Changes

- Read answers the Google Reader API as FreshRSS does, at `/api/greader.php` and at the root: sources, folders,
  collections, articles, read and unread, star, labels, following and unfollowing.
- A star is **Keep**. What is put off counts as read until it comes back.
- An app signs in with a password made for it in Settings › Tokens (`app` on `POST /api/v1/tokens`). It opens this API and
  nothing else, and nothing else opens this API.

Not here: the Fever API, the sources' icons, OPML through this API, pages of other sites calling it (CORS).

## Impact

- `internal/server/apps.go`, `internal/store` (migration 34: a column), `internal/content` (images at their own
  addresses), Settings › Tokens, the guide's new page, README, SECURITY.md, the threat model. No new dependency.
