## Why

A paragraph of a transcript plays the video from there, but a video that plays does not say where it is in the text: to read along, or to
highlight what was just said, a person looks for the place by hand. An episode of a podcast already shows it (issue 225).

## What Changes

- While a video plays the paragraph being said stands out and stays in view, by the rules of an episode's: who scrolled away is left there.
- The same paragraph pressed again goes back to it.

`video-transcripts` left this out because it needs YouTube's script or a protocol it does not document. This uses the second: with
`enablejsapi=1` the player's frame answers a message with its time, about four times a second. No script of YouTube's comes into the app.
If the player stops answering, the text stops following and nothing else changes.

Out of scope: moving the player with messages (a press makes a new one, as before), keeping how far a video was watched, transcripts from
the server.

## Impact

`web/src/reader/Video.tsx`, `EpisodeText.tsx`, `ArticleView.tsx`. The content security policy, the API and the server are as they were. No
new dependency.
