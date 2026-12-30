# server Specification

## Purpose
The server itself: one binary and one SQLite file, every route with a policy, no telemetry and no required variable.

## Requirements

### Requirement: The server starts with nothing to set

The server SHALL start with no environment variable set, keep its data in `/data`, listen on port 8080 and refuse to
start when a variable it reads is malformed, naming every malformed one.

#### Scenario: First start

- **WHEN** the image starts with no variables
- **THEN** it creates its database in `/data` and its health check passes

#### Scenario: A wrong variable

- **WHEN** `OTR_ADDR` is `8080` and `OTR_DEMO` is `maybe`
- **THEN** the server does not start, and the message names both variables

### Requirement: Every route has a policy

Every route SHALL be either signed in or public with a written reason. A signed-in route SHALL answer 401
`signed_out` to a request without a sign-in.

#### Scenario: Signed out

- **WHEN** someone without a sign-in asks for any `/api/` route other than the status
- **THEN** the answer is 401 with the code `signed_out`

#### Scenario: Unknown file

- **WHEN** someone asks for a file the app does not have, or a hidden one
- **THEN** the answer is 404 with the code `not_found`

### Requirement: Changes come only from the app's own address

A request that is not GET or HEAD SHALL be refused with 403 `wrong_address` unless its `Origin` is the public address
(`OTR_PUBLIC_URL`). When no public address is set, its `Origin` SHALL be the address the request was sent to (`Host`),
over http or https. A request with a token needs no `Origin`.

#### Scenario: Another site

- **WHEN** a page on another site makes a browser send a POST to the server
- **THEN** the answer is 403 and nothing changes

#### Scenario: A home server with nothing set

- **WHEN** no public address is set and the owner opens `http://192.168.1.5:8080` and, later, the server's domain over
  https
- **THEN** they sign in at both, and over https, behind a proxy on a private network, the cookie is `Secure`

#### Scenario: A link back from OpenTodo

- **WHEN** no public address is set and an article is sent to OpenTodo with a link to Read
- **THEN** the link opens the address the owner last signed in at

### Requirement: The server says what it is

`GET /api/v1/status` SHALL be public and answer the version and whether this is the demo. It SHALL hold no data of
anyone. On the demo every answer SHALL carry `X-Robots-Tag: noindex, nofollow`, so search engines leave its sample articles
out; a server that is not the demo SHALL NOT send it. The demo's first page and its banner SHALL lead to the project's website.

#### Scenario: The demo

- **WHEN** the server runs with `OTR_DEMO=true`
- **THEN** the status says `demo: true` and the app shows a banner saying it is a public demo

#### Scenario: From the demo to the website

- **WHEN** a visitor is on the demo's first page or in its app, on a computer or a phone
- **THEN** a link labelled "read.open-todo.app" opens the website in a new tab; a server that is not the demo shows no such
  link there

#### Scenario: A search engine finds the demo

- **WHEN** a page of the demo, a sandbox of a visitor or its API is asked for
- **THEN** the answer carries `X-Robots-Tag: noindex, nofollow`

#### Scenario: The server cannot read its database

- **WHEN** the database does not answer
- **THEN** `/healthz` answers 503 `unavailable` and the container is unhealthy

### Requirement: The same protections as OpenTodo

Every answer SHALL carry a strict content security policy, `nosniff`, `no-referrer` and no framing; over https also
HSTS. API answers SHALL not be cached. The image SHALL run as a non-root user on a read-only filesystem, writing only
to `/data`.

#### Scenario: Read-only image

- **WHEN** the image runs with `--read-only --cap-drop ALL --security-opt no-new-privileges`
- **THEN** it becomes healthy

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

### Requirement: Keys and tokens are kept out of the database

The server SHALL keep the AI's keys, the OpenTodo token, the mailbox's password and its own keys in files under
`<data>/secrets/`, readable only by the server's user (files 0600, folder 0700), and never in the database. At start
it SHALL move any such value an earlier version kept in the database into its file and then remove it from the
database. Removing the AI, unlinking OpenTodo or disconnecting the mailbox SHALL remove the matching keys. No answer,
log or export SHALL contain a key or a token.

#### Scenario: Updating from 0.1.0

- **WHEN** a server that kept the AI's key and the OpenTodo token in the database starts with this version
- **THEN** the AI and the OpenTodo link keep working, and the database no longer holds a key or a token

#### Scenario: A copy of the database

- **WHEN** someone gets `read.db` without the `secrets` folder
- **THEN** it holds no AI key, no OpenTodo token and no image key

#### Scenario: Unlinking

- **WHEN** a person unlinks OpenTodo
- **THEN** the token is removed from `secrets/opentodo.json`

### Requirement: API description

The server SHALL describe every `/api/v1` route in an OpenAPI 3.1 document made from the server's own tests and code,
never by hand, with a summary, a group, who may call it, its parameters, its body and its answers, and SHALL serve it at
`GET /api/v1/openapi.json` to anyone, gzip when asked, with an ETag, readable from any site. Without a session or token
its version SHALL be the API's, not the server's. The checks SHALL fail when the document in the repository is not the
one the tests make, or when a route has no test that calls it successfully, or no summary. Each release SHALL attach it.

#### Scenario: Signed out

- **WHEN** someone not signed in asks for `/api/v1/openapi.json`
- **THEN** the answer is the description, with version 1

#### Scenario: Signed in

- **WHEN** a signed-in person asks for it
- **THEN** its version is the server's

#### Scenario: Not modified

- **WHEN** the request carries the ETag of the last answer
- **THEN** the server answers 304

#### Scenario: A new route without a test

- **WHEN** a route is added and no test calls it
- **THEN** the server's checks fail and name the route

### Requirement: Backups

The server SHALL write a backup of its database and secrets to its data folder once a day and keep the newest 7, or as
many as `OTR_BACKUPS` says (0 keeps none); the public demo SHALL keep none. Each backup SHALL be one archive whose
manifest gives the app's and the database's versions, the size and SHA-256 of each file, and the originals of books and
documents it needs. Those originals SHALL be in a folder beside the archives, each once however many backups need it, and
SHALL go from there only when no backup left needs them. A person SHALL list
backups and make one now on the API, MCP and the CLI, and download one in the app; a token's download and the
demo SHALL be refused. Restoring SHALL need the server stopped, check every file against the manifest, refuse a backup
from a newer version, keep what it replaces, and name each original it cannot find.

#### Scenario: The daily backup

- **WHEN** a day has passed since the newest backup
- **THEN** the server writes a new one, and the oldest beyond the number kept goes

#### Scenario: The same books every day

- **WHEN** seven backups are made and no book was added
- **THEN** each original is beside them once

#### Scenario: Signed out

- **WHEN** someone signed out asks for the list of backups
- **THEN** the answer is 401

#### Scenario: A token downloads a backup

- **WHEN** a token asks to download a backup
- **THEN** the answer is 403, and the list and making one now still work with it

#### Scenario: A damaged backup

- **WHEN** the owner restores a backup whose database does not match its checksum
- **THEN** the restore stops before touching anything and says the backup is damaged

#### Scenario: Restored elsewhere

- **WHEN** the owner restores a backup into an empty data folder, with the folder of originals beside the archive
- **THEN** the articles are there and their originals open

#### Scenario: Restored without the originals

- **WHEN** the owner restores a backup and some of its originals are missing or damaged
- **THEN** everything else is restored, and the command names each of them and says where to put it

#### Scenario: A backup from before the originals had a folder

- **WHEN** the owner restores a backup that has the originals in its database
- **THEN** they open, and move to the folder after the start

### Requirement: Observability

The server SHALL let whoever runs it see how it is doing, without setting anything and without sending anything to
anyone unless they name where.

`GET /metrics` SHALL answer in Prometheus's text format the requests answered and their durations by route and status,
the tools agents call, the sources fetched and those that fail, the runs of each background job, the requests to the AI
and the tokens it counted, the sizes of the database and of the search indexes, the space left and the memory used. It
SHALL answer only the owner, or the bearer token in `OTR_METRICS_TOKEN`, which SHALL open no other route.

`GET /readyz` SHALL be public and answer 200 while the server can do its work and 503 otherwise, naming only which part
cannot. `GET /api/v1/health`, MCP and the CLI SHALL give the owner the same now, with the sources that fail and why, and
what each background job did last.

The log SHALL have a line for every request at the level `debug`, and at any level for one that failed or took more than
two seconds. When `OTR_OTLP_URL` names a collector, requests, jobs and fetches SHALL be sent to it as OpenTelemetry
traces; a collector that does not answer SHALL not slow the server.

No metric, trace or request line SHALL name an article, a search, a source or a person.

#### Scenario: Prometheus reads the metrics

- **WHEN** a request for `/metrics` carries the token in `OTR_METRICS_TOKEN`
- **THEN** the answer is 200 with the metrics, and the same token is refused with 401 by every other signed-in route

#### Scenario: Signed out

- **WHEN** someone signed out asks for `/metrics` or `/api/v1/health`
- **THEN** the answer is 401

#### Scenario: The fetcher stopped

- **WHEN** no round of fetching has ended for more than ten minutes past its time
- **THEN** `/readyz` answers 503 with `fetcher: late`, while `/healthz` still answers 200

#### Scenario: A search in the log

- **WHEN** someone searches while the log's level is `debug`
- **THEN** the line has the route, the status and the duration, and not the words searched

#### Scenario: The collector is down

- **WHEN** the collector in `OTR_OTLP_URL` does not answer
- **THEN** requests take as long as before, the log says it once, and the spans are dropped

### Requirement: Installed where people already are

The repository SHALL hold, for each platform `docs/install.md` names, a template in that platform's format that needs no
setting but the setup code, keeps the data across updates and runs without privileges. The checks SHALL fail when a
template names another image than the current release or `latest`, a variable the server does not read, or does not parse.
Each release SHALL attach a `.deb` and an `.rpm` for amd64 and arm64 whose service runs as a user of its own and writes
only to its data folder, and SHALL publish the Helm chart.

#### Scenario: A variable is renamed

- **WHEN** the server stops reading a variable that a template sets
- **THEN** the checks fail and name the template and the variable

#### Scenario: The Debian package

- **WHEN** a person installs the `.deb` and starts the service
- **THEN** Read answers, its setup code is in the journal, and installing a newer package restarts it with the same data

#### Scenario: Removing it

- **WHEN** the package is removed
- **THEN** the service stops and `/var/lib/opentodoread` stays

### Requirement: A key goes only to its service

A request that carries a key, a token, a signature or text the person sends to one service (the AI provider, a speech
service, a trace collector, a linked OpenTodo, a watcher's address, a push service) SHALL follow a redirect only on the
same site: the same host and port, or from http to https on their usual ports. Any other redirect SHALL NOT be followed
and SHALL count as the service's answer.

#### Scenario: A provider redirects elsewhere

- **WHEN** the AI provider answers a question with a redirect to another host, to a subdomain, or from https to http
- **THEN** neither the key nor the text is sent there, and the question fails with the status of the redirect

#### Scenario: A service moved to https

- **WHEN** a linked OpenTodo saved with an http address redirects to the same host over https
- **THEN** the redirect is followed and the link works

### Requirement: A system with little

The program SHALL start as a user without rights on a Linux that has no `/proc`, no shell and no other program.

#### Scenario: Shared web hosting

- **WHEN** the program starts, by its path, where `/proc` does not exist
- **THEN** its health check passes, and it reads the PDFs a person brings
