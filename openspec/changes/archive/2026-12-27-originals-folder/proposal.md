# Keep the originals of books and PDFs in a folder

## Why

The original of each book and PDF is in the database, so each daily backup has all of them again. They are compressed already, so
seven backups take about seven times their size, besides the database: 2 GB of books can need 16 GB (#219).

## What Changes

- The originals are files in `originals/` in the data folder, each named by its SHA-256. The database keeps the name, type, hash and size.
- Those already in the database move there by themselves after the update, one at a time, while the server works.
- A backup no longer holds the originals. `backups/originals/` has each of them once, for all the backups that need it.
- Restoring takes them from there, and names those it does not find instead of failing silently.
- An original that is missing is told as such, and the same file brought in again puts it back.
- **BREAKING** for whoever copies only the `read-*.tar.gz` files elsewhere, or downloads one: that alone no longer has the originals.
  Copy `backups/originals/` too. Whoever copies the whole of `/data` or `/data/backups` changes nothing.

## Out of scope

- S3 or any other storage: later, as its own issue. No outbound request is added.
- Giving the space back from the database file by itself (see the design).
- One archive with everything in it, made on request.

## Impact

- `internal/store/files.go`, `internal/backup`, the daily sweep, `opentodoread backup` and `restore`.
- No migration of the schema, no dependency, no new route, no setting, no change to a screen.
- Part of S4 in the architecture review ("Backups are full copies every day"); no stage of PLAN.md is about it.
- `docs/backups.md`, `docs/install.md`, the threat model, the changelog.
