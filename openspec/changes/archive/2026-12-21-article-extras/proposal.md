## Why

The summary of an article is flat text that cannot be taken elsewhere, and the similar articles after the end of a text
look like its last part.

## What Changes

- A summary is light Markdown (an opening sentence, then points with the words that matter in bold), shown formatted,
  with "Copy" for its text and "Copy Markdown" for its source. The API, MCP and the CLI give the Markdown.
- Similar articles sit in a band of their own after the article, on another ground and in the app's type.

Out of scope: making summaries that exist again; answers to questions. No stored data changes shape.

## Impact

`internal/server/ai.go`, `internal/ai/demo.go`, `web/src/ui` (`Markdown`, `copyText`), `web/src/reader`
(`Summary`, `Similar`). No new dependency.
