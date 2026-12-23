## Why

Most podcasts publish no transcript, so most episodes can only be heard. This is the fourth step of issue 146.

## What Changes

- A speech-to-text service the person sets up in Settings › Listening.
- "Write what is said" on the page of an episode without a transcript: how long, where the sound goes, then how far it got.
- The same on the API, MCP and `otr`, except for choosing the service.

This advances stage 5 of PLAN.md. Out of scope: a speech model inside Read, writing every new episode by itself, who is speaking.

## Impact

- `internal/sound`, `internal/server/writing.go`, `outbound.ForSound`, migration 43 (`item_pages.said_by`). No dependency.
- `docs/security/threat-model.md`: the service, its key, the temporary file.
