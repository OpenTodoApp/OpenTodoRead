## Context

The memory already counts its changes (`memory.changed`, migration 53), so a copy elsewhere can take only what is new, in order.

## Decisions

- **One queue per service.** A service has a cursor on that count. A pass takes the next changed thing, sends it, and moves the cursor
  past it: a stop loses nothing. A thing the service refuses is noted and skipped, so one bad article never holds the others.
- **Every two minutes, not at once.** A person highlights several times in a row; waiting makes one write of many. "Send now" is there.
- **Never over the person's words.** After each write Read keeps the hash of what is there (Notion's own Markdown of the page, or the
  file). Before the next write it looks again: the same means nobody touched it, and it is rewritten; different means the person did,
  and only new highlights are added at the end. What they deleted there is not made again. This is `otr export -into`'s rule.
- **Notion through Markdown** (`Notion-Version: 2026-12-01`, `markdown` on pages) in a database Read makes where the person says:
  title, address, link to Read, author, source, category, two dates, number of highlights. Columns are written by id and only
  while they are there, so renaming or removing one breaks nothing.
- **No duplicates after a lost answer.** A thing is noted as being sent before it is; if the answer is lost, the next pass looks for its
  link to Read in the database before making a page.
- **Limits.** Three requests a second at most, as Notion allows; a 429 or 529 ends the pass until the next. A text longer than
  300 KB is cut at a paragraph; if a text is refused, its highlights go without it.
- **The address of one's own** gets the JSON of the thing, signed as watcher hooks are, with the same key.

## Risks

- Tried against a server that answers as Notion's documentation says, not against Notion itself, until a person connects one.

## The screen

Its one action is connecting a service. Three rows, each with its state and one button; a connected one opens to its choices. At
390 px the controls go under their labels, as in every section of the settings.
