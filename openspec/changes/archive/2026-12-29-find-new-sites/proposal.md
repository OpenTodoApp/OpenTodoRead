## Why

Explore only looked at what a person already follows, so it could not answer the question it is opened with: what else is
there? Finding a new site meant leaving Read for a search engine, opening ten pages and guessing which are still alive.

## What Changes

- Explore opens with one line: write a subject, and Read searches the web for sites that write about it. It reads the
  pages that recommend sites, opens the sites, and shows only those that can be followed and still write, as they come:
  what each is about, how much it writes and who recommends it. One press follows, another never proposes it again.
- The same line works where an address is asked: on the first screen and in Add a source.
- The web is searched with an engine the person chooses and pays, or runs, themselves: Tavily, Brave, Exa or their own
  SearXNG. It is asked for at the first search, and is in Settings › Search. Until then nothing is searched.
- The same over the API, MCP (`find_sources`, `refuse_site`) and `otr find`.

## Impact

- `internal/discover` (new), `internal/server/discover.go`, `web/src/discover/`, the secrets file `web.json`, the
  settings `web_search` and `refused_sites`, threat model, guide. No migration, no new dependency.
- Out of scope: a key of the project's, proposals that nobody asked for, and searching for articles rather than sites.
