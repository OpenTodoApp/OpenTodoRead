# Summary language

## Why

A reader may prefer a different language for AI summaries than for the interface or the article.

## What changes

- A device-local default and per-article language selector, with English, Italian, Ukrainian and the article's own language.
- Explicit regeneration, subject to existing rate limits, with separate language caches.
- A language chosen by name wins over one in the person's instructions for summaries, which came after this was first written.
- The same on the API (`language`, `refresh`), in the MCP tool `summarize_article` and in `otr summary`.
- Existing API clients keep their current behaviour: `lang` alone is still the language of the app.

## Impact

Assistant, reader, AI settings, documentation and API contract. No database migration or new provider.
