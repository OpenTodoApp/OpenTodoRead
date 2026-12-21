## Why

Finding M11 of the architecture review: a hook's receiver could not tell Read from anyone else who learned its address.

## What Changes

- Hooks are signed as Standard Webhooks sign them, with a key kept among the server's keys.
- `GET` and `POST /api/v1/watchers/key` show and renew it, in the app only (a token cannot read it); the watcher dialog
  shows it once an address is given.

## Impact

`internal/server/watchers.go`, `internal/store` (RenewKey), the watcher dialog, threat model.
