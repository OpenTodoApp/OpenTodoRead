## Why

On a phone, whoever has read an article under Later goes back and still finds it there. The end of a text that fits the
screen is never reached by scrolling, and marking it read is the last row behind the three dots.

## What Changes

- Read, after Later, in the bar under an article on a phone: it marks it read and goes back. On what is read it shows so,
  and takes it back.
- "Mark read" comes right after Later behind the three dots, also on a computer.
- What was read leaves the list of Later on going back, not at the next load.

Out of scope: a fifth tool in a computer's bar, where `m` and the three dots do it.

## Impact

- `web/src/reader/ArticleView.tsx`, `web/src/Reader.tsx`, two words. The API, MCP and `otr` mark read already.
