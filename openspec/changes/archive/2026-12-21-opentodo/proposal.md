## Why

pixari chose the next step: what a person decides to read lands in OpenTodo, and done there counts as read in Read
(two-way). And: "fai scegliere cosa deve succedere: un task per articolo? un digest? link a read o all'articolo? etc".
As always, everything on the API, MCP and the CLI.

## What Changes

- A person links their own OpenTodo: its address and an API token made there, tried before it is saved. Kept per
  person; the token is never shown again. Closed on the public demo; changed only by a person, not by a token.
- The person chooses what happens: which moments send an article (Più tardi, the five of today, what they keep; the
  button «In OpenTodo» on an article always works), in which shape (a task per article, or a digest per day or per
  week whose note is a checklist of links), where the link points (the article in Read or the original), the project
  and the labels, and the two directions (done in OpenTodo is read here; read here closes the task).
- A task per article takes its due date from the «when» of Più tardi and carries an `origin` of kind `url`, provider
  `opentodo-read`, so OpenTodo shows where it came from.
- A background pass sends what is waiting and looks for what was done in OpenTodo every few minutes, and at once
  after a change in Read. In a digest each ticked item counts as read; the digest closes when all are read.
- Recent passages (sent, done there, read here) are shown, so the link is never a mystery.
- Migration 17: `otd_links`, `otd_tasks`.
- API `/api/v1/opentodo` (GET, PUT, DELETE), `/api/v1/opentodo/try`, `/api/v1/opentodo/sync`,
  `/api/v1/items/{id}/opentodo`; MCP `opentodo_link`, `send_to_opentodo`, `sync_opentodo`; CLI `otr opentodo`.
- Outbound: one more method to send JSON with a bearer token, under the same rules.
