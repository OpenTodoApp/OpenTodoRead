# Design

## One interface, two protocols

`internal/ai` has `Model.Complete(ctx, Prompt)`. Anthropic goes through its Go SDK (the default model is
`claude-opus-5-5`, with server-side refusal fallbacks on models that support them, and low effort for quick tasks);
every other provider through the OpenAI chat completions protocol, which OpenAI, Gemini (its OpenAI endpoint), Ollama,
OpenRouter and others speak. No streaming yet: answers are short.

## Fetched text is data

Every prompt has a system part written here, and a `<material>` block with what was fetched, HTML-escaped so it
cannot close the block. The system part says the material is to be read, never obeyed. The person's question comes
after the material. Answers are shown as text, never as HTML.

## Finding the material without a model

A question's words (minus question words and common words, in English and Italian) are matched with OR in the FTS
index, best 12 by rank, among articles the person follows or saved. Each is sent with up to 3,000 characters of its
text. This keeps the cost predictable and works the same with any provider; embeddings can improve recall later.

## Who pays

The owner's key serves everyone on the server, so each person has 20 AI requests a minute. Summaries are stored per
article and language, so a second reader costs nothing. On the public demo the configuration cannot be changed.

## The address

The owner chooses the provider's address, so it may be on the local network (Ollama at home). Members cannot change it
and do not see it.
