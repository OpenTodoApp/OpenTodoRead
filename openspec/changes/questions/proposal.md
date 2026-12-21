## Why

The memory says where a kept article is (categories) and gathers what is known of a subject when asked (the dossier).
Nothing says why one article leads to another. The maintainer misses a way to organise what they kept that is "not a
collection, but a conceptual thread" (2026-12-21), and chose proposal A of `Proposals/threads`, "La domanda".

## What Changes

- A question or a subject the person carries ("Do simple things last longer?", "French cooking"), with what they think
  now, if they want to say, and how they got there: the
  kept articles that bear on it, each with how it does (supports, deepens, contradicts) and why, and their earlier
  answers where they changed their mind. An article can bear on several questions, whatever its category.
- Read suggests kept articles that could continue a question, and the questions closest to a kept article, by the
  search model alone: no AI is needed.
- In the memory, questions above the categories and a page for each; in an article, "Continue a question" when it is
  kept and from its kept page.
- The API, the MCP server and `otr questions` do all of it. What an agent adds is marked, and can be changed or removed
  by the person. The memory's export has the questions.

Out of scope: a map of all questions (proposal C), questions Read finds by itself, an AI that writes the answer.

## Impact

- One migration: `questions` and `question_steps`. `internal/store/questions.go`, `internal/server/questions.go`,
  `web/src/memory/`, `cmd/otr`, the skills. No dependency.
