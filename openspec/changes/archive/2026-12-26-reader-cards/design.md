# Design

- **The card is `Piece`**, the one of Today and Explore, in its small size; the grid is Explore's: `grid gap-x-12 gap-y-8 lg:grid-cols-2`, one column below 1024 px.
- **The list keeps its state**: the same `shown` articles, `list.more()`, the pause of the five, the empty list, `deciding(item)` (the ring on the card the keys are on, folding away after a decision, the drag), `onCorrect` and the open article. Only what draws each article changes: `ItemRow` or `Piece`.
- **`Piece` learns `active`** (the article open beside the list), set as `aria-current` on its title, as a row has.
- **The toggle** sits with the list's other buttons in `ListHeader`. Its label is in English and Italian; `aria-pressed` says cards are on; its icon is the grid when the list is rows and the list when it is cards. A new `layout-grid` icon joins the Lucide set (`ui/icons.ts`, ISC).
- **Kept on the device** in `localStorage` (`otr.cards`), in a small `useCards` beside `useColumns`, read at start and written on change; a browser that refuses storage keeps it until the app closes.
- **The screen**: the list's one main action is unchanged — open an article. At 390 px the cards take one column with the header's buttons above, the grid button visible; at 1280 px two columns with the gap of Explore. Light and dark follow the theme as today.
- No new dependency.
