# AI settings that say whether they work

## Why

The maintainer, on his own server: "Settings › AI is a mess: I save, the embedding key disappears, and all it says is a
small line of text." The embedding key was dropped when its address was saved with a trailing slash, the only way to
know whether the model worked was to save and reload, and the page did not say what its options do.

## What Changes

- The page works as OpenTodo's assistant settings: a draft of the saved values, a save bar while something changed,
  a key never shown again ("Saved; type to replace it", "Remove saved key"), and "Try" next to the model and the
  embedding model that tries the values on screen, saved or not, and says right there what happened and why.
- A key left out of a save keeps the saved one; an empty key removes it. The embedding key is kept for the same address
  however it is written.
- `POST /api/v1/ai/try` tries a configuration without saving it; a refused save says what is wrong.
- The page's words say what each option does and what it costs.
- `Notice` and `SaveBar` join the primitives, ported from OpenTodo.

## Capabilities

### Modified Capabilities

- `assistant`: the owner's AI keeps keys as above and can be tried before it is saved.

## Impact

No migration. The web page and one new owner-only route.
