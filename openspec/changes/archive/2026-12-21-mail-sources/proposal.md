## Why

Newsletters are feeds that arrive by mail. pixari asked that people can read them in Read through IMAP, as OpenTodo
reads mail for "Email to task" (its internal/email). A newsletter then lives with the person's other sources: folders,
health, the five of today, the memory. Proposals in `web/src/proposals/mail.stories.tsx` (A Chi ti scrive, B Un
indirizzo per Read, C Una cartella); the server below serves A and C, which differ only in what is read.

## What Changes

- A person connects their own mailbox: address, server (guessed from the address), user, a password made for apps,
  folder. Read signs in only over TLS and only reads: it examines the folder and fetches with BODY.PEEK, so nothing is
  flagged, moved or deleted. The password goes to the secrets file `mail`, never to the database or an answer.
- Two ways to read it: `senders` lists who sends newsletters (messages with List-Id or List-Unsubscribe) in the last
  30 days, and the person follows the ones they want; mail from people is never kept. `folder` reads every message of
  one folder, each sender becoming a source.
- Each followed sender is a source of the person's alone (`mail:<person>:<address>`), read every 10 minutes with the
  mailbox, its letters cleaned like any article (images through this server).
- API `GET/PUT/DELETE /api/v1/mail`, `GET /api/v1/mail/server`, `GET /api/v1/mail/folders`,
  `POST /api/v1/mail/senders`, `POST /api/v1/mail/check`; MCP `mail_newsletters`, `follow_newsletters`, `check_mail`;
  CLI `otr mail`. Connecting and disconnecting are a person's, in the app (`humansOnly`), closed on the demo.
- Migration 18: `mailboxes`, `mail_senders`.

Out of scope: B (an address for Read on a mailbox the owner gives, as OpenTodo does), OAuth sign-in, sending mail.
