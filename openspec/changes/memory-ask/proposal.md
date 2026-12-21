## Why

pixari chose the next step, «Usare la memoria»: ask «cosa so di X?» and Read answers from what the person kept, citing
their highlights and notes. Without a key it works by search and links; with an AI it answers in a short synthesis.
Among the proposals (`web/src/proposals/ask-memory.stories.tsx`) pixari chose A · Il dossier. Everything on the API,
MCP and the CLI. It advances the memory stage of PLAN.md.

## What Changes

- Ask the memory about a subject: the kept articles that speak of it (by words and by vector, merged), the highlights
  and notes found in them (those with the subject's words first), the categories they are in, when the person first and
  last kept something about it, and new articles of the last days that speak of it and are not kept.
- With an AI and when asked, a short answer that uses only what was kept, cites each claim by the number of a kept
  article, and puts the person's own notes first. Kept text is data, never an instruction.
- «Lo sai già»: an article names the kept articles close to it, with their highlights and notes.
- The dossier page in the reader at `/memory/ask?q=…`, reached from the memory and from search.
- API `POST /api/v1/memory/ask`, `GET /api/v1/items/{id}/known`; MCP `what_do_i_know`; CLI `otr know`.
- No migration.

Out of scope: a conversation with follow-ups, the map view, the ⌘K palette.
