# Bring in a whole Readwise Reader library

## Why

Reader gives a person their whole library in two files, a CSV and a zip. Read takes the CSV as a list of links, but nearly all
its rows are articles that only passed through the feeds, so the memory would fill with them, or the file would be refused as too large. What has no
web address (EPUBs, newsletters) is lost, and the texts of pages that are gone too (#240).

## What Changes

- The rows of the feeds are counted and left out.
- The CSV and the zip are chosen together, in any order: the texts, PDFs, EPUBs and newsletters come from the zip.
- What was still to read (new, later, shortlist) goes under Later with its tags as collections; what was archived, in the memory.
- The same thing is there once, by its address, its file or its ID in Reader. The same files again add only what is new, and
  change nothing the person did here.
- The zip alone says that the CSV is needed with it.
- `otr import` takes two files; the API takes them as `multipart/form-data`, and one file as before.

## Out of scope

- Reader's API, which would need a key and a third party to call.
- How far something was read, and the highlights: those come from Readwise's own CSV, as today.
- The feeds: Reader's OPML file is imported in the sources.

## Impact

- `internal/readlater` (the two files), `internal/server/imports.go` and `library.go`, `internal/store`, `otr import`, the import dialog.
- No migration, no dependency, no new route.
