## Why

Issue #60: on a large monitor the list feels narrow while the article takes a lot of space. The person asks to change
the width of the three columns, to hide some of them, and to have the choice remembered.

## What Changes

- The sidebar and the article get a drag edge, OpenTodo's: also with the keyboard and with a click.
- The sidebar folds to a strip of icons with OpenTodo's round button on its edge, or `[`.
- One column at a time, with a button or `]`: the list has the window, an open article takes its place.
- The choice is kept on the device, as in OpenTodo: it is about its screen. It is not in the API, MCP or `otr`.
- At 1024 px the three columns no longer add up to more than the window.

No new design: each piece is OpenTodo's (`SidebarResizer`, `SidebarEdgeToggle`, the task panel's handle), and one
column at a time is what a phone already does.
