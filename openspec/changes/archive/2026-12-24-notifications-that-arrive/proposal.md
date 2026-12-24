## Why

The first test with a real push service never showed, and the page said "Sent: it should arrive in a moment". The page
knew only that the service took the message. Tried here with Chromium and Google's service, a message is taken with 201
and lost when the browser's channel to Google is closed: nobody was told. Also, a computer keeps a notification in its
list for days, and a new one with the same tag replaces it without showing.

## What Changes

- A test counts as arrived only when the service worker has shown it and told the page.
- One that is refused or lost is tried once more at a new address of the browser, then the page says which it was.
- A watcher's notification that replaces one of an hour ago or more is shown as new, where the browser can.

## Capabilities

### Modified Capabilities

- `watchers`: what a test says, and when a notification replaces another quietly.

## Impact

`web/public/sw.js`, `web/src/notify`, Settings › Notifications. No route, no migration, no dependency.
