## Decisions

- **Cards hold what they said when laid.** Title, source, address and the highlight's words are copied to the card. A table is work
  of the person: it cannot lose its sentences because a feed changed or a highlight went.
- **Groups are found, not made.** Cards that lie close, or are linked, are a group (`internal/tabletop`). That gives the list on a phone, the draft and
  what an agent reads, without asking the person to make boxes. A heading takes what lies under it.
- **One change, one request.** The app changes the screen at once and sends, half a second later, all that changed
  (`PATCH /tables/{id}`: cards, links, name, text). What the server did not get is sent again. Undo is the opposite change, made in the browser, so
  it needs nothing from the server. Cards taken off stay thirty days in the database for it.
- **The text is numbered.** Two devices that write the same text: the second is refused (`page_changed`) and the person chooses. Cards need no such
  thing: the last place wins.
- **Close and in order by vectors** the server has already for search by meaning. No model is asked. Without a vector a card stays with what it was near.
- **The space is the page's own elements, moved by one transform**, not a canvas: the words are selectable by a screen reader, scale with the text
  size, and use the same tokens in every theme. At most 400 cards on a table, 200 tables.
- **No new dependency**: pan, pinch and lines are about 300 lines.

## Screens

- **A table**, at 1280 px: the space, with one bar at its foot for what can be added or done with what is chosen; what to add on the left and the text
  on the right, both only when asked. Its main action is **Add**, open by itself on an empty table.
- At 390 px: Cards, Table and Text, one at a time. Cards is first: a list needs one finger. An empty one is the list of what could be laid.
- **The tables**: each drawn small, by its own cards. Main action: **New table**.

## Risks

- It could feel like Routes. So nothing is ever asked: no goal, no order, no name. A table without a name is called by what is on it.
- It could be a second place to file things. So what is laid stays where it was, and the sidebar lists no single table.
