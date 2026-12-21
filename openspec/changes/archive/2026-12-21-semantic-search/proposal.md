## Why

pixari (2026-12-21): "Così è professionale? Questo sistema deve essere eccezionalmente funzionante, le aspettative sono
alte". Read's vectors hashed words, so "electric cars" never found "veicoli a batteria"; articles had vectors for 30
days only, kept things were embedded from their first 2,000 characters, and the memory's search box used words alone.
Measured on a set of questions (internal/server/testdata/retrieval), the right article was in the first five 59% of
the time, 23% across Italian and English. pixari chose a model that works with nothing else ("Le persone hosteranno per
fatti loro. Non possiamo dare per scontato ollama"; some run the binary alone, without Docker), and "ognuno deciderà per
sé": each server chooses.

## What Changes

- A multilingual model built into the binary: sentence-transformers/static-similarity-mrl-multilingual-v1 (Apache-2.0),
  its first 256 Matryoshka dimensions quantised to int8 (26 MB), read by pure Go with the model's own tokenizer, checked
  against the reference implementation. It is the default.
- Settings › Search chooses for each server: built in, external (Ollama or any `/embeddings` server, with address,
  model and key, tried before saving), or words. A change remakes every vector in the background, with progress.
  An embedding model set up with the AI before is kept as the external one.
- Long texts are searched passage by passage (about 700 characters, at most 24 per article and 96 per kept thing).
- Vectors are kept for a year of articles, for saved articles and for everything kept, forever; in memory they are
  packed as int8.
- A question's vector matches only what stands out: above a floor, and two standard deviations above its similarity
  to texts on nothing in particular; words and meaning are fused by reciprocal rank.
- The memory's search finds by meaning, best first (app, API, MCP `search_memory`, CLI `otr memory`).
- API `GET/PUT /api/v1/search`, `POST /api/v1/search/try`; MCP `search_model`, `set_search_model`; CLI `otr search`.
  A token can choose built in or words, not an address to send articles to.
- The retrieval evaluation runs with the server's tests and fails under its floors; with an external model it
  measures that one (`OTR_EVAL_EMBED_URL`).
- Migration 19: the passages of articles and of kept things.
