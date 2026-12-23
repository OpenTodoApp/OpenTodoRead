## MODIFIED Requirements

### Requirement: The server says what it is

`GET /api/v1/status` SHALL be public and answer the version and whether this is the demo. It SHALL hold no data of
anyone. On the demo every answer SHALL carry `X-Robots-Tag: noindex, nofollow`, so search engines leave its sample articles
out; a server that is not the demo SHALL NOT send it.

#### Scenario: The demo

- **WHEN** the server runs with `OTR_DEMO=true`
- **THEN** the status says `demo: true` and the app shows a banner saying it is a public demo

#### Scenario: A search engine finds the demo

- **WHEN** a page of the demo, a sandbox of a visitor or its API is asked for
- **THEN** the answer carries `X-Robots-Tag: noindex, nofollow`

#### Scenario: The server cannot read its database

- **WHEN** the database does not answer
- **THEN** `/healthz` answers 503 `unavailable` and the container is unhealthy

### Requirement: Each version is a release anyone can install

A tag `vX.Y.Z` on main SHALL become a release only after every CI check has passed on it, and only when
`web/package.json` has that version and `CHANGELOG.md` has a section for it. The release SHALL publish the image
`ghcr.io/opentodoapp/opentodoread` for amd64 and arm64 with the tags `X.Y.Z`, `X.Y`, `stable` and `latest` (the last two
both name the newest release), the server and the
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
