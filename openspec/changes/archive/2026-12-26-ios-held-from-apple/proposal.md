# A release can leave the iPhone app out

## Why

A tag whose iPhone app changed withdraws the version waiting at Apple and takes its place at the end of the queue. The
0.8.0 changes the app while Apple has the 0.6.0 and the answers to its questions.

## What changes

- `scripts/release/held-from-apple` names the tags that send nothing to Apple, each with its reason.
- `scripts/release/ios-changed.sh` says false for them, and compares the next release with the last one not held, so the
  changes they left out are sent then.

## Impact

`mobile/README.md`. A held release can still be sent by hand with **Actions, iOS TestFlight**.
