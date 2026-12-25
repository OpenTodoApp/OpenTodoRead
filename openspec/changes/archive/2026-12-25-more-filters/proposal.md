# More filters

## Why

Some views a person opens often cannot be written (#233): their books, PDFs or videos, what is in one collection and still
unread, what they started and did not finish, all that comes from one site.

## What Changes

- `kind:` also knows `book`, `pdf` and `video`, and `is:` knows `started`; the panel under the search offers them.
- `collection:` asks for what is in a collection, by its whole name, and `site:` for what has its address on a site.
- Commas ask for any of a few values: `kind:book,pdf`.
- `kind:article` goes on finding books, PDFs and videos, so that the views kept until now find what they found.

## Out of scope

`OR` between terms and parentheses, these kinds in the rules, a filter on highlights.

## Impact

`internal/words/filter.go`, `internal/store/search.go`, `web/src/reader/filters.ts`. No migration, no dependency, no new route or tool.
