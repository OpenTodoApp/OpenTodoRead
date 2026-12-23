## Why

pixari wants Read in the Apple and Google stores, partly native like OpenTodo's apps. The Android app exists but has
no signed build, no way to Google Play, nothing a browser tab could not do but sharing, and a reviewer cannot get in
without a server.

## What Changes

- The bridge, version 1: the page tells the app today's five and when the person signs out (`web/src/appShell.ts`);
  only the saved server's main frame reaches it.
- A home-screen widget "Your five": the five, how many are left, each opening its article (`/?item=ID`).
- "Try the demo" on the first screen, which is also how store reviewers get in.
- Release: the tag signs the APK and the AAB (key in the `signing` environment), attaches them to the release, and
  uploads the AAB to Google Play's internal track (service account in `release`). Without secrets, warnings.
- Store texts: listing, data safety, review access (`mobile/android/store/`).

## Capabilities

### New Capabilities

### Modified Capabilities
- `phone-app`: the widget, the demo, the bridge, signed releases.

## Impact

`web/src/appShell.ts`, `Reader.tsx`, `App.tsx`; `mobile/android` (Bridge, Today, TodayWidget, Setup, gradle signing,
androidx.webkit); `release.yml` jobs `android` and `play`; `scripts/release/play-upload.mjs` (from OpenTodo). No server
or API change.
