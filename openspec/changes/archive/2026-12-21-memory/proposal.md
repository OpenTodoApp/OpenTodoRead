## Why

pixari (2026-12-21) wants Read to be a long-term memory more than a reader: "vorrei che a scelta, quello che ho letto
possa finire in una sorta di memoria a lungo termine. Può servirmi per citare, per tornarci, per imparare"; "che
conservasse il testo e opzionalmente le mie note o sottolineature"; "categorizzare, strutturare, salvare i post
affinché io poi con una ricerca o usando la navigazione possa accedere a quello che volevo". He chose to build the
memory first. Editors, the blind spot and predictions wait.

## What Changes

- **Keep** ("Conserva"): a copy of an article (title, source, address, safe HTML and plain text) that outlives its
  source, in a category or not placed yet, with a note.
- **Highlights**: words of the kept text, each with an optional note; found where the person saw them.
- **Categories**: paths of up to 4 levels ("Tecnologia/Database"), listed as a tree with what each holds; each kept
  thing says whether the person, a rule or an AI placed it.
- **Finding**: search over titles, texts, highlights and notes; by category and below; what is not placed yet.
- **Agents**: MCP `keep_articles`, `search_memory`, `read_kept`, `list_categories`, `place_kept` (marked as placed by
  an AI); the same through the API.
- API under `/api/v1/memory` and `/api/v1/marks`; items carry `kept`. Migration 12: `memory`, `marks`, `memory_fts`.
- Screens: proposals in `web/src/proposals/memory.stories.tsx` (A Biblioteca, B Quaderno, C Schedario, and the article)
  for the maintainer to choose, then built.
- Next, in their own changes: the full text fetched from the page when a feed gives only the start; rules and the AI
  placing what is kept.
