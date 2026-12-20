# The app's frame as OpenTodo's

## Why

pixari: "di base non vedo il logo, se clicco sul menu vedo il logo", and Read is "un sistema di fetch / analisi /
intelligenze / organizzazione e anche lettura", not only a pretty edition. Sources, folders, labels and what is talked
about were hidden behind a menu. pixari chose design A of `Proposals/shell` ("Come OpenTodo") on 2026-12-20.

## What Changes

- From 1024 px a sidebar is always there, as OpenTodo's: the logo and name at the top with the search, the destinations
  (Edition, Unread, Saved, Everything), what is talked about, the sources in their folders with adding one, the labels,
  and the account, the settings and the brand line with the version at the foot.
- On a phone the logo at the top of the list opens the same sidebar as a drawer; a choice closes it.
- The pills above the list stay on phones only. The sources menu is removed.

## Capabilities

### New Capabilities

- `shell`: the app's frame, its sidebar and the drawer on a phone.

## Impact

`web/src/reader/Sidebar.tsx` replaces `web/src/reader/SourcesMenu.tsx`; the Reader is given the person and the
version. No API change, no new dependency.
