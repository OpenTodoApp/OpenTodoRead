# Design

Stories are made where vectors are: the vectorizer, after each batch, looks for each new article's nearest article
from another source within 48 hours, using the index already in memory, and joins it when the dot product reaches the
embedder's `Same()` (0.45 for hashed words, 0.8 for a model). This needs no AI and no second pass. Stories are shared
by everyone on the server, like articles; who sees what is still decided by what each person follows.

An article never leaves its story, so a story's id is stable while it is read, and clustering stays one insert.
Stories that lose their articles (when old articles are cleaned up) are dropped after each pass.

The edition is computed on request, not stored: the unread articles fetched since `users.edition_at`, grouped by
story. Finishing sends the ids the person saw, so an article that arrived while they read stays for the next one.
