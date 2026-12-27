## Why

Episodes end in the heap of the articles: in Today, in the lists, among what is unread. They are heard at another moment
and in another way, and a list of titles hides what a podcast is known by, its cover. "Listen" gathers them, but as one
more list, and mixes in the articles read aloud.

## What Changes

- Podcasts have a place of their own, at `/podcasts`, where Listen was: the episode to go on with on the colours of its
  cover, the podcasts followed, what is new by the day, what was put off, and a search of its own.
- Each podcast has a page: its cover, what it says of itself, all its episodes.
- An episode opens on its cover, with its player at hand while what is said is read.
- Episodes leave Today and every list of articles, their counts and "mark all read". They stay where a name finds them or
  the person put them, and in the other RSS apps.
- Covers come from the feed, through the person's server, small.
- **BREAKING** for scripts: lists over many sources give articles only; `show=episodes`, `show=listening`,
  `kind:podcast` or a source give the episodes.

The look is "In copertina", proposal A of Proposals/podcasts, chosen by the maintainer on 2026-12-27.

Out of scope: a queue, finding podcasts by name in a directory.

## Impact

- `internal/store` (migration 55, `Query.apart`), `internal/feed`, `internal/fetch`, `internal/server/covers.go`,
  `web/src/podcasts/`, the player, the sidebar, the library's search, the guide.
- The threat model: pictures made smaller on the server.
