# The settings inside the app's frame

## Why

On a computer the settings took the whole window: the sidebar and the logo went away, the pane of sections ended before
the page did, "Settings" in the breadcrumb led to the first section, and what a save said followed the person from one
section to the next. The maintainer asked for OpenTodo's way.

## What changes

- The settings are shown beside the app's sidebar; the list of sections and the section scroll on their own.
- `/settings` on a wide screen is their home, as OpenTodo's: every section with what it is for.
- Going into the settings and back slides, as OpenTodo's page transitions.
- What an action says shows for a few seconds at the foot of the window, and only in its section.

## Impact

`web/src` only. The reader stays under the settings, so its place is kept.
