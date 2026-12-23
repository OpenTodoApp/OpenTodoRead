## Why

An episode can only be heard. What is said in it cannot be read, searched, highlighted or summarised, though many
podcasts publish a transcript that their feed names (`podcast:transcript`). This is the first step of issue 146.

## What Changes

- An episode whose feed names a transcript shows what is said under its notes, with who speaks and when.
- Search, highlights, the memory, summaries and questions work on it, as on an article read from its page.
- Pressing a paragraph plays from there, and the paragraph being said stands out and stays in view.
- The person can go back to the notes alone.
- The same on the API, MCP and `otr read`; an agent reads a long text in parts, to its end.

This advances stage 5 of PLAN.md (podcasts). Out of scope, for later steps of the issue: making a transcript where the
podcast gives none, going from hearing to reading at the same sentence, and hearing an article.

## Impact

- `transcript`, and `page: "said"`, in an article; `POST` and `DELETE /api/v1/items/{id}/page` take a transcript as they
  take a page; `from` and `next` in the MCP tools `read_article` and `read_kept`.
- A migration that adds two columns. No dependency.
