## Why

pixari, 2026-12-31: "Secondo te è facile ritrovare articoli, navigare tra molti, organizzarli?" (is it easy to find articles again, to
move among many, to organise them?), and then: try it for real, and build what the trial shows. The trial, with 18,951 articles of 34 sources
over 14 months, showed that the library's search already looks through everything, but that every other list had a smaller search of its
own; that a computer's screen held seven to nine articles; that nothing but "Further back", a page at a time, led to an article of March; and
that a source could be asked for only by writing `source:`.

## What Changes

- One search. A list leads to the search of the library, which begins with the source, the folder or the collection the list is of. The
  lists have no search of their own.
- The library is narrowed by source or folder, by collection and by date, also while searching. Its address holds the filters.
- Every list by date can go to a month: those it has something of are offered.
- A list can show one line for each article, on a computer; the library does so at first.
- `GET /api/v1/items/months`, and `month` on `GET /api/v1/items`, with their MCP and `otr` ways.

## Impact

- `LibraryPage`, `useLibrary`, `ListHeader`, `Reader`; new `Narrow`, `CompactRow`, `useLook`. No migration, and no place of the phone moves
  or changes its name.
