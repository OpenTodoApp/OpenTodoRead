## Why

pixari found "your five" too basic and asked for more care and more explanations in the interface. On the card he chose
"D · Il mattino, più avanti": each pick explains itself, a thumb says what it changes, the next one waits, the day has
an end, and a page says how the five are chosen and lets the person change it. Everything on API, MCP and CLI.

## What Changes

- Each pick carries its signals (covered, echo, taste, rule, recent, source), each with a sentence and a weight.
- The five of today carry the article that comes next when one is refused, and how many articles and sources came out
  in the last day.
- The person can weigh each signal from off to much more (0 to 2, steps of a quarter); the weights change the choice.
- "How I choose" shows the signal weights, what was learned from the thumbs per source, and the AI prompt.
- The app shows the five as a morning page: a short line of what came out overnight, numbered picks, "Why?" with the
  signal bars and what a thumb changes, the next one waiting, and once the five are through, the end of the day.
- API `GET /api/v1/today/how`, `PUT /api/v1/today/signals`, `signals`/`next`/`fresh` on `/api/v1/today`; MCP
  `how_five_are_chosen`, `weigh_signals`; CLI `otr today -how`, `otr today -weigh covered=1.5,recent=0`.
- Migration 16: `users.pick_signals`.

## Impact

- Server: `internal/server/today.go`, `internal/server/how.go`, `internal/store/picks.go`.
- App: `web/src/reader/Five.tsx`, `web/src/settings/Today.tsx`.
