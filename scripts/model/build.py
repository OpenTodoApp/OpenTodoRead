"""Builds Read's built-in embedding model, internal/embed/model/, from a pinned public model.

The model is sentence-transformers/static-similarity-mrl-multilingual-v1 (Apache-2.0): one vector per word piece of
the bert-base-multilingual-uncased vocabulary, trained so that a text's vector is the mean of its pieces' vectors, in
50 languages, with Matryoshka dimensions. Read keeps the first DIMS dimensions of each piece, quantised to int8 with one
scale per piece, so that the model fits in the binary and needs no network, no GPU and no native library.

Run by .github/workflows/model.yml (or by hand, with network): python scripts/model/build.py
It also writes golden vectors from the reference implementation, which the Go tests compare against.
"""

import gzip
import hashlib
import json
import os
import struct
import sys

import numpy as np
from huggingface_hub import HfApi
from sentence_transformers import SentenceTransformer

MODEL = "sentence-transformers/static-similarity-mrl-multilingual-v1"
REVISION = os.environ.get("MODEL_REVISION", "b68f4122911bcffcd6e1f695f2d99cd6788972d8")
DIMS = int(os.environ.get("MODEL_DIMS", "256"))
OUT = os.path.join(os.path.dirname(__file__), "..", "..", "internal", "embed", "model")

GOLDEN = [
    "Le vendite di veicoli a batteria crescono in Europa",
    "Electric car sales are growing in Europe",
    "Perché dimentichiamo le cose quando dormiamo poco?",
    "Ça va? Naïve café, résumé — ÜBER straße 東京 2026!",
    "SQLite in production: WAL mode, backups and one writer",
    "",
    "a",
    "un'altra volta l'Italia, dell'anno scorso: qual è?",
    " ".join(["parola"] * 700),
    "Il ritorno del lupo sulle Alpi preoccupa gli allevatori. Wolves are back in the mountains.",
]


def main():
    info = HfApi().model_info(MODEL, revision=REVISION)
    print("model", MODEL, "revision", info.sha, "license", getattr(info.card_data, "license", None) if info.card_data else None)
    model = SentenceTransformer(MODEL, revision=info.sha, device="cpu")
    first = model[0]
    print("module", type(first).__name__, "max_seq_length", getattr(first, "max_seq_length", None))
    for i, mod in enumerate(model):
        print("module", i, type(mod).__name__)
    weights = first.embedding.weight.detach().cpu().numpy().astype(np.float32)
    print("weights", weights.shape, "embedding mode", getattr(first.embedding, "mode", None))
    tok = first.tokenizer
    cfg = json.loads(tok.to_str())
    for key in ("normalizer", "pre_tokenizer", "truncation", "padding", "post_processor", "decoder"):
        print(key, json.dumps(cfg.get(key)))
    m = dict(cfg["model"])
    m.pop("vocab", None)
    print("tokenizer model", json.dumps(m))
    vocab = tok.get_vocab()
    by_id = [None] * len(vocab)
    for piece, i in vocab.items():
        by_id[i] = piece
    assert all(p is not None for p in by_id), "holes in the vocabulary"
    assert len(by_id) == weights.shape[0], (len(by_id), weights.shape)

    w = weights[:, :DIMS]
    scale = np.abs(w).max(axis=1) / 127.0
    scale[scale == 0] = 1.0
    q = np.clip(np.rint(w / scale[:, None]), -127, 127).astype(np.int8)

    os.makedirs(OUT, exist_ok=True)
    blob = bytearray(b"OTRM1\n")
    blob += struct.pack("<II", len(by_id), DIMS)
    for piece in by_id:
        b = piece.encode("utf-8")
        blob += struct.pack("<H", len(b)) + b
    blob += scale.astype("<f4").tobytes()
    blob += q.tobytes()
    with gzip.GzipFile(os.path.join(OUT, "multilingual.bin.gz"), "wb", mtime=0, compresslevel=9) as f:
        f.write(blob)

    golden = []
    for text in GOLDEN:
        ids = tok.encode(text, add_special_tokens=False).ids
        vec = model.encode([text], convert_to_numpy=True, normalize_embeddings=False)[0][:DIMS]
        n = np.linalg.norm(vec)
        vec = (vec / n if n > 0 else vec).tolist()
        golden.append({"text": text, "ids": ids, "vec": [round(x, 6) for x in vec]})
    os.makedirs(os.path.join(OUT, "testdata"), exist_ok=True)
    with open(os.path.join(OUT, "testdata", "golden.json"), "w") as f:
        json.dump(golden, f, ensure_ascii=False, indent=0)

    about = {
        "model": MODEL,
        "revision": info.sha,
        "license": "Apache-2.0",
        "dims": DIMS,
        "vocab": len(by_id),
        "quantisation": "int8, one float32 scale per piece",
        "sha256": hashlib.sha256(bytes(blob)).hexdigest(),
        "normalizer": cfg.get("normalizer"),
        "pre_tokenizer": cfg.get("pre_tokenizer"),
        "tokenizer": m,
    }
    with open(os.path.join(OUT, "about.json"), "w") as f:
        json.dump(about, f, indent=2)
    print(json.dumps({k: v for k, v in about.items() if k not in ("normalizer", "pre_tokenizer", "tokenizer")}))


if __name__ == "__main__":
    sys.exit(main())
