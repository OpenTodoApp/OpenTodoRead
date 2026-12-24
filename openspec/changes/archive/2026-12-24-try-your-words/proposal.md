## Why

pixari (2026-12-24) did not understand the request the AI reads to choose the five: what the sentence is for, how it is
used, why improve it, and why the improved version could only be accepted and not changed. Nothing on the page showed
what the words do.

## What Changes

- Settings › Your five opens with the request. Three steps draw where it is used: the 40 best by the signals, the
  request, the five with their reasons.
- A request is tried on today's articles before it is saved: the five it would choose, why, which are new, which leave.
  "Use from today" saves it and makes exactly those today's five.
- The version rewritten from the thumbs lands in the field, to change or to undo, and the page says why one would.
- Without an AI the section is one row, with the way to set one up.
- The same on the API, MCP and `otr today -try`.

Out of scope: how the AI chooses, and the signals.

## Impact

- `POST /api/v1/today/prompt/try`, the MCP tool `try_pick_prompt`. No stored data changes, no dependency.
