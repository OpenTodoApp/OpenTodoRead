## Why

pixari: "Ci ho ripensato. Rimuovi il multi utente. Utente singolo." Read is a person's own reader and memory. Accounts
for several people put a person in every key, query, route and test, and a role on every server setting, for something
the product no longer wants. One server, one person is simpler to run, to read and to keep safe.

## What Changes

- **BREAKING** A server has one account, the owner's. Invitations, members, roles and Settings > People are gone, and
  with them `/api/v1/invites`, `/api/v1/join` and `/api/v1/people`; `me` no longer has an `id` or a `role`.
- **BREAKING** Migration 20 keeps the owner's data and removes the other accounts with everything of theirs. A server
  with more than one account first copies its database to `read-before-single-user.db`.
- No table and no store function names a person any more; there is no `ownerOnly` policy.
- Signing in, the password, sessions, API and MCP tokens stay as they are.
- The public demo gives each visitor a whole Read on a temporary copy of the demo's database, instead of an account
  beside the others'.

Out of scope: a server without a password, and moving a member's data to a server of their own (their data is in the
copy). This narrows stage 1 of PLAN.md ("account").
