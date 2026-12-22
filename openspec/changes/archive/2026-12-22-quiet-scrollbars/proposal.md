## Why

Where the system draws scrollbars all the time, the sidebar and the list showed the browser's thick grey one. The
maintainer found them very ugly (2026-12-22). OpenTodo has a thin one in the theme's colours.

## What Changes

- Every scroller in the app has OpenTodo's thin scrollbar, without a track, in light and dark.
- The sidebar keeps the scrollbar's room, so opening a folder moves nothing; its strip of icons shows none.

## Impact

- `web/src/index.css`, `web/src/reader/Sidebar.tsx`. No dependency.
