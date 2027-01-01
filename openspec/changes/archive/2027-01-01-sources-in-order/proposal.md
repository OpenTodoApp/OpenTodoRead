## Why

pixari, 2027-01-01: more organising, AAA+. The Sources page says which of two hundred sources are broken, silent or never opened, and leaves each of them to be
fixed one at a time. It does not say which ones drown the others, and sources without a folder stay without one.

## What Changes

- A care group more: too noisy, for a source that writes at least 5 articles a day and has less than a tenth opened.
- Each group has its fix, for all of it, in one press: broken sources are tried again and looked for at a new address on their site; noisy ones get
  less room in the five; silent and unread ones are unfollowed, asked twice.
- Folders proposed for sources without one, from what they write, to accept together.
- The list can be ordered by how much is written, how much is read, or the longest silence.

## Impact

- `internal/server` (two routes, signed in), MCP `mend_source` and `propose_folders`, `otr sources -mend` and `-tidy`, the Sources page. No migration.
- Out of scope: following edits of pages; unfollowing anything without the person.
