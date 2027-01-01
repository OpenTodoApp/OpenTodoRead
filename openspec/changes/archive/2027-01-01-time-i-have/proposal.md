## Why

A person with a quarter of an hour opens a list and spends five minutes choosing. What they began and put off stays where it is, as
nothing says that it would fit now. Listening needs a queue made by hand.

## What Changes

- A page that asks how much time there is, and whether to read, listen or both, and shows at once what fits: what was begun and put off first,
  then the best of what is new, each with its minutes, on one line as long as the time. One may be changed for another.
- Going through it: one piece after the other without a list between them, sound as one continuous piece, and an end.
- A long episode or book gives its next part, and keeps its place.
- On the API, the MCP server and the command line too.

Out of scope: an alarm, a countdown, goals, streaks, and any count of sittings. Nothing new is stored on the server. Stage of PLAN.md: reading that ends.

## Impact

- `internal/server/sitting.go` (new route `GET /api/v1/sitting`), MCP `prepare_sitting`, `otr sitting`; `web/src/time/`; the article's foot and its
  line at the top; the player's end, which a sitting hears before the queue does. No migration, no dependency, no outbound request.
