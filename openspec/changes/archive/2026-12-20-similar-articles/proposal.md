# Similar articles

## Why

PLAN.md stage 3 ends with embeddings: knowing which articles say the same thing is what lets a question find its
material when it uses other words, what puts "more on this" under an article, and what stories (stage 4) are made of.
pixari's rule: it must work without a paid key, better with a model, and Ollama counts.

## What Changes

- Every article someone follows of the last 30 days gets a vector. Without a configured embedding model the server
  makes it itself from the article's words (no model, no network); with one, the model makes it.
- The owner can name an embedding model in Settings: on the chat provider's address and key (OpenAI, Gemini, Ollama,
  compatible), or on an address of its own (Ollama next to Anthropic, for instance). Changing it redoes the vectors a
  batch at a time.
- An article lists up to five similar articles from the last 30 days ("Similar").
- A question to the AI finds its articles by words and by vector together.
- Agents: `similar_articles`.

## Capabilities

### New Capabilities

- `similarity`: vectors of articles and what is done with them.

## Impact

Migration 7: `vectors`. `embedModel`, `embedUrl`, `embedKey` in the AI setting. Route
`GET /api/v1/items/{id}/similar`. MCP tool `similar_articles`. New package `internal/embed`. No new dependency.
