## Why

A person who meets a word or a sentence they do not understand leaves Read to ask elsewhere, and one who follows sources in a language
they read slowly gives each address to another service (issue 129).

## What Changes

- The bar of a selection can ask the person's own AI: explain, translate, or answer a question. The answer can be kept as a note.
- An article is shown in the person's language, in its place, with its images and links; one press goes back.

Without an AI neither is there. Out of scope: prompts of one's own in the bar, a chat, translating what is kept or a whole book.

## Impact

`internal/server/passages.go`, `internal/content/segments.go`, `internal/store/translations.go`, `web/src/memory/AskPassage.tsx`.
Migration 52. No new dependency.
