## Why

A podcast's episode has a player in its article, but in a browser it plays nothing: the app's content policy allows no
sound, from the podcast's server or any other. And if it did play, leaving the article would lose the place (issue 126).

## What Changes

- An episode plays, and its sound comes through the person's own server, as images do, so the podcast's host and its
  trackers do not learn who listens, when or up to where.
- Read remembers where a person stopped in each episode and goes on from there, on any of their devices.
- An episode heard to the end is read, and starts from the beginning the next time.
- An episode says how long it is, when its feed does.
- The same on the API, MCP and `otr listen`: what is half heard, and where each one continues.

This advances stage 5 of PLAN.md (podcasts). Out of scope, for a second change: a player that goes on while the person
reads something else, skipping, speed and the lock screen, whose look the maintainer chooses first
(`Proposals/podcast`). Also out: episodes without a network, transcripts, video.

## Impact

- `GET /api/v1/items/{id}/audio`, closed on the demo; `position`, `duration` and `finished` in
  `PATCH /api/v1/items/{id}`; `show=listening` in `GET /api/v1/items`; `duration`, `position` and `listenedAt` in an
  article; the MCP tool `set_episode_position`; `otr listen`.
- `media-src 'self'` in the content policy. The service worker leaves the sound alone.
- A migration that adds three columns. No dependency.
