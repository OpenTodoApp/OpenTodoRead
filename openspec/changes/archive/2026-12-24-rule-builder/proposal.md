## Why

pixari found Settings › Rules confusing: the empty list came before the form that fills it, and the form could be more visual
and offer more (2026-12-24). A rule knew only words, one source and one action.

## What Changes

- A rule is a list of conditions (words in a field, sources, folders, kinds, length, each able to be turned around) and a list
  of actions (mark read, keep, collect, put off). It can be paused.
- The page lists the rules first, as sentences, and offers four to start from when there is none. A builder of blocks opens in its place, with
  what the rule would take beside it.
- The API, MCP and `otr` do the same, and still take the short form of before.

## Out of scope

- Conditions joined by "or": inside a condition one value is enough, and two rules do the rest.
- AI on this page (pixari, 2026-12-20). An order among rules: all of them act.

## Impact

- Database: migration 46 turns each rule into conditions and actions. No step when updating.
- No dependency.
