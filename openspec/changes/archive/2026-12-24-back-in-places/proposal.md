## Why

Back, in the browser or on a phone, left the memory from any of its lists, and left Explore from any list opened there:
the memory had no address, and a list took the place of the page it was opened from.

## What Changes

- The memory has an address, `/memory`, with the category, the kept thing or the subject shown, so Back goes one step at
  a time and a reload stays there.
- A list opened from Explore or another page is a step after it. Back from a page gives the list that was before it.
- Back to an article left for something else opens it again.

Out of scope: an address for each list of articles.

## Impact

`web/src/reader/route.ts`, `Reader.tsx`, `memory/Memory.tsx`; the server gives the app at `/memory`. Nothing changes on the
API, MCP or `otr`.
