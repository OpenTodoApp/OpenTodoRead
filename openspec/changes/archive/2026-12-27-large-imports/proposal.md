# Bring in a large file through any proxy

## Why

Read takes files of up to 500 MB, but the app sends the file in one request, and what is in front of the server may take less:
Cloudflare refuses more than 100 MB, Nginx more than 1 MB unless told otherwise. A Readwise Reader library is often larger, so it
never arrives, and the app says that the server cannot be reached, which is not true (#269). The same file is also sent twice, once
to say what is in it and once to bring it in, and a third time when its list was missing.

## What Changes

- The app sends the file in parts, smaller when one is refused or lost, and shows how much has gone.
- What was sent is kept for an hour, so it goes once: for the preview, for bringing it in, and when the list is added after.
- When something in front of the server refuses a file or answers in its place, the app says so.
- `otr import` sends large files in parts too.
- A new route, `POST /api/v1/memory/import/parts`. A file sent whole works as before.

## Out of scope

- Bringing in the zip of a Reader library without its list: a decision of its own (#269).
- Sending books and documents (50 MB at most) in parts; they only get the clearer words.
- Going on with a file after the page was closed.

## Impact

- `internal/server` (`uploads.go`, `imports.go`), `cmd/otr`, the import dialog. No migration, no dependency, nothing to set.
