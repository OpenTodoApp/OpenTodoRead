# Order, before any AI

## Why

Stage 2 of PLAN.md: with 200 sources a reader is only useful if a person can find an article again and keep the noise
out, and both have to work without a model, so that every instance has them. The rules learned from behaviour approved
in the brainstorm start here, as plain statistics; stage 3 adds rules written in plain language.

## What Changes

- Search: every article a person follows, read or not, by words in its title or text, with the last word as a prefix.
- Labels: a person puts their own labels on articles and lists the articles of a label.
- Rules: when a word is in the title, the text, the author or anywhere, of one source or of any, mark the article read,
  save it, or label it. A rule acts on new articles as they arrive, and on the unread ones when it is made.
- Proposed rules: a word that keeps coming back in titles of one source that a person skips without opening becomes a
  proposal, "mark them read from now on?", which a person accepts or declines once.

Out of scope: rules in plain language, saved views, AI tags (stage 3).

## Capabilities

### New Capabilities

- `ordering`: search, labels, rules and proposed rules.

## Impact

Migration 3: an FTS5 index of titles and texts, `item_states.opened_at`, tables `rules`, `item_labels` and `dismissed`.
Plain text of articles is kept beside the HTML (at most 50,000 characters). New dependency: `golang.org/x/text`
(already in the module graph, about 0 KB more in the binary for the parts used: normalisation for case and accents).
