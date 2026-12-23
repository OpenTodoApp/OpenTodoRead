## Decisions

- **Size and width are the device's**, as the columns are: they are about its screen and who holds it. So they are not on
  the API, MCP or `otr`. The order is about the source, so it is on the server.
- **Only what is read grows**: the text, its title (half as much, or long words would not fit a phone), the summary and
  the quotes. The frame keeps its size, so nothing in it is cut at the largest.
- **OpenTodo's four sizes** (100, 112.5, 125 and 150%), stepped by two buttons: a row of names would not fit the menu.
- **Choosing a width gives the article's column its usual room back**, or a wider text would not show in a column the
  person had dragged narrow. Dragging it after still wins.
- **The order remembered is asked for** (`order=chosen`), never applied by itself: a script that reads the latest of a
  source must not start from the oldest because of a button in the app.
- **A folder's order is its own**, not its sources': it is one list. Folders are only names on sources, so theirs is in a
  small table.
- **Today keeps its order**: the five are chosen, not dated.

The button is in the header's row of icons, and the menu in the article's bar, at 390 and 1280 px.
