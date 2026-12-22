## Why

The app was walked from an empty server as a new person would (2026-12-22): one small blog, then two more sources, no AI
key, on a computer and on a phone. Features that are complete looked broken or said things that were not true: the empty list
wrote at the bottom of the page, the five chosen from the first source did not change when others were followed, an
article of last year was "New", a source followed a minute ago was "never read", and once the five were read a phone had
no way to the sidebar.

## What Changes

- An empty list speaks at its top and offers adding a source or importing OPML; the keys are a small table, shown only
  beside a list with articles.
- Following a source chooses again what is still to read of today's five. Older articles say "From before", and dates of
  another year say it.
- The end of the five keeps its title and the way to the sidebar, and offers a source when there is nothing left.
- A preview says how much a source really writes; a wrong address is explained in the person's language.
- "Never read" waits a week. With five sources or fewer, the sources page has no search, folder filters or empty groups.
- Ordering the memory says what to do when nothing could be placed; a route with every kept article on it says how it goes on.
- The first page no longer says that an AI does the editing.

Out of scope, proposed apart: the names of the places in the sidebar and a first screen of its own.

## Impact

`internal/server` (today, care, sources), `internal/fetch`, `internal/store`, `web/src`. `reason` in `GET /api/v1/today`
can be `older`. No migration, no dependency.
