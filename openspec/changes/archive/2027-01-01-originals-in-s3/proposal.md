## Why

A library of books cannot be larger than the server's disk, which is small on many hosted plans (issue 292, the second half of 219).

## What Changes

- The owner can have the originals in S3-compatible storage of their own, by variables that are all optional. Off, nothing changes.
- The data folder keeps those not sent yet and the 512 MB opened last. Any other comes back, checked, when it is opened.
- Backups name what is in the storage and do not hold it.

## Impact

- `internal/bucket` (four signed requests, no dependency), `internal/store/storage.go`, `internal/backup`, `outbound.ForStorage`.
- Outbound requests now also go to the storage the owner named, and only there: the threat model says so.
- Left out: encrypting the files, sending the backups themselves, a page in the settings, for these are the operator's variables.
