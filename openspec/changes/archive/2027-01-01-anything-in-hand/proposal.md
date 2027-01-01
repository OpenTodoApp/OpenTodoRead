## Why

pixari, 2027-01-01: more organising, reading and "aggiungere fonti" (adding sources), made AAA+. What a person has in hand when they want to
follow something is seldom the address of a blog: it is a video, an article, a profile, a link of their old reader, a list a friend sent. Of
109 such addresses tried on real sites, 37 led to nothing, among them every video, and some led to the wrong thing: a link of Feedly gave
Feedly's own blog, an article of a magazine its comments.

## What Changes

- An address is taken for what it means: a video is its channel, an article its blog, a page of another reader the feed inside it, a page of a
  project its releases. `feed:` and `podcast:` addresses and `r/name` work.
- A network that gives no feed (X, Instagram, Facebook, TikTok, LinkedIn, Threads, Spotify, Twitch, Patreon) is said to, by name, instead of "no feed";
  from there the web can be searched for the same name, with the person's own engine.
- A feed whose server does not answer at the moment can be followed all the same.
- Ten subjects, each with a few sources chosen by hand, to start from.
- Many at once: paste a list, a text with links or a whole file (OPML, the lists of Mastodon and YouTube, bookmarks) in the one field. Each is
  looked at and shown as it is found, and those ticked are followed together.

## Impact

- `internal/feed`, `internal/fetch`, `internal/server` (two routes, signed in), `otr preview` and `otr add` with many addresses or a file,
  MCP `preview_sources` and `follow_sources`. `AddSource` and the first screen. No stored data changes. Advances "Sources" of PLAN.md.
- Out of scope: reading closed networks by scraping them, or through a third party's bridge.
