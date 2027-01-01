## Why

The pictures of an article could only be seen as wide as its text. The thumbnails of Wikipedia stayed thumbnails, a gallery of forty pictures
was forty pictures one under the other, large photographs of NASA and of museums did not come, and one that did not come left its
description as a wall of linked words.

## What Changes

- A picture, pressed, is shown alone over everything, as large as the window, and one goes through all of them from there.
- The larger copy of a picture is used when its page has one.
- A gallery is a grid.
- A picture that does not come says its words quietly.

## Impact

- `internal/content/tidy.go`, `web/src/rich/PictureViewer.tsx`, `pictures.ts`, `dress.ts`, `Prose`. A picture of up to 25 MB goes through the
  server, where 10 was the most. No new route.
