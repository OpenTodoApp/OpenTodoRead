## Why

pixari (2026-12-24): the sidebar has no depth, all its text has one colour, and many icons do not say what they do when
the pointer is on them.

## What Changes

- The sidebar is a column a step behind the content, with a trace of the theme's accent, and the content is one sheet
  laid on it, as in OpenTodo. Chosen among three proposals (`Proposals/sidebar-depth`).
- The names have tones: the current place on the accent, the places, what has something unread, the rest. The person's
  own folders, watchers and collections have the hue of their name on their icon.
- Every control that is only an icon shows its name, and its key if it has one, under the pointer or from the keyboard.

Out of scope: choosing the accent, which is its own change; OpenTodo's themes, which stay copies.

## Impact

`Sheet` and `Tips` in `web/src/ui`; the tokens `sidebar`, `sidebar-current` and `quiet`, worked out from the theme's own.
Nothing changes on the server, the API, MCP or `otr`.
