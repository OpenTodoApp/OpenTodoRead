## Why

Filing an article takes a menu for each thing: when to read it, its collection, and its category only from its kept page.
The person asked to drag articles to change them.

## What Changes

- With a mouse or a pen, an article dragged from a list shows, over the sidebar, where it can go: the times of Later,
  the collections and the categories of the memory. The maintainer left the choice of the design to the author.
- In the memory a kept thing is dragged onto a category of its tree.
- "Now" in the menu of Later brings back what was put off.

The panel takes the sidebar's place, instead of making targets of its items, because the times and the categories are not
in the sidebar, and a long list of sources would push the collections out of sight.

## Capabilities

### Modified Capabilities

- `reading`: dragging an article to file it.

## Impact

`web/src/reader` and `web/src/memory`. It uses the routes there are, so the API, MCP and `otr` do the same already. No new
dependency.
