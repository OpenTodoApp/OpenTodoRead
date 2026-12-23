## Why

Read has one light and one dark look, chosen by the device. OpenTodo has themes, and the maintainer asked for them here
too, if possible the very same (2026-12-23). Read already uses OpenTodo's tokens under the same names, so the same theme
documents can colour it.

## What Changes

- Settings › Appearance: the mode (system, light, dark), a theme for light and one for dark, from OpenTodo's sixteen.
- Themes of one's own: a theme file exported from OpenTodo, a pasted theme link or text, or "Open in" from the library
  on open-todo.app (`/theme#t=…`, the address OpenTodo has).
- The choice is on the server, so it follows the person to every device, and is on the API, MCP and `otr theme`.
- OpenTodo's own code reads, checks and derives themes: its theme kit, copied by `scripts/sync-themes.mjs`.

## Out of scope

- The theme editor and the import of VS Code themes: a theme is made in OpenTodo and brought here.
- Taking the choice from a linked OpenTodo: its API does not give the person's themes.
- `titleWeight` and `groupTint`, which are about task rows. They are kept in the document and change nothing here.

## Impact

- PLAN.md: the reading stage, look and feel. Database: migration 28 adds columns and a table; no step when updating.
- No dependency. The kit and the documents load only when a theme is chosen or Appearance is opened.
