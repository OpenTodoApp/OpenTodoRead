## Why

Newsletters must reach the mailbox a person uses before Read can take them, each new sender waits to be chosen by hand, and a
letter forwarded to be kept is ignored (#231). A person who moves from another reader has an address for each of these.

## What Changes

- The person writes addresses of their own in Read, each for newsletters or for Later. A letter in the connected mailbox is known
  by the address it was sent to; no filter, label or folder is made at the provider.
- Sent to one for newsletters: each newsletter becomes a source by itself. What is not a newsletter there, such as the letter that
  asks to confirm a subscription, goes to Later.
- Sent to one for Later: the letter becomes an article in Later, and its PDF and EPUB files become documents.
- A newsletter that is unfollowed counts as refused, so its next letter does not bring it back.
- It works the same in the mailbox the person uses and in one only for Read. Choosing senders by hand stays.

Out of scope: a mail server of Read's own, more than one mailbox at a time, addresses with a secret part made by Read, and waiting
for new mail instead of asking every 10 minutes. It advances the newsletters stage of PLAN.md.

## Impact

- `internal/mail` (recipients, attachments), `internal/store` (migration 54), `internal/server` (a route, the pass), the dialog for
  newsletters, the guides and the threat model. No new dependency. Nothing changes for who writes no address.
