## Decisions

- **The person leaves the schema, not only the screens.** Keeping `user_id` with one user would keep every cost of
  several. One-row tables (`owner`, `otd_link`, `mailbox`) say so with a `CHECK`.
- **The owner's id stays**, in `owner`, only because OpenTodo knows the tasks Read made by it (idempotency keys).
- **Who stays:** the owner; without one, the oldest account that is not a demo visitor's. The others' data is not
  merged into the owner's: their reading is theirs, and their newsletters are letters to them.
- **A copy before removing.** The migration is the one step that cannot be undone, so the whole database is copied
  first, mode 0600, when there is someone to lose. It does not hold their keys (OpenTodo token, mailbox password), which
  live in `secrets/` and are removed.
- **Demo: a Server per visitor** instead of a special case in the store. A sandbox is the ordinary `Server` on a copy
  made with `VACUUM INTO`, so the demo runs the code everyone runs, and visitors cannot reach each other by a forgotten
  `WHERE`. The demo's own server is the only one that fetches; copies are bounded in number (40) and time (a day), and
  do not survive a restart. A visitor sees the articles there were when they came.

## Risks

- Disk on the demo: up to 40 copies of the demo's database. Each source keeps 500 articles, so a copy stays small.
- The copy of a shared server holds everyone's reading: it is documented, readable only by the server's user, and the
  operator deletes it.
