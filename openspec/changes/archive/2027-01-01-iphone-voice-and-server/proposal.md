## Why

On an iPhone with the silent switch on, an article read aloud cannot be heard, while an episode can (issue 320). And who tries
the demo in the app has no way out of it but to remove the app (issue 321).

## What Changes

- The iPhone app reads aloud with the phone's own voice, in the sound session of what is listened to. The page asks it, and
  follows the words as it does with a browser's voice.
- In both phone apps the demo has **Use your own server**, and signing in has **Change server**.

## Impact

- `mobile/ios/Read/Voice.swift`, the bridge of both apps, `web/src/player/appVoice.ts`, `web/src/ServerButton.tsx`.
- Phones get it with the next version of the apps. With an older app, everything stays as it was.
