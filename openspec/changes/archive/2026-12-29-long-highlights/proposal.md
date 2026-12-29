## Why

Issue #288: a selection over two paragraphs, a line break, a caption, a list or a table is refused as "not words of the text". The
browser joins the end of one block to the start of the next, and the server's text has a space there, or the reverse. Of a selection
longer than the screen, the bar was above it, out of view.

## What Changes

- The words selected are read from the page as the server reads them, and both sides find them whatever the spaces between blocks.
- The bar stays in view.
- A highlight may be 16,000 bytes long, not 4,000.

## Impact

- `web/src/memory/marks.ts`, `Prose.tsx`, `internal/store/memory.go`. No route or stored data changes; highlights made before are found
  as they were.
