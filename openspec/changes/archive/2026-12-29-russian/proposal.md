## Why

Issue #214: people who read in Russian want the app in their language.

## What Changes

- The interface, what the server writes (the reasons of the five, digests) and the AI's answers are in Russian for who
  reads in it, chosen by the device or in Settings › Account.

## Impact

- `web/src/i18n/ru.ts`, fetched only by who reads in it; `internal/server` (`ai.go`, `today.go`, `opentodo.go`, `mcp.go`).
- Left out: the phone apps' own few words, which are in English and Italian, and the guide.
- Written without a native speaker: corrections are welcome.
