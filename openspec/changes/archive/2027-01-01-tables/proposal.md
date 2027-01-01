## Why

Read helps a person find, keep and file what they read, and stops where the thinking begins: to compare nine articles on heat
pumps and decide, they open another program and copy addresses into it. pixari asked for a second round of bold work on
organising, reading and "things like the galaxy" (2027-01-01), and Routes showed what not to do: an order of steps, with a thought
asked at each. A table asks nothing. It is a surface to lay things on.

## What Changes

- **A table**: a free space where a person lays out articles, highlights, notes and headings, moves them and links them.
- It fills from where things are: a collection, an article, a highlight, several articles selected at once, and from what the
  person has that is close in meaning to what is already on it.
- It can be put in order, by subject or by the links drawn, and that can be undone like everything else.
- **A text of their own** beside it, which cites the cards; its sources are numbered and go with it, copied or as Markdown.
- On a phone the table is first a list of its groups, then the same space, then the text.
- The same on the API, as `otr table` and over MCP.

Out of scope: an AI that writes the text, sharing a table, cards of other sizes, pictures on their own, tables without the server.

## Impact

- PLAN.md: the memory one can think with. New: `internal/tabletop`, `internal/store/tables.go`, `internal/server/tables.go`,
  `web/src/tables/`. Three tables in the database, added; no step when updating.
- An article on a table is kept in the database as one that was opened is, also when its source is not followed any more.
- No new dependency, no outbound request, no model call.
