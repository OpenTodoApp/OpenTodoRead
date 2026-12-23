## Why

Everybody reads the same text size and line width, and lists always show the newest first (issue 131). Some people need
larger text, and the browser's zoom enlarges the whole app and is not in the phone apps. Others want to read a blog or a
series in the order it was written.

## What Changes

- Above an article, a small menu chooses the size of its text (four steps) and the width of its column (three). It shows
  at once, and each device remembers its own.
- A button at the top of a list turns it oldest first. A source and a folder remember it on the server.
- The same order on the API, MCP and `otr`. **Without asking for it, they still answer newest first.**
- "Mark all read" goes up to the newest article there was when the list was read, not the newest one loaded: from the
  oldest end, the first page would have left out most of them.

Out of scope: smaller text, typefaces, line height, an order for Today.

## Impact

- `order` in `GET /api/v1/items`, whose answer says `order` and `upTo`; `PUT /api/v1/items/order`.
- A migration: a column of `subscriptions` and a table of folders. No dependency.
