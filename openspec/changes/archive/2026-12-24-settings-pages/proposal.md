# Settings pages that explain themselves

## Why

The maintainer found Listening, Tokens, About and the analyses of new articles hard to understand: forms of technical
fields with no word on what they give, a "Turn off" with no sign of what it turned off, a list of loose buttons.

## What changes

- Listening: one card for each service, with what it gives and where it then is. The form opens on request and starts
  from who does it; a known provider asks for its key, and the model it proposes can be changed.
- Tokens: starts from what to connect, then shows only the values that one needs, each with its copy button. Removing asks
  once more.
- AI: the two analyses say what they find, with examples, and are kept at once. Turning the AI off is in the model's section.
- About: the version, two short lists of links and the support, in place of loose buttons.
- OpenTodo: the latest passages are a list, with an empty state.

## Impact

`web/src/settings` and its words; the API does not change.
