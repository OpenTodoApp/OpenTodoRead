# Design

## Two embedders, one path

`internal/embed` has one interface, `Embed(ctx, texts) ([][]float32, error)` plus a `Name`. `Words` hashes the folded
words and word pairs of a text, without stop words, into 512 dimensions (sublinear counts, L2 norm). It needs nothing
and runs in microseconds, so the demo and a server without a model use it. `Remote` calls `POST {url}/embeddings`
(the OpenAI protocol, which OpenAI, Gemini's compatible endpoint, Ollama and most servers speak) and normalises what
comes back. Anthropic has no embeddings endpoint, so with Anthropic chat the embedding model needs its own address.

Every vector is stored with the name of its embedder (`words-1`, or `remote:<model>`); a vector of another name counts
as missing, so changing the model redoes them a batch at a time and nothing mixes two spaces.

## Storage and search

`vectors(item_id, model, vec BLOB)`: little-endian float32. The server keeps the vectors of the last 30 days in
memory (60,000 articles × 768 dimensions is about 180 MB at worst; with `Words`, 120 MB) and compares by dot product,
which for 60,000 vectors takes a few milliseconds. The best 50 are then read through the store, which drops what the
person cannot see, and the first five above the threshold are kept. The thresholds differ: 0.25 for `Words`, 0.5 for
a model.

## When

A loop like the tagger's: every five minutes, and when the AI setting is saved, up to 1,000 articles a pass, 32 per
request. An edited article loses its vector.

## Questions

`Related` (FTS5) and the vector search each give their best 12; reciprocal rank fusion (k = 60) merges them and keeps
12. Without vectors yet, it is FTS5 alone.
