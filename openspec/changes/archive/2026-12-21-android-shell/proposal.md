## Why

pixari asked for a phone app "like OpenTodo, partly native". The web app now has a phone frame (tab bar, swipes,
offline copy, share target), but on Android it only lives in a browser tab: no icon of its own, no place in the share
menu without installing the PWA, and the system Back gesture leaves the app instead of closing an article.

## What Changes

- A thin Android app in `mobile/android/`, built like OpenTodo's shell: Kotlin, platform APIs and AndroidX only, no
  third-party libraries. It asks once for the address of the person's Read server, checks `/api/v1/status`, then shows
  that server's web app in a WebView. The web app stays the engine: no reading logic in Kotlin.
- Only the server's own origin opens inside the app; every other link opens in the browser.
- Sharing text or a link to Read opens the web app's `/share` sheet.
- Back closes an open article (the web app adds a history step per opened article), then leaves the app.
- When the server can't be reached, a native page offers "Try again" and "Change server". A launcher shortcut changes
  the server.
- CI builds, lints and tests it and keeps the debug APK as an artifact. Not yet: signed releases, Play/F-Droid, iOS.

## Capabilities

### New Capabilities
- `phone-app`: the Android app that wraps a person's Read server.

### Modified Capabilities

## Impact

`mobile/android/` (new), `web/src/Reader.tsx` (history step for an opened article), `.github/workflows/ci.yml` (job
`android`), `Makefile` (`make android`), `mobile/README.md`. No server or API change.
