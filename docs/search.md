# How Read searches

Read finds articles and what you kept by their words and by their meaning, together. This page says how, how well, and
how to choose the model that understands meaning. The behaviour is specified in `openspec/specs/similarity` and
`openspec/specs/memory`.

## The model

Each server chooses in Settings › Search (or `PUT /api/v1/search`, `set_search_model`, `otr search -use`):

| Choice | What it is | Sends articles anywhere |
|---|---|---|
| Built in (default) | A multilingual model inside the binary: 50 languages, Italian and English among them. | No |
| External | An embedding model over the OpenAI protocol (`/embeddings`): Ollama with `embeddinggemma`, OpenAI, any compatible server. More precise. | To that address |
| Words only | No model: the words of a text, hashed. | No |

The built-in model is
[sentence-transformers/static-similarity-mrl-multilingual-v1](https://huggingface.co/sentence-transformers/static-similarity-mrl-multilingual-v1)
(Apache-2.0): one vector for each of 105,879 word pieces, and a text's vector is the mean of its pieces'. Read keeps the
first 256 of its Matryoshka dimensions, quantised to int8 (`internal/embed/model/`, 26 MB), and splits text with the
model's own tokenizer, in pure Go: no GPU, no native library, no network, thousands of passages a second on one
modest core. `scripts/model/build.py` rebuilds it from the pinned revision (Actions › Built-in model) and writes golden
vectors from the reference implementation, which `TestBuiltinMatchesTheReference` compares with (cosine ≥ 0.999).

When the choice changes, every vector is made again in the background; Settings › Search shows how many are done, and
search works meanwhile.

## What is searched

- Everything a person kept, forever; articles of the last year; saved articles, however old.
- Each article as a whole (its title and first 2,000 characters), and each passage of a long one (about 700
  characters, cut at paragraphs and sentences, each with the title): at most 24 passages of an article, 96 of a kept
  thing. A question finds the tenth paragraph of a newsletter by that paragraph.
- Vectors are in the database (`vectors`, `memory`, int8) and in the vector index in memory, at 4 bits a dimension
  (see below).

## The vector index

SQLite is not a vector database here: it keeps the vectors as blobs, and the server searches them in memory, through
one interface, `vindex.Index` (put, remove, get, compare, search). `vindex.Memory` is the index Read ships, in pure
Go:

- Each vector is kept at 4 bits a dimension with one scale (132 bytes for 256 dimensions): half the room of int8, and
  the retrieval evaluation gives the same numbers with it.

- Below 30,000 vectors (`GraphFrom`), a question is compared with every vector, on every core: exact, and a few
  milliseconds.
- Above, it builds two HNSW graphs in the background on every core, one of the whole texts and one of every vector, and
  searches them once built; until then it scans exactly. Removed articles are skipped, and the graphs are built again
  without them when a third of what the index holds is dead.
- The article graphs are saved in `<data>/index/` (after a build, hourly when they changed, and when the server stops)
  and used again at the next start if they still fit the vectors in the store; otherwise they are built again.

Another index (a file, Qdrant, pgvector) can take its place by implementing `Index`.

Measured by `TestScale` (`OTR_SCALE=10000,50000,200000 go test ./internal/vindex -run TestScale -v`) on 4 cores, with
8 vectors of 256 dimensions an article (the whole and 7 passages), as the built-in model makes them. Recall is how
many of the ten the exact scan finds the graph also finds. Before this index, a question scanned every vector on one
core: 14 ms at 10,000 articles, 75 ms at 50,000, 300 ms at 200,000.

| Articles | Vectors | Index memory | Graph built in | Graph file | Graph read at start | Exact scan | Graph search | Recall@10 | Recall@10, whole texts |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10,000 | 80,000 | 21 MB | 20 s | 8 MB | 0.05 s | 6.5 ms | 1.8 ms | 0.99 | 1.00 |
| 50,000 | 400,000 | 106 MB | 2 min | 39 MB | 0.3 s | 22 ms | 2.6 ms | 1.00 | 1.00 |
| 200,000 | 1,600,000 | 423 MB | 6 to 10 min | 159 MB | 1.4 s | 82 ms | 4.0 ms | 0.98 | 0.97 |

At 200,000 articles the index takes about what the vectors alone took before (435 MB at int8, scanned on one core),
and answers twenty times faster. That is still too much for a 1 GB server holding that many articles; the next step
keeps only the whole texts' vectors in memory and the passages as 1-bit codes, re-ranked from the database.
`EfParts` (640) trades recall for time. The retrieval evaluation runs by scan and by graph and reaches the same
floors.

## How a question is answered

1. Words: SQLite FTS5 over titles, texts, highlights and notes, ranked by bm25. For a subject, all its words first; if
   nothing has them all, any of its meaningful ones.
2. Meaning: the question's vector against every article's whole and passages; an article scores its best. A match
   must be at least 0.4 × the model's similarity threshold, within 0.2 of the best, and stand out: two standard
   deviations above the question's similarity to 32 texts on nothing in particular (`background` in
   `internal/server/search.go`). That is why a search with no answer stays empty, whether a person kept five things or
   five thousand.
3. The two lists are merged by reciprocal rank fusion (k = 60).

This answers the memory's search box (`GET /api/v1/memory?q=`, `search_memory`, `otr memory WORDS`), "What do I
know about…?", questions to the AI and similar articles.

## How well

`internal/server/retrieval_test.go` searches 45 articles in Italian and English (written for it, with distractors:
Apple the company and apples, Python the language and the snake, four long articles whose answer is past the first
2,000 characters, some older than 30 days) with 61 questions, and fails when a measure falls below its floor
(`testdata/retrieval/floor.json`). The Search quality workflow runs it with the built-in model and with Ollama.

Recall@5 is how often the right article is in the first five.

| | Before (hashed words, 30 days) | Built in | 
|---|---:|---:|
| All questions, recall@5 | 0.59 | 0.96 |
| All questions, MRR@10 | 0.57 | 0.89 |
| Italian ↔ English, recall@5 | 0.23 | 0.95 |
| Deep in long articles, recall@5 | 0.50 | 1.00 |
| Older than 30 days, recall@5 | 0.80 | 1.00 |
| Questions with no answer, nothing found | n/a | 0.75 |

The set is small and was written with the model in view; it guards against getting worse more than it proves how good
search is. Add questions that fail to it, with the articles that answer them.

To measure an external model: `OTR_EVAL_EMBED_URL=http://localhost:11434/v1 OTR_EVAL_EMBED_MODEL=embeddinggemma go
test ./internal/server -run TestRetrievalQuality -v`.
