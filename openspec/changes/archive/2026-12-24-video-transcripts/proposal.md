## Why

Much of what a person follows is said in videos, which take an hour to watch, cannot be searched and cannot be highlighted. Since 2025
YouTube gives captions only to a browser that is on the page, and refuses servers: a server that asks for them breaks, or poses as a
person.

## What Changes

- The browser extension sends the transcript YouTube shows the person, with the page they save. The API, MCP and `otr` take one too.
- The page of a video is an article with its player, loaded from YouTube only when pressed. A paragraph of the transcript plays from its time.
- A video by its address alone has its title, channel and picture.

Out of scope: asking YouTube for captions from the server, following the words while the video plays (it needs YouTube's script or a protocol
it does not document), writing the words of a video from its sound, other video sites.

## Impact

`extension/video.js`, `internal/content/video.go`, `internal/server/save.go`, `web/src/reader/Video.tsx`; `frame-src` in the content
security policy; the Android app lets a frame load. No migration, no new dependency.
