## Why

The contents of a long text are its headings, so a book that does not mark its chapters as headings has none, and one that
marks every section has too many. An EPUB carries its own list of chapters, which its reader made for this (issue #229).

## What Changes

- The list of an EPUB is read as the book is added: the one of EPUB 3 (`nav`), or else the older one (`ncx`).
- An entry is kept when it leads to a place in the book's text. The place gets an id that Read makes, as links in a file have;
  the names are plain text, with the limits the headings have.
- The contents show that list. With fewer than three entries of use they show the headings, as before.
- `GET /api/v1/items/{id}` gives a book's `chapters`.

Out of scope: books added before, which keep their headings, as their text has no such ids; the outline of a PDF; translated names.

## Impact

- `internal/document/chapters.go`, `internal/content/chapters.go`, `internal/store/chapters.go` (migration 55: a column beside the
  file), `web/src/reader/contents.ts`. The threat model has the list among what anyone can write.
