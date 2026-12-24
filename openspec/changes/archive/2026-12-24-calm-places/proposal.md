## Why

The sidebar listed eight places and every source, watcher, topic and collection, most with a number: the picture of a full
mailbox, on every page. The maintainer chose "A · La soglia" (`Proposals/calm`, 2026-12-24), in which nothing is counted and
what is beyond the five is there to look around in.

## What Changes

- The sidebar has four places without counts, Today, Later, Memory and Explore, and what the person pinned. The phone's bar
  has Today, Memory and Explore.
- Explore: one article out of the ordinary, what is talked about, two from each folder, the collections and the watchers.
- A pin above a list keeps it in the sidebar. The API, MCP and `otr` have both (`otr explore`, `otr pins`).

Advances the reading stage of PLAN.md. A page to listen, the fifth place, and the memory's first page come after this.

## Impact

`internal/server/explore.go`, `web/src/reader/{ExplorePage,Sidebar,TabBar,ListHeader}.tsx`. The pins are one setting: no
migration. No new dependency.
