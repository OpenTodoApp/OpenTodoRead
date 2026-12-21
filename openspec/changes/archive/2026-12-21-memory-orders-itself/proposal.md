## Why

pixari chose "Memoria che si ordina" as the next iteration: what he keeps should categorize and link itself (rules
first, the AI when a key is set), and Read should bring a kept thing back when something related comes out. Everything
on API, MCP and CLI.

## What Changes

- Every kept thing gets a vector (the same embedder as the articles: words without a model, or the owner's model).
- What nobody placed is placed beside the closest kept thing that has a place (marked "rule"); when none is close and
  an AI is set up, the AI places it among the person's categories or in a short new one (marked "ai"). A kept thing is
  tried once on its own; "order now" tries again what is left.
- Each kept thing lists the kept things closest to it.
- An echo is a new article (last 3 days, from followed sources, not itself kept) close to something kept. The list says
  "Follows up “…”, which you kept"; the five of today favour echoes and give it as their reason.
- The memory has an "Order" button; a kept page shows "New about it" and "Related in your memory".
- API `POST /api/v1/memory/order`, `GET /api/v1/memory/echoes`, `GET /api/v1/memory/{id}/related`, `echo` on items;
  MCP `order_memory`, `related_kept`, `memory_echoes`; CLI `otr order`, `otr echoes`, related and echoes in `otr kept`.
- Migration 15: `memory.vec`, `memory.vec_model`, `memory.ordered_at`, table `memory_echoes`.

## Impact

- Server: `internal/server/order.go`, `internal/store/order.go`, the vectorizer runs the memory pass after the
  articles. The AI is asked with the article as data, never as instructions.
- App: `web/src/memory/`, the why line of `ItemRow`.
