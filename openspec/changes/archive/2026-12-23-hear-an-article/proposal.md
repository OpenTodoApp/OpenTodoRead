## Why

Some want to read and some want to hear, and the same person changes with the moment. An article could only be read. This
is the third step of issue 146.

## What Changes

- An article is heard with the device's own voice, in the player of the episodes, from the paragraph the person is at.
- The place of hearing is the place of reading, on every device.

This advances stage 5 of PLAN.md. Out of scope: a better voice from a service (a later step), sound that goes on with a locked phone
where its system stops it, the device's voices in the Android app, a queue of articles.

## Impact

- `web/src/player/speech.ts` and `language.ts`, and the player, which now has two things that sound. No route, no migration, no dependency.
- API, MCP and `otr`: the place is already there; a voice is the device's, so only the app has it.
