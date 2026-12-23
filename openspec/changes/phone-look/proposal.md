## Why

pixari (2026-12-23): "the web is fine; on a phone Read looks extremely basic and amateur", and asked for a plan, applied.
Looked at side by side with OpenTodo's phone app at 390 px, Read on a phone is the computer's page made narrow: every
row floats flat on white with a coloured dot, the source, the minutes, a green "New" pill and three dots; each screen has
a different head (a logo, a count, a question mark beside the title, a menu); explanations take half of Today; an
article has nine controls in two bars; Sources opens on a management panel.

## What Changes

- Below 1024 px the app takes the look of OpenTodo's phone app: a grey ground, the rows in rounded groups on it, a
  hairline between rows, small labels over the groups, and a large title with a line under it on every screen.
- An article's card on a phone shows the source and when on one quiet line, the title, and two lines of the article.
  "New" is not shown (an unread title is bold); the coloured dot, the label pills and the three dots go. Holding a card
  opens its sheet, as the dots did; swiping still puts it off or skips it.
- pixari's feedback on the first shots: no hint about swiping on the screen, and fewer words in the tab bar, so the
  tab bar shows its four places as icons, whose names a screen reader reads.
- Today: a bar with the menu and the help, the title large, the day under it, then the five in one group; how they were
  chosen, the next in line and the rest are groups below.
- Then, in later steps of this change: the article with one bar, the other screens in the same language, haptics and
  pull to refresh, and the iPhone app opening without a network.

Out of scope: the computer's layout (1024 px and wider) does not change. Advances PLAN.md's phone stage.

## Impact

- `web/src/index.css` (the ground and the group), `web/src/reader/ItemRow.tsx`, `Five.tsx`, `Day.tsx`, `Reader.tsx`.
