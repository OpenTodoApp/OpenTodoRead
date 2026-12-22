# How Read searches

Read finds articles and what you kept by their words and by their meaning, together. This page says how, how well, and
how to choose the model that understands meaning. The behaviour is specified in `openspec/specs/similarity` and
`openspec/specs/memory`.

## The model

Each server chooses in Settings › Search and embeddings, which Settings › AI leads to (or `PUT /api/v1/search`, `set_search_model`, `otr search -use`):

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

When the choice changes, every vector is made again in the background; Settings › Search and embeddings shows how many are done, and
search works meanwhile.

## What is searched

- Everything a person kept, forever; articles of the last year, and those you kept, however old.
- Each article as a whole (its title and first 2,000 characters), and each passage of a long one (about 700
  characters, cut at paragraphs and sentences, each with the title): at most 24 passages of an article, 96 of a kept
  thing. A question finds the tenth paragraph of a newsletter by that paragraph.
- Vectors are in the database (`vectors`, `memory`, int8) and in the vector index in memory, at 4 bits a dimension
  (see below).

## The vector index

SQLite is not a vector database here: it keeps the vectors as blobs (int8), and the server finds candidates in memory,
through one interface, `vindex.Index` (put, remove, get, compare, search). `vindex.Memory` is the index Read ships, in
pure Go, made to fit a server with 1 GB of memory:

- Of each article it keeps the vector of the whole text at 4 bits a dimension (132 bytes for 256 dimensions), and of
  every vector, whole or passage, one bit a dimension (32 bytes): the sign of its difference from the centre of the
  first 512 vectors it was given.
- A question takes two lists of candidates: the 200 articles whose whole text is closest, and the 200 with the passage
  closest by its bits. Their exact vectors are read from the database (about 5 ms for 400 articles on one core), and
  decide. "Similar articles" uses the first list only.
- The whole texts are searched by an HNSW graph once there are 20,000 articles (`GraphFrom`), built in the background,
  and exactly until then and below. The graph is saved in `<data>/index/` (after a build, hourly when it changed, and
  when the server stops) and used again at the next start if it still fits the vectors in the database; otherwise it
  is built again. Removed articles are skipped, and the index is rebuilt without them when a third is dead.

Another index (a file, Qdrant, pgvector) can take its place by implementing `Index`.

Measured by `TestScale` (`GOMAXPROCS=1 OTR_SCALE=10000,50000,200000 go test ./internal/vindex -run TestScale -v`) on
one core, with 8 vectors of 256 dimensions an article (the whole and 7 passages), synthetic. Recall is how many of the
ten the exact search finds the index also finds; the time of a question adds about 5 ms to read the candidates'
vectors from the database.

| Articles | Vectors | Index memory | Graph built in | Graph file | Graph read at start | Question | Recall@10 | Question, whole texts | Recall@10, whole texts |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10,000 | 80,000 | 6 MB | (no graph) | | | 3.5 ms | 1.00 | 1.7 ms | 1.00 |
| 50,000 | 400,000 | 30 MB | 38 s | 5 MB | 0.03 s | 8.3 ms | 1.00 | 1.2 ms | 1.00 |
| 200,000 | 1,600,000 | 129 MB | 3.4 min | 18 MB | 0.17 s | 26 ms | 1.00 | 1.6 ms | 0.99 |

On real text, `OTR_REALTEXT=<folder> go test ./internal/vindex -run TestRealText -v` embeds every Markdown file of a
folder with the built-in model and asks 300 of their sentences: on 6,733 documents (53,209 vectors), 0.976 of the
exact ten, and 1.000 for whole texts. Before these indexes, a question compared every vector on one core, and the
vectors took 435 MB at 200,000 articles. The retrieval evaluation runs with and without the graph and reaches the
same floors.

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
