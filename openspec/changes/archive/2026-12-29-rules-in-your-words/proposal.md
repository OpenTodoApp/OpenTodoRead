## Why

pixari, 2026-12-29: rules "in my own words" for who has an AI, and the same rules without one for who has not. Rules look for words, and
many wishes ("celebrity gossip", "long interviews with scientists") are not a list of words. This replaces the earlier choice of no
AI on the rules page, for people who set one up.

## What Changes

- With an AI, the rules page takes a sentence and fills the builder with it; the person sees, changes and saves.
- A condition on what an article is about, in the person's words, judged by their AI for each article that meets the other conditions.
- The same on the API, MCP and `otr`. Without an AI the page is as it was.

## Impact

- Migration 61 (`rule_waiting`), `internal/store/asking.go`, `internal/server/rulewords.go`, `web/src/settings/rules/Say.tsx`.
- The draft of a rule from a sentence now answers in conditions and actions.
- No new dependency, address reached or setting.
- Left out: conditions joined with "or" (two rules do it), judging pictures, and judging what was read already.
