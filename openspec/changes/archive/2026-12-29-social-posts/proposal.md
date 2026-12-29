## Why

Issue #172: an account of Bluesky or Mastodon is followed through the feed its network writes, which has every post of a thread as an
article of its own, says only "contains quote post" for a quote, and names no picture's description. And who arrives from there follows
hundreds of people, to add one by one.

## What Changes

- The posts of such an account come from the network's own public answers: a thread is one article, a quoted post is inside, pictures,
  links, polls and content warnings are shown.
- A feed that somebody made on Bluesky can be followed by the address of its page.
- The accounts that an account follows can be followed in one go, chosen from a list; so can the file that Mastodon and YouTube give.
- The same on the API, MCP and `otr`.

## Impact

- `internal/social` (new), `internal/fetch/social.go`, `internal/server/follows.go`, `web/src/sources/Follows.tsx`. No migration.
- Outbound: `public.api.bsky.app` when a source is on Bluesky, and the account's own server for Mastodon.
- Left out: reposts and answers to others, which the networks' feeds leave out too; signing in to a network; a layout for short posts.
