# AI with your key

## Why

Stage 3 of PLAN.md. The reader works without a model (stages 1 and 2); with one, it should answer "what was said
about X?" from the articles a person follows, with sources, and save them work. The owner brings the model: a key for
a provider, or a model on their own network. Nothing is sent anywhere unless the owner sets one up.

## What Changes

- Settings, for the owner: a provider (Anthropic, OpenAI, Google Gemini, Ollama, any OpenAI-compatible server), a
  model, an address when needed, a key. Saved, tried at once, turned off with one button. The key is never sent back.
- Ask: a question about what you follow. The articles are found without a model (full-text search over the person's
  articles), sent as material, and the answer cites them by number; the app links each number to its article.
- Summary: a few points of one article, in the reader's language, kept and shared by everyone who reads it.
- Rules in a sentence: the model turns a sentence into a rule, which the person checks before adding it.
- Limits: 20 AI requests a minute per person, since the owner pays for them; closed on the public demo.

Out of scope here: tags and entities on every article, embeddings, MCP, CLI, API tokens (next changes of stage 3).

## Capabilities

### New Capabilities

- `assistant`: the AI configuration, questions, summaries and rules in a sentence.

## Impact

Migration 4: table `summaries`. Setting `ai` (provider, address, model, key). New dependency
`github.com/anthropics/anthropic-sdk-go/v2` (MIT, calls only the address configured; +2.8 MB to the binary). Outbound
client `outbound.ForModel`: the owner's address may be on the local network (Ollama), with a longer timeout.
