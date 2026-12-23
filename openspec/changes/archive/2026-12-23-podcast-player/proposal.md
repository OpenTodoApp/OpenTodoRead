## Why

Read now plays an episode and remembers where the person stopped, but only on the episode's own page: opening another
article stops the sound. People listen to a podcast while they do something else, reading included (issue 126).

## What Changes

- An episode goes on while the person reads, on every page and in the settings, with a small player to pause it, skip
  and return to it. Its look was drawn in three ways in `Proposals/podcast`.
- Skip back 15 seconds and ahead 30, and a choice of speed that the device keeps.
- The lock screen, the keyboard's media keys and the headphones move it, where the browser lets them.
- When the app opens, the last episode half heard is in the player, still, to go on with one press.
- Lists say how long an episode is, or how much is left, in place of the minutes to read its notes.

Out of scope: a queue, episodes without a network, chapters, transcripts, a native player in the phone apps.

## Impact

- The app only: no route, no migration, no dependency. The API, MCP and `otr` already list and set the same places.
