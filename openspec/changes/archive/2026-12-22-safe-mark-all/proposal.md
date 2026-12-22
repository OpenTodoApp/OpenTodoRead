## Why

The maintainer found two traps on the page of the five (2026-12-22). "Mark all read" marked every unread article, not
only the five, with no warning. "Five more" sometimes did nothing: the unread count included the articles put off, which
the list leaves out, so the button was offered with nothing behind it; and articles that arrived after the list was read
were counted but never looked for.

## What Changes

- "Mark all read" asks first, in every list that has it, and says how many articles and where.
- A source's unread count leaves out what is put off, in the app, the API, MCP and the CLI: the same condition as the list.
- "Five more" also looks for what arrived since; when nothing is left the page says so, without the button.

## Impact

- `internal/store` (one condition for the list, the count and mark all), `web/src/Reader.tsx`, `web/src/reader/`. No
  migration, no new route, no dependency.
