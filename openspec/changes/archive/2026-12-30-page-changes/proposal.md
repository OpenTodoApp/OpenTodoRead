## Why

Read follows what is published. A person also waits for a page to change without publishing anything: a price, a "Sold out", the terms
of a service, a call for applications. Inoreader sells this; Read can do it on the person's own server.

## What Changes

- "Tell me when this page changes" in the dialog that adds a source: the price, the whole page, or the piece with some words.
- Each change is an article, with the old and the new words, that can notify as those of any source.
- The same in the API, over MCP, in `otr` and in OPML.

## Impact

- Migration 67: `sources.watch`, and `watched_pages` with what each page said last.
- `internal/feed/watch.go`, `internal/fetch/watch.go`, `internal/diff`; guide, threat model.
- Left out: pages that need scripts or a sign-in form, pictures that change, conditions such as "below 40 euros".
