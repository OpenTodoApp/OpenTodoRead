# Follow a site that has no feed

## Why

Some sites worth following publish no feed, and Read stopped at "This page has no feed". The services that turn a page into
a feed work, but another party then learns what a person follows (issue 122).

## What changes

- A page without a feed gives, in the preview, the lists of links on it that may be its articles, the most likely first. The
  person sees the articles, chooses another part when they are not the right ones, and follows the page by that part.
- New links of the part become articles, read whole from their own page like any other.
- When the page changes shape, the list is found again by the articles already seen in it; otherwise the source fails and
  says why.
- A page is asked every three hours unless the person chose otherwise for it.
- A feed that a page only links in its text is found and preferred to the page.
- The same on the API, MCP (`follow_source`, new, and `preview_source`), `otr preview` and `otr add -list`. OPML keeps it.

Tried on 19 real sites, with and without a feed.

## Out of scope

Pages that are empty until their scripts run, pages behind a sign-in, lists over many pages, and bridge or anti-blocking
services (the maintainer chose not to support them).

## Impact

Advances the inputs of PLAN.md. Migration 31 adds `sources.list` and `page_links`. `github.com/andybalholm/cascadia` (BSD-2,
no network) becomes a direct dependency; it was in the binary already, through go-readability. `POST /sources/preview`
answers 200 with `lists` where it answered 422 `no_feed`; `POST /sources` for such a page without `list` answers 422
`only_page`.
