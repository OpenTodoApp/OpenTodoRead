# Sources in the settings

## Why

Read is a system to fetch and organise, not only to read (pixari, 2026-12-20). The server could rename, move, fetch
and unfollow a source, but no screen offered it, and a failing fetch was only a red dot.

## What Changes

- Settings › Sources lists every source: its folder, when it was last fetched or why it could not be, its unread count;
  fetch it now, or edit it (name, folder) and unfollow it from there, with a second click to be sure.
- OPML import and export stay below.

## Capabilities

### New Capabilities

- `sources`: managing the sources a person follows.

## Impact

`web/src/settings/Sources.tsx`; words in en and it. No API change.
