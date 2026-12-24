## Why

pixari (2026-12-24) wants Read to be a place to enjoy, not a list to empty. The first page, the lists and Listen being
drawn (`Proposals/calm`) show an article with its picture, and a list does not know it today: only the whole text has it.

## What Changes

- An article in a list says where its picture is, when it has one: the one its feed gives with it (Media RSS, iTunes,
  JSON Feed, an enclosed picture), or the first of its text, or of its page once that is read.
- A picture smaller than 120 px, a badge or a counter's dot, does not stand for an article. A letter has none, as its
  first picture is a logo.
- The articles there already get theirs when the server updates.

Out of scope: showing it, which comes with the screens; the pictures of kept things.

## Impact

- A column of `items` (migration 49), filled once from the text; `picture` on articles in the API. No dependency.
- No new outbound address: a picture is asked for through `/api/v1/image`, signed, when the app shows it.
