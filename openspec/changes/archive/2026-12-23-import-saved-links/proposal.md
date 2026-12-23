## Why

Pocket and Omnivore have closed. People who used them have a file with years of saved links, tags and highlights, and
nowhere to read them (issue 153). Read keeps any page by its address, but one at a time.

## What Changes

- The file Pocket or Omnivore gave is brought into the memory: titles, days, tags, highlights, and the texts Omnivore's
  has. Read says what is in it before anything is kept.
- Texts that are not in the file are read from their pages in the background, slowly, and the memory says how many are
  left.
- The same from the app, the API and `otr import`. An agent brings in links of any app with `import_links`.
- A link kept without its text that now leads to another address stays one thing when its text is read.

Out of scope: getting the file from either service, as both have closed; other apps' files in the app; whether a link was
read or archived, which the memory does not tell apart; copies of pages that are gone from web archives; taking a whole
import back. It serves the memory of PLAN.md.

## Impact

- New routes `GET` and `POST /api/v1/memory/import` and `POST /api/v1/memory/import/preview`; a kept thing may have
  `waiting`. Migration 40 adds a column and a table; nothing to do when updating.
- Outbound: one request to each saved page, through `internal/outbound` as for any kept page. Closed on the demo.
