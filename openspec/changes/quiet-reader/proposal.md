# The quiet reader

## Why

pixari found the reader "bella ma non meravigliosa" and chose, among three proposals drawn in the workbench
(`Proposals/Reader look`), C · Quiete: two columns as in Notes, the article on a quiet page in large type.

## What Changes

- The list and the article are the only columns. Sources, folders, labels, adding a source and the settings move
  behind a menu button, in a panel that slides in from the left.
- Above the list: what is shown and how much is unread, the search (which also asks the AI), and a row of pills: to
  read, all, saved, then what is talked about.
- The list shows each article as a card: a dot while unread, the title, then the source, the time and the start of
  the text. The open one is raised.
- The article: a few icon actions at the top (summary, read, save, original), the title large in a serif, what it is
  about and its labels on one line, then the text in a larger serif. Similar articles end the page.
- On a phone the list fills the screen and an article replaces it, with a back arrow.
- The reader is split into components with stories (`Reader/Quiete`), checked like every story for accessibility
  and against visual baselines.

## Capabilities

### New Capabilities

- `reader-look`: how the reader is laid out.

## Impact

`web/src/Reader.tsx` keeps the state; `web/src/reader/` holds the pieces. No API change, no new dependency.
