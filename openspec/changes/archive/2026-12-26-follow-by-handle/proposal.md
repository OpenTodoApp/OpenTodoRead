# Follow an account by its name

## Why

Issue 172 asks to follow people on Mastodon and Bluesky. The address of their page works already, because it names a feed. Their
name, which is what people share, did not: `@name@server` was read as a server with a user name to sign in with.

## What Changes

- `@name@server` and `@name.bsky.social` are taken wherever an address of a source is, in the app, the API, MCP and `otr`.
- The server of a Mastodon account is asked where the account's page is (WebFinger), as its name often differs from the server's.

## Out of scope

Threads joined into one, reposts told apart, importing who one follows: they need each network's own API. No new dependency, route or
step when updating.
