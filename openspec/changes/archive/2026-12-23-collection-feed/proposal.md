## Why

A person fills a collection by hand, with rules or with the AI, but what is in it stays in Read (issue 130). It cannot
feed another reader, a website, a home automation or a friend. The API with a token does not help: feed readers do not
speak it, and a token opens everything.

## What Changes

- A collection can be shared as an Atom feed, at a secret address. It is off until the person turns it on, for that
  collection alone.
- The feed carries each article's title, source, author, link and a line or two of its text. The article belongs to who wrote it, so
  the feed sends people there. The person can choose whole articles instead, for a reader of their own.
- Turning it off ends the address at once; a new address can be made, which ends the old one.
- Never in it: newsletters from the mailbox (they were sent to one person, with their personal links), a podcast's audio
  address (it may hold the subscriber's key), the names the person gave their sources, notes, highlights, summaries by
  the AI, what was read.
- What was put in the collection last comes first, even when it is an old article: a feed reader looks at the top.
- The same on the API, MCP and `otr share`.

Out of scope: sharing a source, a folder, the memory or a route; a public page to read a collection; a password on the
feed; telling who reads it. It advances "the sources are yours: no lock-in" of PLAN.md.

## Impact

- `GET`, `PUT` and `DELETE /api/v1/labels/{label}/feed`, `POST /api/v1/labels/{label}/feed/renew`, and
  `GET /feed/{address}`, the one new route anyone can call. All closed on the public demo.
- The MCP tools `collection_feed` and `share_collection`; `otr share`.
- A migration: which collections are shared, and when an article was put in a collection.
- No dependency, and no outbound request.
