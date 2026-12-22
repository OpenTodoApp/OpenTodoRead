## Why

The maintainer used the routes with two kept articles (2026-12-22) and could not tell what to do: a card came up at the
bottom after typing a title, its slider had only two places to be in, and nothing said why to write a thought.

## What Changes

- A route goes on along its own line: a few kept articles are offered as stops not taken yet, with a search and
  "Show others" once there are more than fit. The card at the bottom, the slider and the pencil go away.
- The app stops asking what the person thinks, on the line and at the end of a walk: the maintainer asked twice why, and
  it brought them nothing. Thoughts already written, or added by an agent, stay; the last one is under the route in the
  list.

## Impact

- `web/src/routes/Next.tsx` in place of `Onward.tsx`, `RouteView.tsx`, `RouteList.tsx`. The API, MCP and `otr` do not
  change: they already give the articles from near to far and the last thought.
