## Why

The year-long scale plan (200 sources, 74,000 stored articles) showed stories that grew article by article into whole
topics of the year: one story held 2,204 articles. Each list row counts the sources of its story, so the first page of
unread took 60 ms in SQLite alone and your five 0.25 s.

## What Changes

- A story spans at most 72 hours: an article does not join a story when that would put its articles more than 72 hours
  apart; it may start a story with a later article instead.
- Migration 22 breaks up the stories that already span more; the articles of the last days find a story again at the
  vectorizer's next pass.

## Impact

- `internal/store/stories.go` (`StorySpan`, `JoinStory`), migration 22 in `internal/store/store.go`.
