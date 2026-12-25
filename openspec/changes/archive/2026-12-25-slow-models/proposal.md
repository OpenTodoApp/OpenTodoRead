# Slow models

## Why

A model on a computer at home can be slow, or have a queue, and answer after many minutes. Read stops waiting after three
(one for **Try it**), even when the person would rather wait (#213). A longer limit alone would not help: browsers and the
proxies in front of a server close a request that says nothing for a minute or a few, and the answer goes with it.

## What Changes

- **How long to wait for the AI**: 3 minutes as today, 10, 30 or an hour. In Settings › AI beside the model, for models of
  one's own; on the API, over MCP and with `otr`. It holds for everything Read asks the model, and for the vectors an external
  embedding model makes in the background.
- **An answer is not lost with its connection**: the app and `otr` ask with `Prefer: respond-async`. The server then answers
  within 40 seconds either way, with the result or with `202` and `waiting`, and the same request again waits for the same work.
  Without that header nothing changes.
- **Today opens anyway**: when the AI that chooses the five takes longer than that, the page opens with those of the signals and
  says so; the AI's take their place when it is done, except those already read or put off.
- When the time runs out, Read says that, and where to change it, rather than that the provider is wrong.

## Out of scope

Showing an answer as it is written, a queue of one's own in front of the model, the services that write and speak (they have half
an hour), and a wait for each task. It advances the AI stage of PLAN.md. No new dependency; no step when updating.
