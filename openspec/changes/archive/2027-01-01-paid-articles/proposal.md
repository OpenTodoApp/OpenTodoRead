## Why

Many newspapers mix free articles with some for subscribers only, and a feed does not tell them apart: one opens an article and finds a
wall. emdotdub asked for Read to recognise them, so that a rule can mark them as read for who does not subscribe
(https://github.com/OpenTodoApp/OpenTodo/discussions/4311). Nothing in Read knew of it.

Sites with a paywall declare it on each page for search engines: `isAccessibleForFree` of schema.org, or `article:content_tier`. Of 36
sites tried on 2027-01-01, 19 declare it on their articles (la Repubblica, La Stampa, Le Figaro, El País, Welt, heise, two newsletters on Substack), 5 say nothing,
10 opened no article to the machine that tried (New York Times, Financial Times, Bloomberg), and 2 gave it no feed.

## What Changes

- Read notes what an article's page declares whenever it reads that page, and shows a small lock on an article that is paid.
- A rule has one more condition, **Paywall**: it is, or it is not. For such a rule Read looks at the page of each article that meets its
  other conditions. The preview looks at the newest ten when asked.
- A source whose pages never say anything is left alone, but for one page a week.
- The same on the API, MCP and `otr`.

Out of scope: getting around a paywall, guessing one from a button or from a short text, and telling whether the person subscribes.
It advances the ordering by rules of PLAN.md.

## Impact

- `internal/content/access.go`, `internal/store/access.go` (migration 75: two columns of `item_pages`), `internal/server/access.go`.
- More requests to the sites a rule names, only when a person makes such a rule: one page for each article, with a pause between two of a site.
- No dependency, no AI, no new route, no new variable.
