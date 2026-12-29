## Why

Issues #169 and #170: who follows many sources and lives on the keyboard wants the sidebar in their own order, their own keys, lists that
remember what they show, and a reader where nothing is chosen for them.

## What Changes

- The folders and sources of the sidebar in the person's own order, dragged, with the keyboard or with buttons, also into and out of folders.
- Every shortcut can be changed, with several keys each; new ones to mark and go on, and for the whole text.
- A source and a folder remember what they show: unread, all or read.
- The app can open on every unread article by date, without the five; an article's end can leave it unread.
- The same on the API, MCP and `otr`.

## Impact

- Migration 58 (`place` and `shows` of subscriptions, `folder_ways`), `internal/store/arrange.go`, `internal/server/keys.go`,
  `web/src/reader/arrange.ts`, `web/src/keys/`, `web/src/settings/Keyboard.tsx`.
- Left out: a switch for the grouping of stories, as no list groups them; a single "uncurated" mode, as each switch does one thing.
