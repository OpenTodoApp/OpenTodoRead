## Why

Sometimes one subject is everywhere for a week: an election, a tournament, a product launch (issue 128). A rule can
mark those articles read, but it stays until someone remembers to remove it, and what it marked cannot be told from
what was read. It advances the ordering stage of PLAN.md.

## What Changes

- A person mutes a subject, written as a search, for a day, a week, a month or until they end it. It ends by itself.
- The unread articles it finds, and those that arrive meanwhile, leave the lists, the counts and today's five. Nothing
  is deleted or marked read: a search finds them, and so do watchers.
- What the person opened, kept, put off or put in a collection is never hidden.
- Settings › Rules says what is muted, until when and how many articles it hides. Ending it there brings them back.
- **Mute** beside a search opens the same dialog with the words typed.
- The same on the API, MCP and `otr`.

Out of scope: muting by meaning, muting in one language of another, muting what others read in a shared collection,
a list of the subjects that were muted before.

## Impact

- Routes under `/api/v1/mutes`, four MCP tools, `otr mute`. A migration with two new tables; **no step is needed**.
