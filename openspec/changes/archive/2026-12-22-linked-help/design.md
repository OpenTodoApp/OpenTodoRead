## Decisions

- **Markdown in `docs/guide`, read by the build.** OpenTodo generates a help bundle from its docs with a script; Read's
  guide is small, so Vite takes the files as text and the app's own light Markdown draws them. No generated file.
- **Links only for the guide.** `Markdown` still drops links unless it is given how to draw them, which only the panel
  does: a summary steered by an article still links nowhere.
- **Both languages, one shape.** A test compares headings, lists and links of the two, and the list of pages in the
  README, the files and the app.
- **Over the screen, not a new tab.** A dialog at the right, as OpenTodo's HelpPanel, so a half-filled form stays. Its
  header leads to the list of pages and to the same page on the website.
- **After the title, always.** Not at the end of the header, where the actions are and change from screen to screen.

## Screens

The panel's one action is reading: 30rem wide at 1280 px, the whole screen at 390 px. The empty page of routes keeps its
one field as the main action; the example is under it.
