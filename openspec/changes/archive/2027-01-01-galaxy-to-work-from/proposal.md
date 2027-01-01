## Why

The galaxy was a map to look at: what one found there was read, kept or filed elsewhere. pixari wants Read to be about organizing,
reading and managing articles, "roba tipo galassia", and found it beautiful as it was (2027-01-01).

## What Changes

- The stars are coloured and listed by theme, by collection or by source; what is in no collection is faint, and can be looked at.
- Up close, each star is joined to those most like it and opens into a card: title, source, picture.
- A line drawn around stars selects them, and the decisions for many articles are made there, with a way back. A theme becomes a
  collection in one move.
- A collection suggests the articles close to it that are not in it.
- An article on the map has its first words, its picture and every decision; the way from one to the next is drawn, and goes back.
- On a phone the sky has the whole page, under a sheet that a finger pulls up.
- An article, a collection and a source can be seen in the galaxy from where they are.
- Themes are named by the words closest to what they are about, so that a name from one title no longer speaks for all.
- The weeks of a theme are no longer drawn; the API still gives them.

## Impact

- `internal/galaxy/names.go`, `internal/server/galaxy.go` (two routes that read), `internal/store/galaxy.go`, `web/src/galaxy/`.
- MCP `article_themes` takes a collection, `otr galaxy` takes `-label`.
- No migration, no dependency, no request to anyone.
