## Why

pixari: "read non ha releases, non ha meta info su github", "poi manca tutta la parte di sponsor". Read had no image
on ghcr.io (`compose.yaml` named one that did not exist), no binaries and no release notes, unlike OpenTodo and
OpenTodoFamily.

## What Changes

- A tag `vX.Y.Z` on main runs every CI check, then publishes the image `ghcr.io/opentodoapp/opentodoread` (version,
  minor line and `latest`, amd64 and arm64, attested), the server and `otr` for Linux, macOS, Windows and FreeBSD,
  `compose.yaml` and `SHA256SUMS`, and a GitHub release whose notes are the version's section of `CHANGELOG.md`.
  As OpenTodoFamily does (`release.yml` calling `ci.yml`).
- `otr version` says the version it was built with.
- README: install from the image or a release, and how to support the project (as OpenTodo's README).

Out of scope: Linux packages, Helm and app stores (OpenTodo has them; Read does not need them yet); the repository's
description, topics and Sponsor button, which are settings of the repository. Advances stage 0 of PLAN.md (one
container, installable).

## Impact

- `.github/workflows/release.yml` (new), `ci.yml` (callable), `scripts/release-notes.sh`, `cmd/otr`, `CHANGELOG.md`
  (0.1.0), `README.md`, `CONTRIBUTING.md`.
