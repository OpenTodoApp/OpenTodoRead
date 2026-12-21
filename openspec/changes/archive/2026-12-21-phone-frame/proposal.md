## Why

pixari: "La ui/ux è moderna e superlativa? C'è una Mobile UI come OpenTodo, parzialmente nativa?" On a phone Read is
the computer's page made narrow: the places are in a drawer behind the logo, four rows of chrome come before the first
article, the article's actions are unlabelled icons at the top, out of the thumb's reach. He chose proposal A, "Come
OpenTodo" (`web/src/proposals/mobile.stories.tsx`): OpenTodo's phone frame, made Read's.

## What Changes

- Below 1024 px a floating tab bar, as OpenTodo's (`web/src/app/TabBar.tsx` there): Today (the five and the unread),
  Everything, Memory, Sources, and a round button that asks or searches. The current tab is marked; a dot on Everything
  says there is something unread beyond the five. It hides while an article is open.
- The list's header on a phone keeps at most two rows above the first article: the search field shows only after the
  round button, and the pills (Unread, All, Later, Saved, what is talked about) only away from Today. The five's own
  header is the page's title there.
- The five swipe as the rows do: right for later, left to skip, with words under the finger and a tick; a line under
  the five says so the first times.
- The article on a phone: its actions in a bar at the bottom with their words (Keep, Highlight, Later, Next), a thin
  line at the top that says how far you are, and a swipe from the left edge goes back.
- No server change: every action is the one the list and the article already send, so API, MCP and CLI are unchanged.
