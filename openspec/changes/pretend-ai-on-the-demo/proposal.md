# A pretend AI on the demo

## Why

The public demo cannot spend anyone's key, and with the AI off a visitor never sees questions, summaries, rules in a
sentence or "Talked about". The maintainer chose a pretend AI for the demo (2026-12-20).

## What Changes

- On the demo, the AI is a built-in pretend model: questions are answered with the first sentence of the articles
  found, citing them; a summary is the article's first sentences; a rule in a sentence takes its last long word;
  tagging takes an article's most used long words as topics. It reaches nothing and costs nothing.
- Every answer says it comes from the demo; Settings says the AI is pretend there.
- Prompts name their task, so the pretend model answers without reading instructions.

## Capabilities

### Modified Capabilities

- `assistant`: the demo has a pretend AI.

## Impact

No migration, no dependency, no outbound request.
