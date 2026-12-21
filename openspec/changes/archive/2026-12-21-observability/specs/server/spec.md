## ADDED Requirements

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
