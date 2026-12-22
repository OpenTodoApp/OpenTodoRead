## Decisions

- **Copy, then drop.** `keepSaved` runs in the transaction of migration 27, so the update either moves everything or
  nothing. The plain text comes from the same function that keeps an article, so highlights work in the copies.
- **No surprises on the first day.** A moved article is marked `from_saved`. It is not sent to OpenTodo by the "kept"
  moment, which would make tasks of old articles, and is not placed until the person orders the memory, because with an
  AI set up each one would be a paid request.
- **Kept takes the place of saved** wherever saved protected an article: it outlives the 500 newest of its source and the
  source itself, stays in its collections, and is searched by meaning however old.
- **Refuse, do not guess.** An old client that unsaves cannot mean "delete the copy with its highlights", so `saved` is
  refused with an explanation instead of being translated.
