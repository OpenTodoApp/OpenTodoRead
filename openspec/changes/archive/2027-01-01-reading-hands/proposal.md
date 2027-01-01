## Why

Reading a long text with the keyboard stopped at highlighting, which needed a mouse. Its contents were behind a button also where the page had
an empty margin. Going on to the next article was a press on a card and a wait. The minutes of an article were counted on its markup:
a page of Wikipedia said 206 for what takes 72.

## What Changes

- In the margin of an article alone in a wide window: its contents, the chapter being read, the minutes left.
- Keys to go from paragraph to paragraph, to highlight one and to write a note on it.
- Past the end of an article, by pulling or with the key that reads on, the next one, read ahead.
- The way back after a chapter was gone to.
- The minutes come from the words a person reads.

## Impact

- `web/src/reader/Outline.tsx`, `PullOn.tsx`, `pull.ts`, `web/src/memory/useHand.ts`, `web/src/keys/`; `internal/store/reading.go`. Highlights are made as
  before, so the API, MCP and the command line have them already. No new route.
