## Why

An episode could be read and heard, and kept two places: who listened on a walk had to look for the sentence at the desk. This
is the fifth step of issue 146.

## What Changes

- An episode whose text has times has one place, in the app, the API, MCP and `otr`.
- The headphones above it start from the paragraph the person is at, as for an article.
- A text without times says that it cannot do it.

This advances stage 5 of PLAN.md. Out of scope: guessing times for a text that has none.

## Impact

- `internal/transcript/place.go`, `setPlace` and `placeOf` in the server, `usePlace` and the player in the app. No route, no migration, no
  dependency.
