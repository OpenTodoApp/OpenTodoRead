## ADDED Requirements

### Requirement: Each version is a release anyone can install

A tag `vX.Y.Z` on main SHALL become a release only after every CI check has passed on it, and only when
`web/package.json` has that version and `CHANGELOG.md` has a section for it. The release SHALL publish the image
`ghcr.io/opentodoapp/opentodoread` for amd64 and arm64 with the tags `X.Y.Z`, `X.Y` and `latest`, the server and the
`otr` command for each platform, `compose.yaml` and `SHA256SUMS`, all with build provenance, and its notes SHALL be
that section of `CHANGELOG.md`. The image SHALL be pulled without signing in. The server and `otr` SHALL answer
`version` with the version they were built from (`dev` when built by hand).

#### Scenario: A version is tagged

- **WHEN** `v0.1.0` is tagged on main, `web/package.json` says `0.1.0` and `CHANGELOG.md` has `## 0.1.0`
- **THEN** after the checks pass, `docker run ghcr.io/opentodoapp/opentodoread:0.1.0` starts without signing in, the
  GitHub release "OpenTodo Read 0.1.0" lists the binaries with their checksums, and `otr version` says `0.1.0`

#### Scenario: Nothing written about the version

- **WHEN** a tag has no section in `CHANGELOG.md`, does not match `web/package.json`, or is not on main
- **THEN** nothing is published and the run names what is missing
