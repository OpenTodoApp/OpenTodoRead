## Why

The threat model (PR 39) found that the AI's keys and each person's OpenTodo token were stored in the database in
plain text, while the old SECURITY.md promised otherwise. pixari chose "Chiave AI al sicuro": keep them out of the
database, as OpenTodo does with its secrets files.

## What Changes

- The AI's key and embedding key, each person's OpenTodo token and the server's image key are kept in
  `<data>/secrets/ai.json`, `opentodo.json` and `server.json` (0600, in a 0700 folder), not in `read.db`. A copy of
  the database holds no key.
- At start, what 0.1.0 kept in the database is moved to the files and removed from the database, written first so
  nothing is lost; tokens of links that no longer exist are forgotten. No step for the person who runs it.
- Unlinking OpenTodo or removing a person removes their token; removing the AI removes its keys.
- No new migration: the `otd_links.token` column stays, empty.

Out of scope: encrypting the files (whoever can read `/data` can still read them, as in OpenTodo); backups (Read has
none yet). Advances stage 0 of PLAN.md (secure by default).

## Impact

`internal/secrets` (new), `internal/store` (open, AI keys, OpenTodo links, image key), `internal/server/ai.go`,
SECURITY.md, the threat model.
