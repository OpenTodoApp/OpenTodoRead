## Why

Coolify masks passwords in its deployment logs. Run from there, `reset-password` sets a password nobody can read.

## What Changes

- `OTR_NEW_PASSWORD` chooses the password `reset-password` sets. It is never printed, and does nothing without the command.

Out of scope: setting it at every start, which would undo the owner's next change.

## Impact

- `cmd/opentodoread/main.go`; `server.PasswordFits`, the one rule for a password's length. No route, no migration.
- `README.md`, `docs/install.md`, `docs/coolify.md`, `docs/security/threat-model.md`.
