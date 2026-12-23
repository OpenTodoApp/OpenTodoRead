## Same documents, same code

OpenTodo builds its theme code into one file for tools (`theme-kit.mjs`). Read copies that file, the sixteen documents,
the catalogue, the credits and the shared examples from a checkout of OpenTodo with `node scripts/sync-themes.mjs PATH`;
nothing there is edited by hand. The server's validator is OpenTodo's `internal/themes`, checked against the same
examples. A file refused by one is refused by both, with the same code.

## Applying

The kit gives every colour of a theme. The app writes them as `--ot-*` properties on the page's root through the CSSOM,
which the strict policy (`style-src 'self'`) allows, so no style element and no looser policy. Corners, typeface and list
size are properties too. The values are kept on the device, and `appearance.js`, a small file before everything else,
applies them before the first paint and again when the device turns dark. It is the one place that applies a theme; the
app calls it. A theme is derived in a worker, once for each device and version of the app.

## Choices

`builtin:<id>` or `user:<id>`, as OpenTodo stores them; empty is OpenTodo's own look. Unlike OpenTodo a theme of one's own
cannot be edited, so it is only added or removed, and the same theme added twice is kept once. At most 20.

## Screen

One main action: choosing a card. 1280 px: three cards a row; 390 px: two. With the mode System, the two lists
share the place with a switch, as in OpenTodo, which says By day and At night so that it is not taken for the mode. The
pair, the credits, Export and Remove are one line under the cards.
