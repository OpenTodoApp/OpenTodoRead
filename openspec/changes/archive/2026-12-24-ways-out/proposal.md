## Why

What a person highlighted and wrote is theirs, and today it leaves Read only whole: one file with everything, from the command line. To
keep a notes app up to date they export it all again, and to show a friend what struck them they paste quotes in a message.

## What Changes

- An export can have only what changed since the last one, and `otr export -into` keeps a folder of Markdown files up to date
  without writing over what the person changed there. The app offers the whole export in its settings.
- The highlights and notes of one thing: copied as Markdown, or on a page at a secret address.
- A highlight as a picture, made in the browser.

Out of scope: sending to another service by itself (Notion, Evernote), templates for the files, the text of an article on the
shared page, comments of who reads it.

## Impact

Migration 53 (`memory_clock`, `memory_gone`, `shared_memory`, triggers). One public route, `GET /shared/{secret}`: threat model. No new
dependency.
