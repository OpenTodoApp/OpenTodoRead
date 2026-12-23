## Why

A person who runs Read could not find how to change the prompt for summaries (issue 112): there is no way. The prompt
that chooses the five is theirs to change; the one for summaries is fixed in the server.

## What Changes

- Settings › AI shows the instructions the AI gets for a summary, to change, with a way back to Read's own.
- What keeps a summary safe and readable stays the server's: the article is material, the format is light Markdown
  without links or images, the language is the app's unless the instructions ask for another.
- A summary made with other instructions is made again when it is next asked for. Nothing is made again by itself, so
  changing the instructions costs nothing until then.
- The same on the API, MCP and `otr summary -prompt`.

## Impact

- `GET` and `PUT /api/v1/summary/prompt`, the MCP tools `get_summary_prompt` and `set_summary_prompt`.
- A migration: a summary keeps a mark of the instructions it was made with. Those made before count as made with Read's.
- No dependency.
