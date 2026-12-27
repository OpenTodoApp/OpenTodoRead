# The server is away, and the widget shows all five

## Why

A person tried the Android app with their server behind a VPN that was off (pull request 247, 27 December). Read opened its
copy without saying so, because the browser only knows whether the device has a network, and the menu had lost its pins. In the
widget of four cells by three the fifth article was cut off, while the count included it.

## What Changes

- What the service worker gives from the device is marked as a copy. The page then says that the server does not answer, asks it
  again every 15 seconds, and reads the list again once it does.
- The pins are among what the device keeps.
- The Android widget fits its rows to its height, and again when it is resized.

## Out of scope

The iPhone app, which starts without a server from a picture of the page, and a server that accepts a request and never answers it.
No new route, dependency or step when updating.
