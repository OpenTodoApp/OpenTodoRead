## Why

"It is as if I lost articles now and then" (the maintainer, 2026-12-27). Opening an article marked it read, and what is read
left every list but Explore › Everything, where it is by the day it was published and never by the day it was read. What
was put off and then opened left Later without a trace, what is kept had a search of its own, and a pinned folder showed
only what is unread. The routes, a second way to order what is kept, are a feature the maintainer no longer likes.

Three ways out were drawn (`web/src/proposals/library.stories.tsx`): one library, Today going back by day, the last
touched always at hand. The maintainer chose the first, and that the routes go in any case.

## What Changes

- Opening an article no longer marks it read: it is started, until its end or until the person says so.
- Every article says where it is (never opened, to read, started, read, skipped), and can be moved from there.
- The library takes the place of Later and the memory: everything the person touched, by the day they touched it, with one
  search over all the articles, read and skipped ones too. The sidebar and the phone's bar have four places.
- What was opened is kept for good, as what was put off or kept.
- **BREAKING** The routes are gone from the app, the API, MCP, `otr` and the export. Each becomes a collection with its name and
  its order; what was written along it goes to the notes of its articles.

## Impact

- `internal/store` (migration 54: when an article was last touched, a place in a collection, the end of the routes),
  `internal/server` (`show` and `state` of `/api/v1/items`), MCP, `otr`, the skills.
- `web/src/library/`, the sidebar, the tab bar, the article's bar; `web/src/routes/` goes.
- The guide, its copy on the website after the release.
