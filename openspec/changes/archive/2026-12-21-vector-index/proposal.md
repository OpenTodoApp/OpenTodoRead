## Why

pixari (2026-12-21) asked whether SQLite is a vector database, and "e se un domani volessimo un db vettoriale?".
SQLite stores Read's vectors as blobs; every question was compared with every vector, on one core. Measured on main
with 8 vectors an article: 14 ms at 10,000 articles, 75 ms at 50,000 and 300 ms at 200,000, which a server following
200 sources for a year reaches. The vectors were read in 22 places of the server, with no interface a different index
could implement. pixari chose "Interfaccia + HNSW".

## What Changes

- `internal/vindex`: the `Index` interface (Put, Remove, Get, Search with Whole and Keep), and `Memory`, the index
  Read ships: vectors at 4 bits a dimension in one slab (the retrieval evaluation is unchanged); an exact scan on every core below `GraphFrom` (30,000 vectors); above it two
  HNSW graphs in pure Go (the whole texts, every vector), built on every core in the background, searched once built.
  Removed ids are skipped, and the graphs are built again without them when a third is dead.
- The graphs of the article index are saved in `<data>/index/` (at the end of a build, every hour when changed, at
  shutdown) and used again at the next start when they fit the vectors in the store (at most 5% removed or added,
  which are then left out or inserted); otherwise built again.
- The server's article and kept-thing vectors go through the index; stories and echoes, which compare articles of a
  few days, scan those days exactly.
- The retrieval evaluation runs both by scan and by graph; `TestScale` (and the Search quality workflow) measures the
  index at 10,000 to 200,000 articles.

No migration, no API change.
