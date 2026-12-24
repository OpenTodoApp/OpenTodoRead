## Why

Opening an article marks it read, and Later lists only what is unread. An article opened and then put off "when I have
time" was saved and never shown again: a person who had put off many could not find one. Opening an article from Later
took it out in the same way, read or not.

## What Changes

- Putting an article off makes it unread, also when it was opened before. What was put off that way before comes back.
- Opening an article that is put off does not mark it read: reaching its end, marking it read or skipping it does.
- The sidebar says how many articles are under Later, and the note after putting one off leads there.

## Capabilities

### Modified Capabilities

- `reading`: what Later holds, and when an article leaves it.

## Impact

`internal/store` (a migration), `PATCH /api/v1/items/{id}`, `later` in `GET /api/v1/sources`, the reader and its sidebar.
MCP `read_later` and `otr later` follow, as they use the same store. No new dependency.
