## Why

Some sites send a feed whole and then more bytes after the end of its gzip data (seen on `https://www.test.de/rss/alles`, from its
cache). Browsers, `curl` and `gunzip` ignore them; Go's HTTP client refuses the whole answer with `gzip: invalid header`, which
also tells the owner nothing about what came.

## What Changes

- `outbound.Client.Get` unpacks gzip itself: what passes its checksum is read, and what follows is ignored.
- An answer that cannot be unpacked is asked for once more without compression.
- When that fails too, the error says how many bytes came, of what type and how they start.

Out of scope: other compressions, which Read does not ask for, and requests to the services the owner connected.

## Impact

`internal/outbound`: every page, feed and image Read fetches. No new dependency, route or setting.
