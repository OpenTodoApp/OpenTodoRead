## Why

Adding a page or a file was possible only from the library's plus, and its window asked for an address: nobody could tell that it takes a PDF, or
several files (issue 325).

## What Changes

- A plus at the top of the sidebar, and so of the phone's drawer: follow a site or a podcast, save a page or a text, upload files or pictures, paste.
- The window that saves has a place to drop files, a button to choose several, and says which kinds it reads.

## Impact

- `web/src/reader/AddMenu.tsx`, `Sidebar.tsx`, `SavePage.tsx`, `pasted.ts`. Nothing changes on the server: the API, MCP and `otr` add all of these already.
- The phone's bar stays as it is.
