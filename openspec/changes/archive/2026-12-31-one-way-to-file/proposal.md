## Why

pixari, 2026-12-31: "Secondo te è facile ritrovare articoli, navigare tra molti, organizzarli?" In the trial with 18,951 articles, the third
answer was no: there were two places to file the same article. An article went in collections, as many as one liked; what was kept went in a
category, one, by typing its path; Kept showed both side by side with nearly the same icon, and the page of a category had other rows, other
actions and another search than that of a collection. pixari allowed joining the two if nothing filed is lost.

## What Changes

- One way to file: collections. A collection holds the articles put in it and what is kept in it, and what is in the collections below it
  ("City" has what is in "City › Transport"). The categories of what is kept are collections, with nothing moved or copied.
- One picker with ticks files an article, kept or not; a web page or a book, which are no article, is in one collection.
- A collection has one page: the way up, the collections in it, its pages and books, then its articles with every action.
- Kept shows one line of collections. What is in none is still to place. The address of a category opens the collection.
- Taking an article out of the memory leaves it in the collections it was in.
- A feed shared before this carries what it did, not what is kept there.
- `label` on `GET /api/v1/items`, `category` and `pages` on `GET /api/v1/memory`, `collections` on what is kept, with their MCP and `otr` ways.

## Impact

- `internal/store/filed.go` reads labels and categories as one; a migration adds a column to `shared_labels`. The data stays where it is, so
  nothing filed can be lost.
- On a phone the page of a category is that of a collection.
