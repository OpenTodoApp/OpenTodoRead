# Lists as cards

## Why

In 0.7.0 every list — a folder, a source, a collection, a watcher, unread, everything, later — is a column of compact rows (a source, the minutes, the reason and the title). Only Today and Explore show the picture cards. The owner of a Read asked why opening a folder gives a list where Today gives cards.

## What Changes

- **A view toggle in the list header**: a grid button with `aria-pressed` turns the list into cards, and back into rows. Lists start as rows, as before.
- **Cards mode** shows the same articles as a grid of cards (one column on a phone, or beside an open article), with the article's picture when it has one and its date.
- **Nothing a row can do is lost**: opening the article, opening beside the list, the keyboard's `j`, `k`, `Enter`, `d`, `x`, the pause after the five and the rest cards, **More**, empty lists, the reasons and actions in the card's sheet (Later, collections, skip, thumbs), swipe, read and unread, and the mark of the article open.
- The choice is kept on the device, as the text's size and the columns are.
- Today and Explore are unchanged.

## Out of scope

The size of the cards, a per-list choice, the order of the cards, and the list on the phone as a grid (it stays one column, as Explore's). It advances the reader's look in PLAN.md (stage 3). No dependency, no route, no stored data, no step when updating.
