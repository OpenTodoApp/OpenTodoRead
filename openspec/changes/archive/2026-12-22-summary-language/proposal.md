# Summary language

## Why

A reader may prefer a different language for AI summaries than for the interface or the article.

## What changes

- A device-local default and per-article language selector, with English, Italian, Ukrainian and the article's own language.
- Explicit regeneration, subject to existing rate limits, with separate language caches.
- Existing API clients keep their current behaviour.

## Impact

Assistant, reader, AI settings, documentation and API contract. No database migration or new provider.
