## Why

Some sites give no text to a server: their pages are made by a script, or ask for a click first (issue 356). People who run a service that reads
such pages have no way to use it with Read.

## What Changes

- For each source a person can give the address of a service of their own, with `{url}` where the article's goes. It is asked before the
  article's page, whose text still is the one taken when the service does not give it.
- The address is on the app, the API, the MCP server and the CLI, and tried before it is kept.

## Impact

- `internal/server/pages.go`, `internal/store/pages.go` (migration 74, one column), the sources page, `otr sources`, `change_sources`.
- Outbound requests now also go to that address, for that source only: the threat model says so.
- Left out: services built in, such as archives; several steps in a row; a browser that opens articles by itself; keys or sign-ins for the
  service other than what its address holds. The maintainer chose this scope.
