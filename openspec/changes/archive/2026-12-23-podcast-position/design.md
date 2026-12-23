## Context

`policyCSP` starts from `default-src 'none'` and has no `media-src`, so the `<audio>` with the podcast's address never
loaded. Opening `media-src` to any https address would be one word, and would break what the app promises: images go
through the server so that no source sees who reads.

## Decisions

- **Through the server, by article.** The route takes an article's id, never an address, so it cannot be used as an open
  proxy and needs no signature. `outbound.Client.Open` has the rules of `Get` (addresses checked at every redirect, the
  owner's proxy for the sources that use it) without its limits of time and size, because an episode is long and played
  slowly. Nothing is kept on disk: `Range` goes to the podcast's server and its partial answer comes back.
- **Only sound.** The answer is refused unless it says it is sound (or says nothing useful, and the feed does), and
  carries its own sandboxed policy.
- **Closed on the demo.** A public server that streams hours of sound to anyone is a cost and an abuse. The demo shows no
  player; it follows no podcast.
- **The position is state of the article**, beside read and later: seconds, and when. The last device to write wins:
  one person listens on one device at a time, and anything smarter would need clocks.
- **The end** is the last 30 seconds, or the last twentieth of an episode shorter than ten minutes: who stops during the
  goodbyes has heard it. The server decides, so every client agrees.
- **The length** is what the feed says (`itunes:duration`, JSON Feed's `duration_in_seconds`) until a player measures it.
- **The address of an episode can change** without its text changing (hosts sign them for some days), so it is now
  updated at each fetch even when the text is the same.
