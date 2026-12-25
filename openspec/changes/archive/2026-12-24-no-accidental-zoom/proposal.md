# The page does not zoom by accident

## Why

On a phone Read often zooms while it is used. Its fields have text of 13 px, and Safari on iOS, the iPhone app included,
zooms the page into any field under 16 px and leaves it zoomed. A pinch by accident does the same, and nothing on the
screen says how to come back.

## What changes

- Fields have at least 16 px on touch screens, with OpenTodo's rule (its change `touch-field-text`), and a check over the workbench.
- "Zoom with two fingers" in Settings › Appearance, a choice of the device, as OpenTodo's "Allow pinch zoom". Unlike there, it
  starts off where Read is an app, and on in a browser, where people expect it (WCAG 1.4.4).
- The Android app lets the page decide, in its next version: until now it never zoomed.

## Impact

Web only for the iPhone: no new version of the app. No route, no data on the server.
