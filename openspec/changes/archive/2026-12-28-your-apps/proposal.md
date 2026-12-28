## Why

Who runs several apps of the family (OpenTodo, OpenTodo Family, OpenTodo Read) goes from one to the other by bookmarks. pixari
chose on 2026-12-27, on prototypes, a row of icons at the foot of the sidebar. OpenTodo keeps the list, once per person
(its `your-apps` spec); Read puts itself on it and shows it.

## What Changes

- A linked Read puts its own address on the list in OpenTodo: when it is linked, when the address changes and once a day.
  Unlinking takes it off.
- The sidebar, its strip of icons and the phone's drawer end with the person's other apps, OpenTodo first, as icons above
  the account.
- Read keeps the last list, for when OpenTodo does not answer. An OpenTodo without the list is shown alone.

## Impact

- `internal/opentodo`, `internal/server/yourapps.go` (new route `GET /api/v1/opentodo/apps`), `web/src/reader/YourApps.tsx`.
- No new setting, no migration: the list is one value among the server's settings.
- The phone apps show the same sidebar; opening an installed app instead of its address is another change.
