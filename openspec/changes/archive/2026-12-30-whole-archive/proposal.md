## Why

Read keeps the newest 500 articles of a source, and a feed often has only the last ten. A person who finds a good blog
cannot search what it wrote before they followed it. NewsBlur and others bring the whole archive.

## What Changes

- A person can ask for the whole archive of a source. In the background Read goes back through the older pages of its
  feed, or through the site's map and lists of articles when the feed has none, and keeps up to 20,000 articles instead
  of 500.
- What it brings is read already and is nothing new: it does not notify, fill the five, or count as unread.
- The source's card says how many there are, since when, and how many are left; it can be turned off, and goes on after an
  error.
- `POST /api/v1/sources/bulk`, `change_sources` and `otr sources ID -archive on|off` do the same.

## Impact

- Migration 67 (`archives`, `archive_pages`, `items.archive`), `internal/feed`, `internal/sitemap`, `internal/fetch`,
  `internal/store`, `internal/server`, `web/src/sources`, threat model, guide. No new dependency.
- Left out: archives kept by third parties (the Wayback Machine), sites that make their pages with JavaScript only, and
  the older letters of a newsletter.
