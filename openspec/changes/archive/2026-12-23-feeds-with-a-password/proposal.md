# Follow feeds that need a name and password

## Why

Some feeds are closed with a name and a password: a paid podcast, a company's blog, a private server's updates. Read refused
an address that carries them, so these feeds could not be followed (issue 125).

## What changes

- When a site asks for a name and a password (HTTP Basic), adding it says which site asks and where to write them.
- They are kept with the other secrets, outside the database, sent to that site only, and never answered, logged or exported.
- The pages, images and sound of the source's articles on the same site use them too.
- A source whose site does not accept them any more says that, and takes new ones on its card.
- The same on the API, MCP (`set_source_login`, `login` in `follow_source` and `preview_source`) and `otr -login`.

## Out of scope

Signing in through a web page, cookies, paywalls, Digest and other ways of asking, custom headers, and names and passwords
inside an imported OPML file (such an address is skipped and counted, as before).

## Impact

Advances the inputs of PLAN.md. No migration: the new file is `<data>/secrets/sources.json`, which backups include.
`golang.org/x/term` (BSD-3, no network, about 10 KB, by the Go team) becomes a dependency of `otr` alone, to type a password unseen.
