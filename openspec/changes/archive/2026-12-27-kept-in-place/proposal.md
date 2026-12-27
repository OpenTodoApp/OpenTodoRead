## Why

Pressing Kept on an article opened the same article in the memory: the person lost their place and most of its actions, only
to reach its note and category. A kept article had two pages: its own, and a poorer one in the memory.

## What Changes

- Kept opens a menu over the article (a sheet on a phone): note, category, its routes and adding one, its highlights,
  sharing, taking it out.
- Opened from the memory, a route, the galaxy or an answer, a kept article is its own page, over where it was opened from.
- The memory's page stays for what is no article (a web page, a book), and for an article that cannot be read now. Its
  list has the room to itself until such a page is open.

## Impact

- `web/src/reader/KeptMenu.tsx`, `ArticleView.tsx`, `Reader.tsx`, `web/src/memory/Memory.tsx`, the guide. No new route: the
  API, MCP and `otr` do all of this already.
