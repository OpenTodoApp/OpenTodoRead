# Collections on a phone

## Why

On a phone, putting an article in a new collection often saves nothing: the field has no button, only the keyboard's Enter
saves, and nothing says so. A collection the article is in is missing from the menu, so it looks as if it was not saved, and
cannot be taken off there. A name of 30 letters with accents is refused, since the limit counts bytes, and the page then says that
the server cannot be reached.

## What Changes

- The menu lists every collection, with a tick on those the article is in. A press puts it in or takes it out, and the menu stays
  open for another.
- A button adds the new collection, in the menu and at the end of an article.
- A name has 40 characters, whatever the letters, in the app, the API, rules, RSS apps and over MCP.
- A name already used, in other capitals, is the collection there is.
- What the server refuses is undone on the page, which says why.

## Out of scope

Joining collections that already differ only in capitals, the API and rules treating those as one, renaming, collections inside
others, and the names the AI makes, which stay within 40 bytes. It advances the ordering stage of PLAN.md. No new dependency,
route or stored data; no step when updating.
