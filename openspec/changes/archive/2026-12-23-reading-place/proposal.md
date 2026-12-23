## Why

An episode goes on from where one stopped, on any device. An article does not: who leaves a long one half read looks for
the line again. This is the second step of issue 146.

## What Changes

- Read remembers the paragraph a person stopped at in an article and opens the article there the next time, on any device.
- The same on the API, MCP and `otr read -continue`.

This advances stage 5 of PLAN.md. Out of scope: what is read in the memory, a list of the articles half read, and going
from reading to hearing at the same sentence, which a later step of the issue builds on this place.

## Impact

- `place` in an article and in `PATCH /api/v1/items/{id}`; the MCP tool `set_reading_place`, and `place` in `read_article`.
- A migration that adds a column. No dependency.
