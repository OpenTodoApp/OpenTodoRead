## Why

Issue #231: a person wants newsletters to arrive in Read by themselves, without choosing each sender. Today only a
mailbox read by folder does that, and the app does not offer it.

## What Changes

- An address of the connected mailbox made for newsletters (`name+read-secret@domain`): whoever writes to it is
  followed by itself. It can be changed or ended.
- A mailbox that is only for newsletters can be connected in the app, and every sender in it is followed.
- A sender the person stops following does not come back by itself.

## Impact

- Migration 59, `internal/mail`, `internal/server/mail.go`, `web/src/sources/Mail.tsx`, MCP, `otr`.
- Left out: a mail server in Read, which would need a domain, open ports and a defence from spam; and attachments, a
  separate decision.
