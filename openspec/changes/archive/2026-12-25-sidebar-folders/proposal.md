# Folders in the sidebar, for who wants them

## Why

Until 0.6.0 the sidebar's folders opened to show each source with its unread count. The calm sidebar of 0.7.0 took them away for
everyone, and a person who follows many sources asked where they went: it was their quick way to see where something is new.
The maintainer chose to bring them back as an option that is off.

## What Changes

- **Folders, sources and unread counts**, a switch in Settings › Appearance, off at first and the same on every device. On, the sidebar has,
  under what is pinned, every folder with how many articles are unread in it; it opens to its sources, each with its own count, and
  the sources in no folder follow.
- The API, MCP and `otr` read and change it with the rest of the appearance.
- Off, nothing changes.

## Out of scope

Counts beside the five places, collections or watchers; hiding what has nothing unread; moving a source by dragging it in the sidebar.
It advances the reader's stage of PLAN.md. No new dependency, no new route, no step when updating.
