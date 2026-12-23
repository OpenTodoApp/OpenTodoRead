## Why

Read searches by words and by meaning, but a person cannot say what they do not want, or ask for words exactly as
written (issue 124). "Apple, but not the recipes" cannot be a search, a watcher or a rule. It advances the ordering
stage of PLAN.md: rules a person can read.

## What Changes

- One way of writing a search, in the lists, the watchers and the memory: every word, `"exact words"`, `-word` to leave
  out, and `title:`, `author:`, `source:` (`titolo:`, `autore:`, `fonte:`) to look only there. Anything else stays text.
- A rule has words to leave out beside its words, in a field of its own, so the builder needs no syntax. In a rule a
  word is found inside longer ones, as before; in quotes, only as it is written.
- The rules and watchers there are keep matching what they match: the migration rewrites the few whose marks would now
  mean something. **No step is needed when updating.**
- The same on the API, MCP and `otr`.

Out of scope: regular expressions, OR in a search, a rule with only words to leave out.

## Impact

- `except` in the rules of the API and MCP (left out of a change, it stays as it was); `otr rules -not`.
- A migration: a column of `rules`, and the rewriting above. No route, no dependency.
