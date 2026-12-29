## Why

Articles are edited after they come out: a number is put right, a title turned around, a paragraph taken out. Read put the
new text over the old one, so nobody could tell. The maintainer asked to see what changed, old words against new
(2026-12-29); NewsBlur and Inoreader have it.

## What Changes

- Read keeps what an article said before an edit of its feed, up to ten versions: the first and the last ones.
- An article read from its page is looked at again once, a day after, if the person opened, kept or put it off, and at once
  when its feed changes.
- Under the facts of an edited article a line says when, and opens the changed paragraphs, the words that went struck
  through and those that came underlined. An article that changed after the person was at it says **Edited** in the lists.
- The same on the API, MCP and `otr`.

## Impact

- `internal/diff` (new, no dependency), `internal/store/edits.go`, migration 64, `internal/server/changes.go`,
  `internal/server/pages.go`; `web/src/reader/Edits.tsx`.
- What only counts something (comments, points) and a feed that begins to give whole articles are no edits.
- An edit does not make an article unread. Left out: edits from before this version, which were never kept; what is said in
  episodes; a notice when an article changes.
