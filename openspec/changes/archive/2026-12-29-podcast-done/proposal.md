## Why

On the podcasts' place an episode already heard could not be sent away. "Let it go" forgot where the person stopped, but an episode marked read stayed among those half heard, so nothing was seen to happen. The name was not understood, the episode's own page had another action ("Read"), and the first episode could only be played and paused there while the player stepped aside.

## What Changes

- One action, "Mark heard", replaces "Let it go" and "Read" for episodes, with the same name everywhere. The episode leaves the page, the player and the queue at once, with an Undo.
- The first episode of the podcasts' place has the whole player of its own page.
- What is read is not among the episodes half heard, for the app, the API, MCP and `otr`.

Out of scope: how a podcast's own page lists its episodes, which stay there once heard.

## Impact

- `internal/store/items.go` (the list of those half heard), `web/src/podcasts/`, `web/src/reader/` (Episode, CardSheet, ArticleView), `web/src/library/`.
- No stored data changes. Advances the podcasts stage of PLAN.md.
