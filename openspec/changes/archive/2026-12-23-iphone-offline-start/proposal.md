## Why

Read on an Android phone and in a browser opens without a network from its service worker (phone-offline). The iPhone
app cannot have one: WebKit gives a service worker only to an app-bound domain, and declaring one closes the bridge on
every other server. So on a train the iPhone app showed "Read can't be reached" instead of what the person was reading.
Step 5 of `phone-look`.

## What Changes

- The iPhone app keeps a copy of the page it showed (a web archive), when it leaves the screen and when the page tells
  it today's five, and shows that copy, without its scripts, when the server does not answer, with a note and "Try
  again" at the bottom.
- The copy stays in the app's own caches with complete file protection, and is removed on signing out and on changing
  server.

## Impact

- `mobile/ios/Read/Snapshot.swift` (new), `ShellView.swift`, `ReadApp.swift`, the words in `Shared/*.lproj`.
