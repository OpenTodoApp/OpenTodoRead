## Why

A server with 1 GB of memory must hold Read, its built-in model, SQLite's cache and the system. The audit's scale test
targets at most 400 MB resident after start, which leaves the vector index about 150 MB at 200,000 articles (retention
keeps 500 articles a source, so 200 sources hold about 100,000). The index of vector-index kept every vector at 4 bits
plus a graph of every vector: 423 MB at 200,000 articles of 8 vectors.

## What Changes

- `vindex.Memory` keeps in memory only what finds candidates. That is the vector of each whole text at 4 bits a
  dimension (132 bytes for 256), searched by HNSW once there are 20,000 ids and exactly below that. It also keeps one bit
  a dimension of every vector (32 bytes), the sign of its difference from the centre of the first 512 vectors.
- A question takes the 200 ids closest by whole text and the 200 with the closest passage by bits. Their exact vectors
  are then read from the store (`Loader`, `Store.VectorsOf`, `Store.KeptVectorsOf`), and the exact vectors decide.
  On 6,733 real Markdown documents embedded by the built-in model, this finds 0.976 of the exact ten, and 1.000 for
  whole texts (`TestRealText`).
- `Index` gains `Compare` (one id against a question), used by stories and echoes. The graph file is of whole texts
  only (`OTRG2`); the old file is ignored and rebuilt.

No migration, no API change.
