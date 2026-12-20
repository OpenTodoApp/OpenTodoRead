## Why

pixari: Read "sembra un semplice aggregatore"; deciding whether to read, when, and where to keep an article matters
more than the article page, and a tap today gives the article three quarters of the screen. pixari chose proposal
A · Nella lista (`web/src/proposals/triage.stories.tsx`).

## What Changes

- A tap opens the row in place: the start of the text and four decisions: read now, later, into a collection, skip.
  Only "read now" opens the article.
- Later asks when: tonight, tomorrow morning, at the weekend, or when there is time. The article leaves the unread
  until then and waits in a new "Later" place in the sidebar and pills.
- Skip marks it read without opening it (which teaches the proposed rules). Each decision can be undone for a while.
- On a phone a row swipes right for later and left to skip; with a pointer the decisions sit at the end of the row;
  keys: j/k move, Enter reads, d puts off, x skips.
- Labels are called collections: the same thing, put by a person or by a rule.
- API: `PATCH /api/v1/items/{id}` takes `later`; `show=later`; items carry `later`. MCP: `read_later`, `show: later`.
- Migration 11: `item_states.later_at`, `later_until`.
