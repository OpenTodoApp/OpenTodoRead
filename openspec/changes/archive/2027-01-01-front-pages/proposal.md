## Why

Today is one page, for everything a person follows. Who cares for a theme, such as their town or their trade, finds it mixed
with the rest, or opens a list of everything that matches. pixari asked on 2027-01-01 for other pages like the home, made by
the person, in the sidebar, each with its own criteria, sources, rules and words, and built anew every day. It is REA-227 in
Factory.

## What Changes

- A person makes front pages: each has what it is about in their words, words to look for or to leave out, and folders,
  collections and sources to draw from. A rule takes part through the collection it fills.
- Each is in the sidebar and holds up to five unread articles a day, chosen when it is first opened, and ends like Today.
- What a page would hold is shown while it is made. A list already open can become one.
- With an AI, a page about something is chosen by it; without one, by meaning and by the signals of Today.
- The API, MCP and `otr` list, read, try, make, change and remove them.

Out of scope: notifications of a page, a page in the phone's tab bar, sharing one, an order set by hand.

## Impact

- `internal/store/fronts.go` (migration 70: `fronts`, `front_picks`), `internal/server/fronts.go`, what Today's choice shares
  with it in `today.go`; `web/src/fronts/`, the sidebar, the command bar. Seven routes, four MCP tools, `otr front`.
