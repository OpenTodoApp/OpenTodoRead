## Why

Pressing Kept on an article opened the same article in the memory: the person lost their place and most of its actions, only
to reach its note and category.

## What Changes

- Kept opens a menu over the article (a sheet on a phone): note, category, routes, sharing, taking it out.
- An article read in the memory has "Open the article", which goes to its page in the reader.

Not here: one single page for an article in the reader and in the memory.

## Impact

- `web/src/reader/KeptMenu.tsx`, `ArticleView.tsx`, `Reader.tsx`, `web/src/memory/KeptView.tsx`, the guide. No new route: the
  API, MCP and `otr` do all of this already.
