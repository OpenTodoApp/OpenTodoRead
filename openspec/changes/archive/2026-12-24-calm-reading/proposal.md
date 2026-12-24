## Why

A person opens Read to read, find again, listen and discover, and to enjoy it. Today was arranged as a mail program: a
list with counts, its widest column spent explaining the choice, and the article in a third of the window. What was left
halfway, or highlighted months ago, never came back unless it was looked for. The maintainer asked for a drastically
better experience that does not overwhelm, and chose "A · La soglia" (`Proposals/calm`, 2026-12-24).

## What Changes

- Today is a page that begins and ends: one article large, the others small, one highlight given back, and "That's all
  for today." No counts and no progress. Why these five is told to who asks.
- What was left halfway is one line at its top. The API, MCP and `otr` say it too, and the highlights of the day.
- An article has the whole window, with few tools that leave while one reads on; a person's note lies beside its words;
  the end offers one article more.
- The list and the article side by side stay, for who asks for them (`]`), except from Today.

Advances the reading stage of PLAN.md. Out of scope, in the changes after this: the sidebar's five places, a page to
listen, the memory's first page and Explore. No stored data changes.

## Impact

`web/src/reader/{TodayPage,Piece,WhyThese,ArticleView}.tsx`, `web/src/memory/{Prose.tsx,marks.ts}`,
`internal/server/back.go`, `internal/store/back.go`. No new dependency.
