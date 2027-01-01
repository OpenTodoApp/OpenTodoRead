## Why

Read holds thousands of articles and what a person kept and highlighted, and the only ways through them are by source, by
collection, by meaning and by typing a search. The most natural one is missing: a name. Someone reads about a person, a
company or a place and wants what they have on it, and from there the names beside it. Entities exist (PLAN.md, the analysis
stage), but only when the owner pays a model to read each article, only for the last days, and they lead to a plain list.

## What Changes

- Read finds the names in every article and everything kept **by itself, on the server, without an AI**: what is written
  with a capital where the language does not ask for one. The AI, when it is on, still adds what it finds, and says what a
  name is.
- **A page for each name** (`/atlas/<id>`): the sentence that introduces it, the names it appears with, drawn around it, what
  the person highlighted and kept, the articles with the sentence that names it, and the sources that write about it.
- **The Atlas** (`/atlas`): the names one's sources write about most, as a map of who appears with whom, and a list.
- **Names in the article are quiet**: a faint dotted line under the first mention of a name that leads somewhere, which
  can be turned off; the same names are at the end of the article.
- **Honest about names that may be confused.** Two names are never joined by guess across articles: the page shows those
  that resemble it, and the person says that two are the same, what a name is, or that it is not one. Each can be undone.
- The same through the API, the MCP server and `otr`.

Out of scope: following how a story evolves, a timeline of a name, facts from outside (Wikipedia, Wikidata), names in
scripts without capital letters (Arabic, Chinese, Japanese), which only the AI finds.

## Impact

- Database: the table of entities is made again with what the person decided; its rows, and watchers on them, stay.
- New package `internal/names`, no dependency. The phone's bar and menus do not change.
