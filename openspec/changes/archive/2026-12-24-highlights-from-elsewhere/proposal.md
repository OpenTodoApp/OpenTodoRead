## Why

People who underline in books have years of highlights on a Kindle or in Readwise, and no way to bring them. Without them the
memory starts empty, and what comes back from it is thin. The maintainer asked for what Readwise does in Read's own way
(2026-12-24), and agreed to start here.

## What Changes

- The file a Kindle keeps (`My Clippings.txt`) and the CSV files of Readwise come in where those of Pocket do.
- What has no address, such as a book, is one kept thing whose text is its highlights.
- An agent brings in highlights it was given, such as from the photo of a page.

Out of scope: Apple Books and Kobo, whose files are databases; Readwise's API, which would need its token. Advances the memory
stage of PLAN.md.

## Impact

`internal/readlater/highlights.go`, `internal/store/books.go`, `internal/server/imports.go`, `web/src/memory/`. No migration and
no new dependency.
