## Why

Issue #267: articles are translated only into the language of the app, English or Italian. Someone who reads in Spanish cannot use it.

## What Changes

- Articles and passages are translated into one of 33 languages, chosen above a translation or in the settings and remembered on the device.
- Summaries can be asked for in the same languages; one list serves both.

## Impact

- `internal/server/languages.go`, `passages.go`, `ai.go`, the MCP tools' choices, `otr … -in`, `web/src/reader/languages.ts`.
- Compatible: without a choice everything is as before. A translation into an unknown code is refused, where it came in English.
