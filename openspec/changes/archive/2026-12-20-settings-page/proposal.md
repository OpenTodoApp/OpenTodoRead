# Settings as OpenTodo's

## Why

pixari: "I setting orrendi, si aprono in un grande modal. Niente a che vedere con opentodo." The settings were one long
dialog. OpenTodo's are a page with a section list, flat sections and rows between hairlines.

## What Changes

- The settings are a page at `/settings` and `/settings/<section>`, laid out as OpenTodo's `SettingsView`: from 1024 px
  a breadcrumb, the section list as a pane on the left (groups: You, Reading, AI and agents, Server; About apart at
  the end) and the section beside it; below, the list is a page of its own and each section another, with Back.
- Sections: Account (profile, password, session), Sources (OPML), Rules, AI (model, embedding, reading), Tokens,
  People (owner), About (version, licence, source code).
- Primitives ported from OpenTodo's code: `SettingsSection`, `SettingRow`, `Switch`, `Select`.
- The server serves the app's page at the settings' addresses.

## Capabilities

### New Capabilities

- `settings`: where the settings are and how they are laid out.

## Impact

`web/src/settings/` replaces `web/src/Settings.tsx`. No API change, no new dependency.
