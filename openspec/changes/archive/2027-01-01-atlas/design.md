## Context

One main action per screen: on a name's page, going to an article or to another name; on the Atlas, choosing a name.

## Decisions

- **Rules, not a model.** A statistical tagger for the six languages Read is used in weighs more than the whole binary.
  Capitals, a few lists (common words, roles, institutions, first names, countries in several languages) and what the same
  article shows (the word written small, the full name beside the short one) take 0.2 ms an article. Tried on 2,599
  articles of 33 real feeds in English, Italian, German, French, Spanish, Russian and Ukrainian.
- **Precision before recall.** A word that opens a sentence, or any noun in German, counts only when the article or others
  have it as a name; a first name alone never does, since each article may mean another person.
- **What a name is** is a guess, kept as such (`sure`: 0 guessed, 1 by the model, 2 by the person). A weaker one never
  overrides a stronger one.
- **Two names are one** through `same_as`, a pointer: the links of each stay as they are, so taking it back loses nothing.
- **Names as written in the article** are found again when it is opened, rather than stored: it takes less than a
  millisecond, and each has only its key in the database.
- **The dotted line** is under a `<span>` put around the words once the highlights are painted, and taken out before they are painted again. The CSS
  Custom Highlight API would leave the DOM alone, but a browser may not underline with it, and a name that can be pressed must be seen. Highlights and the reading place
  count characters and paragraphs, which a `<span>` does not change. The names at the end of the article are always there, for the keyboard too.
- **Order** in the Atlas: each source counts by the square root of its articles, so that a name all one's sources write about
  comes before one that a single source puts in every footer.

At 1280 px the map is beside nothing, in the page's one column; at 390 px it has fewer names and the same height as width.
No new dependency.
