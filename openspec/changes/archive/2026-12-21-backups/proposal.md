## Why

The review of 2026-12-21 (`docs/review/2026-12-21-architecture-review.md`, H4) found no backup at all: Read sells itself
as long-term memory, yet years of it lived in one SQLite file with no snapshot, no restore and no guidance. OpenTodo has
backups; Read had nothing.

## What Changes

- The server makes a backup once a day in `<data>/backups` and keeps the newest 7; `OTR_BACKUPS` (0 to 365, optional)
  changes how many, 0 turns it off. The demo keeps none.
- A backup is one `.tar.gz`: a manifest (versions, time, size and SHA-256 of each file), a consistent copy of the
  database (`VACUUM INTO`) and the secrets files.
- The owner lists backups and makes one now on the API (`GET`/`POST /api/v1/backups`), MCP (`list_backups`,
  `make_backup`) and the CLI (`otr backups`, `otr backup`); downloads one only in the app (`GET
  /api/v1/backups/{name}`, not with a token, because it holds the secrets).
- `opentodoread backup` makes one from the command line; `opentodoread restore ARCHIVE`, with the server stopped,
  checks every file, refuses a newer database, and keeps what it replaces.
- `docs/backups.md`: what is kept, copies elsewhere, restoring and a drill.

Out of scope: encrypted backups and sending them to S3 or WebDAV (OpenTodo has both); a screen in Settings, which
starts as a proposal in the workbench. Stage: hardening before the public launch.

## Impact

- New `internal/backup`; `internal/server/backups.go`; `internal/store` (`Snapshot`, `Dir`, `SchemaVersion`);
  `cmd/opentodoread` (`backup`, `restore`, `OTR_BACKUPS`); `cmd/otr`; the skills. No migration.
