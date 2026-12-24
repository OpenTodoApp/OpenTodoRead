## Why

A person who wants "the podcasts under 20 minutes" or "what is unread and short" cannot ask for it: a search reads only words, and
a list made once cannot be come back to.

## What Changes

- A search takes filters: the kind, the state, the minutes and the days, written like `title:` and offered by a panel under the
  search, which writes them in the field.
- A watcher may be made of filters alone: it is a view, with nothing new to say.

Out of scope: OR between terms, a language of its own for queries, an order for each view, filters on collections.

## Impact

`internal/words/filter.go`, `internal/store/search.go`, `web/src/reader/SearchFilters.tsx`. No migration, no dependency, no new
route or tool: every search reads them.
