## Why

pixari (2026-12-24): perhaps the sidebar should have an accent, perhaps the person should choose it, surely it is part of
the themes. The sidebar takes the theme's accent since `sidebar-depth`; this lets the person choose it.

## What Changes

- Under the themes, one row: the theme's accent, or one of OpenTodo's nine. It holds in every theme, light and dark.
- OpenTodo's own code works the whole family out from the colour, readable on the theme's surfaces.
- The API, MCP and `otr theme` take any colour.

In OpenTodo the accent belongs to its own two looks only, and another theme brings its own. Here it holds in all: one choice, with nothing that goes grey when the theme changes. Out of scope: a colour picker in the app, and an accent for each side.

## Impact

`accent` in `/api/v1/appearance`, `set_appearance` and `otr theme`; a migration with one column of the owner.
