## Why

pixari (2026-12-23): "the Read app must be perfect, as good as OpenTodo's". Measured against OpenTodo's shells
(`mobile/AUDIT.md` there), Read's apps still give themselves away as a web page in a frame: a file the app saves
(OPML, the memory's export, a backup, a theme) does nothing; a long press on a link opens Safari's preview; Android
flashes a grey box on every tap; the page bounces and pulls past its end. And the spec still says a release never goes
to App Store review, which PR 148 changed at pixari's request.

## What Changes

- Saving a file works in both apps: what the server sends as an attachment, and on iPhone what the page makes itself,
  goes to the system's save sheet. Only the person's own server can start one.
- No link previews on a long press in the iPhone app; no grey tap highlight, no callout on the app's own controls, and
  no rubber band past the page's end, on both phones. Text in an article can still be selected and copied.
- The release requirement says what the release does now: a final tag goes to App Store review by itself.

## Impact

- `mobile/ios/Read/` (Downloads.swift, ShellView.swift), `mobile/android/.../MainActivity.kt` and a small saver.
- `web/src/index.css`: touch rules.
- Spec `phone-app`.
