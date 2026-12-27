## Why

The sidebar ended with a line that says "OpenTodo Read" and the version. The name is already at its top, and the version matters
only when something is wrong. pixari asked on 2026-12-27 to take it away in every app that has it.

## What Changes

- The sidebar and the phone's drawer end with the account.
- The version stays in Settings, under About, and in the text of a report.

## Impact

- `web/src/reader/Sidebar.tsx`, `web/src/ui/Sidebar.tsx` (`BrandLine` is gone). No change to the server.
