# Keys to go anywhere, and all the keys in one place

## Why

Read shares `j`, `k`, `Enter`, `Esc` and `[` with OpenTodo, and there the habits of who uses both end: no key goes to a
place, the arrows do not move in a list, and `m`, `s` and `v` are shown nowhere. The keys are conditions in the reader,
and the list a person sees is written apart from them (issue #232).

## What changes

- `g` and then a letter goes to Today, Listen, Later, the Memory, Explore or the Settings.
- In a list the down and up arrows move as `j` and `k`; in an article they scroll the text, as before.
- `?` opens all the keys, those of the screen the person is on first, as OpenTodo's sheet does.
- Each key is declared once, in a table that runs it and that every list of keys reads. A test fails when two want the
  same key in the same place.
- Every key that worked stays as it was.

Not here: a command bar (a change of its own), keys a person can change, Vim keys.

## Impact

The web app, the guide and the words. No API, no migration, no dependency.
