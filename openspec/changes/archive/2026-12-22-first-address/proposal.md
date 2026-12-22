## Why

Who opens Read for the first time follows nothing, and saw an empty list beside an empty column, with a button that
opened a dialog. The maintainer chose proposal A of `Proposals/first-use` on 2026-12-22: the first gesture is to write a
site, so the page is that gesture.

## What Changes

- While a person follows nothing, the list to read and the article's column give their place to one question, a field
  for an address, and two more ways: an OPML file and the newsletters of the mailbox.
- An address written there opens the preview that adding a source already shows. Nothing is followed before a yes.

## Impact

`web/src` only: `reader/FirstSource.tsx`, `Reader.tsx`. No route, no migration, no dependency.
