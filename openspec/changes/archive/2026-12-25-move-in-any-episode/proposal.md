# Move in any episode

## Why

Some hosts of podcasts answer with the whole file whatever part of it is asked for, and some do not say how long it is. A
player takes that for a broadcast: the episode plays, and the bar and the skips do nothing.

## What changes

- The server gives the part itself when the host does not: it reads what comes before and lets it go.
- When the host does not say the size, the server reads the episode through once to count it, for at most 15 seconds and
  1 GB, and remembers the size until it stops.
- An MP3 always goes by its one name, `audio/mpeg`, and proxies are told not to change the sound, as a compressed one has
  neither size nor parts.

## Impact

`GET /api/v1/items/{id}/audio` only. A jump far into an episode of such a host waits for what comes before it to be read.
Nothing is kept on the disk. Hosts that give parts are asked as before.
