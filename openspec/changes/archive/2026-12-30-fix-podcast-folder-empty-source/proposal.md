# A source with nothing yet does not hide the podcasts of its folder

## Why

A folder of podcasts opens the podcasts' place. One source in it that has no item yet (never fetched, failing, or an
empty feed) counted as not being a podcast, so the folder opened the list of articles, which leaves episodes out, and
said "All read" while episodes waited (issue #318).

## What Changes

- A source with no item says nothing about its folder: the folder opens the podcasts' place when every source that has
  items is a podcast.

Out of scope: folders that mix podcasts and articles, a count of episodes on folders, and how a source is known to be a
podcast (a podcast whose recent items are mostly not sound still counts as articles).

## Impact

- `web/src/Reader.tsx`. A test of the API keeps what the app relies on: a source with no item has no `last`.
- No new route, no change to the API and no stored data changes. Fixes the podcasts stage of PLAN.md.
