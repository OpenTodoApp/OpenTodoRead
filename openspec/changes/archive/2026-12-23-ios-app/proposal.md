## Why

pixari wants Read in the App Store too, partly native like OpenTodo's iPhone app. Apple refuses an app that is only a
website in a frame, so the app brings what a browser tab cannot: a share extension, a widget and native setup.

## What Changes

- `mobile/ios`: a Swift/SwiftUI app (XcodeGen `project.yml`, Apple frameworks only, iOS 17+) with the same first screen,
  demo, origin lock and unreachable page as the Android app; the bridge as the `readApp` message handler, main frame of
  the saved origin only.
- A share extension that opens the web app's share sheet, and a WidgetKit widget "Your five" in three sizes.
- CI job `ios` on macOS (`make ios`, `make ios-archive`); TestFlight upload after every release, ported from OpenTodo
  (`ios-testflight.yml`, `ios-register-ids.yml`, `scripts/release/appstore.mjs`, `ios-testflight.sh`), never submitted
  for review from the release.
- Store texts (`mobile/ios/store/`), the guide page "Read on your phone".

## Capabilities

### New Capabilities

### Modified Capabilities
- `phone-app`: an iPhone app with the same rules, its share extension and widget, TestFlight.

## Impact

`mobile/ios/` (new), `Makefile`, `ci.yml`, `release.yml`, two new workflows, `scripts/release/` (appstore.mjs and its
tests, ios-testflight.sh), `docs/guide/phone.md`. No server or API change.
