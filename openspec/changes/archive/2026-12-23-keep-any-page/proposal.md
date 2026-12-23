## Why

The memory holds only articles of the sources a person follows. A page found elsewhere, sent by a friend or shared from
the phone cannot be kept, though it may be exactly what is worth finding again (issue 123). A link shared to Read offers
to follow the site or to search, not to keep the page.

## What Changes

- Any web page is kept by its address: pasted in the memory, shared from the phone, or given to the API, the MCP server
  or `otr keep`. Its text, title, author, site and date are read from the page.
- It is a kept thing like the others: category, highlights, notes, search, questions, routes, export, offline copy. Its
  site does not become a source.
- A page kept already is given back. The page of an article of the person's sources is kept as that article.
- A page whose text cannot be read is kept as a title and a link, says so, and can be read again later.

Out of scope: pages behind a sign-in or made by a script, PDF files, sending these pages to OpenTodo (its link is made
of articles), and trying again by itself.

## Impact

- `POST /api/v1/memory` also takes `url` and `title`; a kept thing may have `linkOnly`, and has no `published` when its
  page gives no date. No new route. Migration 32 adds two indexes on addresses; nothing to do when updating.
- Outbound: one request to the address the person gives, through `internal/outbound`, as for an article's page. Closed on
  the demo. The threat model says so.
