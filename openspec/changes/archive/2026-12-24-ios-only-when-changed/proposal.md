# A release sends the iPhone app only when it changed

## Why

The pages of the iPhone app come from the person's server, so most releases do not change the app. A tag still built it
again and submitted it, which takes an earlier version out of Apple's queue to put the same app at its end, and may
revoke the certificate that signed it.

## What changes

- `scripts/release/ios-changed.sh` compares `mobile/ios`, but for its store texts, with the last final release.
- `release.yml` skips the TestFlight job when nothing changed, and says so. **Actions, iOS TestFlight** still sends any
  tag by hand.

## Impact

`release.yml`, `mobile/README.md`. A release whose iPhone job failed is sent again by hand, not by the next tag.
