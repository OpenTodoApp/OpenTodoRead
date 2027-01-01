## Why

Filing is work: what a person keeps or puts off piles up in no collection, and choosing one among many means reading the whole list each time.
pixari asked on 2027-01-01 for more in organising and managing articles. Read already knows what each text is about, so it can say where a thing
belongs, and the person only says yes.

## What Changes

- A page, Tidy up, with all that was kept or put off and never filed, in groups, each filed with one press and taken back with another.
- The collections where something belongs come first wherever one is chosen, and letters narrow the list.
- Many kept things are chosen at once, to be filed or taken out of the memory.
- Keys: `c` files, `z` takes back.
- The same on the API, MCP (`suggest_collections`, `change_articles`) and the CLI (`otr tidy`, `otr change`).

Out of scope: filing by itself, without a yes, which rules and the AI do where the person turned them on; collections filled by a saved search.

## Impact

- `internal/store/loose.go`, `internal/store/bulkkept.go`, `internal/server/loose.go`, `web/src/collections/TidyPage.tsx`, `web/src/memory/KeptBar.tsx`. No migration.
