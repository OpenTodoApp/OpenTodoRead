# Design

The container (`Reader.tsx`) loads and changes data; every piece in `web/src/reader/` only draws what it is given and
calls back: `ListHeader`, `Pills`, `ItemRow`, `ArticleView`, `AnswerPanel`, `SourcesMenu`, `Drawer`, `Dialog`. So
each has a story with fixed data (`proposals/api-fixtures.ts`, at a fixed time), and the visual baselines catch a
change to any of them.

The menu is a `<dialog>` opened as a modal, from the left: Escape and the scrim close it, and focus stays inside.
Choosing a place in it closes it.

The pills keep the source, folder or label chosen in the menu when they switch between to read, all and saved; what
is talked about is across every source.
