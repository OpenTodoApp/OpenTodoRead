## Why

Issue #265: since 0.8.0 the program stops at once where Linux has no `/proc`, as on shared web hosting, because it asks
the system for its own path to read PDFs apart. It asked after opening the data, so a database could already have
changed shape.

## What Changes

- Where the system does not say it, the program is found by the name it was started with.
- When that does not work either, the server runs and refuses PDFs; it never reads one inside itself.
- CI starts the program in a place with no `/proc` and no rights.

## Impact

- `cmd/opentodoread`, `internal/document`, `scripts/check-bare.sh`. No new variable, route or dependency.
