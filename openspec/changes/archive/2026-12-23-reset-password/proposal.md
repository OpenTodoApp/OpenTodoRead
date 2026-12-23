## Why

Whoever forgets their password is locked out of their own Read for good: only a signed-in person can change it.

## What Changes

- `opentodoread reset-password`, on the server: a new password, printed once. Every device is signed out; the data stays.

Out of scope: a reset by mail or by link. Read sends no mail, and a public route would be one more way in for everyone.

## Impact

- `cmd/opentodoread/main.go`, `store.SetPassword`. No route, no migration, no dependency.
- `docs/install.md`, `docs/coolify.md`, `docs/security/threat-model.md`.
