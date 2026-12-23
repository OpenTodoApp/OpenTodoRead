## Why

Two things differ from OpenTodo and mislead. Search engines may list the public demo, with its sample articles, beside the
real site. And the image has no `stable`, the tag OpenTodo's guides use for the newest release, while OpenTodo's `latest`
follows main.

## What Changes

- On the demo every answer carries `X-Robots-Tag: noindex, nofollow`, as OpenTodo's does.
- A release also moves `stable`. `latest` stays the newest release, so nothing changes for who follows it.

Out of scope: the guides and templates move to `stable` once a release has published it.

## Impact

- `internal/server/server.go`, `.github/workflows/release.yml`. No setting, no dependency.
