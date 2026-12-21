## Why

pixari chose "Correggi i 5" as the next iteration: he corrects the machine instead of choosing. On each of today's
five, "more like this" or "less like this", and the corrections become proposed rules or prompt tweaks he accepts.
Everything on API, MCP and CLI.

## What Changes

- Each of today's five has "more like this" and "less like this". A "less" gives its place to the best candidate left,
  and that article is not chosen again. Pressed again, a correction is taken back.
- Corrections weigh on the next choices: each source moves up or down a little with what was said of it, and the AI
  choosing by the prompt reads the recent corrections as data.
- Proposals from the corrections, one at a time above the list, each answered yes or no and never asked again:
  fewer (or more) from a source with two more refusals than wishes since its weight last changed (a weight from -2 to
  2), and a rule marking read the articles with a word in the titles of two refused articles and of no wanted one.
- With the AI, Settings › Your five offers the prompt rewritten with the corrections, as a draft the person uses or not.
- API `/api/v1/today/feedback/{id}`, `/api/v1/today/feedback`, `/api/v1/today/ideas`, `/api/v1/today/ideas/{key}`,
  `/api/v1/today/prompt/draft`; MCP `correct_pick`, `list_corrections`, `pick_proposals`, `answer_pick_proposal`,
  `draft_pick_prompt`; CLI `otr today -more/-less/-proposals/-accept/-refuse/-draft`.
- Migration 14: `subscriptions.pick_weight`, `pick_weight_at`, `pick_feedback`, `pick_dismissed`.
