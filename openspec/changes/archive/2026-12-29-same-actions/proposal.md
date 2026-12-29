## Why

pixari, 2026-12-29: the controls of an entry (read, skip and the rest) must be more visible, and consistent for every entry. They
showed only under the pointer, and were four different things: icons on a row, dots on a card, a button with a menu in the library
and on the article's page, and other dots among the podcasts, each with its own order.

## What Changes

- One line of buttons on every row, card and episode, and on the article's own page: read, later, keep, skip, then the dots with the
  rest. Always in sight, always in that order; the one that says where the entry is is lit, and pressed again takes that back.
- A collection and the thumbs are in the sheet of the dots, which had them already.
- The button with the state and its menu, in the library and on the article's page, goes: the state is said in words.

## Impact

- `web/src/reader/EntryBar.tsx` (new), the rows and cards, `CardSheet`, `ArticleView`; the guide; no change to the server.
- A row on a phone is about 36 px taller.
