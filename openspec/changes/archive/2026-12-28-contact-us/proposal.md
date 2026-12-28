## Why

Google Play rejected the Android app on 2026-12-28: a news app has to say, on its website and inside the app, how to
reach its makers, in a place named as such. In Read the address was only behind "Something isn't working".

## What Changes

- The page of who is not signed in ends with "Contact us" and the project's address.
- Settings › About starts its help with "Contact us" and the address.
- The first screen of the Android app has "Contact us", before any server is chosen.

## Impact

- `web/src/Gate.tsx`, `web/src/settings/About.tsx`, `SetupActivity.kt`, the store's notes, the guide.
- No route, no stored data, nothing sent: links a person follows.
- Out of scope: the iPhone app's first screen, whose version Apple is reviewing.
