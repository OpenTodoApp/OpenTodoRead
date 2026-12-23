## Why

Some sites refuse the addresses of rented servers, or of a whole country. A person who runs Read cannot open some of their
feeds without a proxy (issue 113), while the others work. Read ignored every proxy, because a proxy hides the address
actually reached.

## What Changes

- `OTR_PROXY`, optional: an HTTP, HTTPS or SOCKS5 proxy, with a name and password if needed.
- Each source is read directly or through it (`proxy` on `POST /api/v1/sources/bulk`, `change_sources`, `otr sources
  -proxy`, **Connection** in the app). A new source that does not answer directly is tried through it by itself.
- What the owner connected (the AI, the mailbox, OpenTodo, watchers' addresses) never uses it.
- Read resolves each name before asking the proxy and refuses private addresses, so the protection of the server's
  network stays.

Not here: several proxies, a service that opens pages in a browser, bridges that make feeds.

## Impact

- `internal/outbound`, `internal/fetch`, `internal/store` (migration 29: a column), `internal/server`, `cmd`, the sources
  page, README, install guide, the guide, SECURITY.md, the threat model. No new dependency. Without the variable nothing
  changes.
