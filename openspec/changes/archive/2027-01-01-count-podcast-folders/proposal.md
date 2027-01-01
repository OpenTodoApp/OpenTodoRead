## Why

A folder of podcasts in the sidebar counted its articles, so it left the episodes out: `1` above podcasts with hundreds
each ([#364](https://github.com/OpenTodoApp/OpenTodoRead/issues/364)).

## What Changes

- A folder of podcasts alone says how many episodes are not heard, in the tree as when pinned.
- A source with nothing yet no longer makes a pinned folder of podcasts count articles.

Out of scope: folders that mix podcasts and articles, which go on counting articles. A repair of stage "read" of PLAN.md.

## Capabilities

### Modified Capabilities

- `shell`: what the number of a folder in the sidebar counts.

## Impact

The web app only. No stored data, route or word changes.
