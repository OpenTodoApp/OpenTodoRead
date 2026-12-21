## Why

Finding L6 of the architecture review: every view of an article fetched its images again from their sites: slower,
and each site saw the server again.

## What Changes

- The image route keeps what it fetched in `<data>/cache/images`, at most 256 MB, least recently used out first.

## Impact

`internal/server` (imagecache.go, the image route), threat model.
