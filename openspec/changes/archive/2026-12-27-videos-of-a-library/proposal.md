## Why

The YouTube videos of a Readwise Reader library were only text in Read (issue 271): one archived there goes in the memory, whose
page had no player, and the times of what is said, which Reader's file has, were lost on the way in.

## What Changes

- The page of something kept has the player of its video above the text, as an article has, and the text follows it.
- What is said in a video of a library keeps its times, under Later and in the memory.
- The same files again give their times to the videos brought in without them. Highlights, notes, categories and the place where
  the person stopped stay.

Not here: the second version of the text that Reader has of some videos, written again by a machine. The words that were said stay.

## Impact

- `internal/transcript/reader.go`, `internal/server/{imports,library,memory}.go`, `internal/store/imported.go`,
  `web/src/memory/KeptView.tsx`, `web/src/reader/{FollowedText.tsx,useWatch.ts}`, the guide, the threat model. No migration, no new
  dependency. `GET /api/v1/memory/{id}` says `video` and `picture`.
