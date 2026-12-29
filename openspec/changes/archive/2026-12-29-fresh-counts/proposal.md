## Why

Issue #284: with the folders and counts in the sidebar, a list opened after new articles arrived shows them, while the count beside it stays
old for up to a minute, or for ever when another part of the sidebar cannot be read.

## What Changes

- The counts are read again with a list the person opens and when the app comes back in view.
- Each part of the sidebar is shown when it is read; one that fails leaves the others alone.

## Impact

- `web/src/reader/useFollowed.ts`, `Reader.tsx`. Opening a list asks for the sources again, at most every five seconds.
