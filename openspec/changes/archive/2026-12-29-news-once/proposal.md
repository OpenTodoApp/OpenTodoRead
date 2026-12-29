## Why

When several sources carry the same news, a list has it as many times as there are sources, and the only sign is a word on
each row. The maintainer asked for one row (2026-12-29; also issue #170). The stories that exist miss most of the pairs and
join some that are only on one subject: on 915 articles of 29 real newspapers, three of the 19 pairs found were wrong.

## What Changes

- Two articles are on the same news by their titles as much as by their texts, and an article joins a story only when it is
  on the news of at least half of it. The stories there are made again.
- A list has one row for each piece of news, with the others as its versions, opened from it.
- What the person did with one version counts for its news: the others are not among the unread, nor counted.
- A switch, on by default, gives every article its own row back.

## Impact

- `internal/embed/titles.go`, `internal/server/vectors.go`, `internal/store/versions.go`, migration 62 (forgets the stories,
  which are made again); `versions` in the lists of the API, MCP and `otr`; `newsOnce` in the appearance.
- Nothing is written for the versions left out: it is worked out from what the person did, so it can be undone.
- Left out: other RSS apps, the copy for reading offline and the edition stay as they are.
