## Why

The device's own voice needs nothing, but it can be poor, a phone may silence it when its screen locks, and the Android app has none. This
is the sixth and last step of issue 146.

## What Changes

- A text-to-speech service the person sets up in Settings › Listening, beside the one that writes.
- "Hear it in a better voice" under an article: how much text goes where, then how far it got. The headphones then play that sound.
- The sound is kept on the server and on the devices that play it.
- The same on the API, MCP and `otr`, except for choosing the service.

This advances stage 5 of PLAN.md. Out of scope: making the sound of every new article, a queue, sounds in the backups, downloading them.

## Impact

- `internal/sound/speak.go`, `internal/server/speaking.go` and `soundwork.go`, migration 44 (`item_sounds`), the folder `sounds` in the data
  folder. The page may play sounds it holds itself (`media-src blob:`). No dependency.
- `docs/security/threat-model.md`: the service, its key, the files.
