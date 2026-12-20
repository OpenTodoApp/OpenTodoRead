# Design

## Search

SQLite FTS5 over title and text, `unicode61 remove_diacritics 2`, contentless with delete so the text is not stored
twice. Each word a person types is quoted, so no FTS syntax reaches the index; the last one gets `*` so results come
while typing. The app searches 250 ms after the typing stops, in All (or in Saved, when Saved is open).

## Rules

A rule is words (any of them matches), a field, a source or none, and an action. Matching removes case and accents
(NFD, drop marks) and looks for the word as a substring, which is what people expect of "contains". Rules run inside
the transaction that stores new articles, in the order they were made, so a later rule can label what an earlier one
marked read. Each rule counts its hits so a person can see that it works.

## Proposed rules

No model: over the last 30 days, for each source, the words of at least four letters (minus common words in English
and Italian) in titles of articles that were marked read without being opened. A word that appears in at least five
such articles and in none that was opened becomes a proposal; at most three, the most skipped first. Opening is
recorded when the article's full text is asked for. A declined proposal is remembered and not proposed again; a word
that already has a rule is not proposed.

## Labels

Free text up to 40 characters per article and person. The list of labels counts the unread articles of each.
