# Design

## Copy, do not import

OpenTodo's stylesheet is the source; Read copies the token blocks it needs (no accent themes, high contrast or
charts yet) so that the two apps look like one family. A token added in OpenTodo is copied over by hand.

## Proposals

`web/src/proposals/reader-look.stories.tsx`:

- **A · Precisione**: OpenTodo's language. The sidebar on the canvas, one inset surface with the list and the
  article, hairlines, a source's colour as a dot; the list opens with a date line and a briefing sentence, as
  OpenTodo's Today. On the phone, OpenTodo's phone screens: a large title, one card per group, a floating tab bar
  with the main action beside it (story "A · Precisione, articolo sul telefono" for an article).
- **B · Edizione**: a front page that ends. The lead story large, the rest by weight, what is talked about in a
  strip, and a last line that says the edition is done.
- **C · Quiete**: two columns as in Notes. Filters and topics as pills above the list, sources behind a menu, the
  article in large type.
