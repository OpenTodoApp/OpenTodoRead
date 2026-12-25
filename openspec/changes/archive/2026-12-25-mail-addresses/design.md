## Context

Read examines one folder of one mailbox over IMAP every 10 minutes and keeps only letters with `List-Id` or `List-Unsubscribe`.

## Decisions

- **The recipient decides, not the sender.** `To`, `Cc`, `Delivered-To` and `X-Original-To` are asked for with the other headers,
  and an address must match whole. A sender can be forged and a list of allowed ones would be one more thing to fill in.
- **The person writes the address.** Any name works, and it is one they can remember. An address made by Read with a secret part
  would be harder to guess and harder to use; removing one and writing another does the same job.
- **Not a newsletter, at an address for newsletters: Later.** A confirmation must be found and is not a source.
- **Later, not a new place.** Saved pages and files are already there.
- **A letter keeps its own name** (`mail:` and its Message-ID), so it cannot take the place of a saved page.
- **What failed is read again.** The folder counts as read only when every letter of the pass is kept; one kept twice is one.

## The screen

In the newsletters dialog, above the senders: the addresses, each a field, what it is for and a button to remove it; "Add an
address", and Save only when something changed. At 390 px the field takes a line and the rest the next; at 1280 px one line.

## Risks

- Whoever learns an address can send to it: limits on files and size, and removing the address (threat model).
