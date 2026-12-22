## Why

A copied summary says nothing of where it comes from. The maintainer asked for a better toolbar under it, with the link
to the original article and the one to the article in Read as choices (2026-12-22).

## What Changes

- Two toggles beside Copy and Copy Markdown add the original link and the OpenTodo Read link to either copy. Off until
  chosen, remembered on the device.
- The toolbar stands apart from the summary under a hairline.

## Impact

- `web/src/reader/Summary.tsx`, `summaryCopy.ts`. No route and no dependency: the API and `otr` already give an
  article's address.
