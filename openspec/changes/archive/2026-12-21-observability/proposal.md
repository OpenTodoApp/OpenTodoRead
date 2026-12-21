## Why

The review of 2026-12-21 (M8) found that whoever runs Read cannot see how it is doing: a text log without requests, no
level, no metrics, and a health check that only asks the database. A server that fetches 200 sources by itself, all day,
needs more than that, and people who self-host already have Prometheus, Grafana or an uptime monitor to plug it in.

## What Changes

- `GET /metrics` in Prometheus's text format: requests, MCP calls, fetches, sources, background jobs, the AI's requests
  and tokens, the database, the search indexes, the disk, the process. For the owner, or a token of its own
  (`OTR_METRICS_TOKEN`) that opens nothing else.
- `GET /readyz`, public: whether the server can do its work, naming the part that cannot. `/healthz` stays as it is.
- `GET /api/v1/health`, the owner's: the same now, as one answer; MCP `server_health`, CLI `otr health`.
- The log has a line per request at `debug`, and at any level when it failed or was slow; `OTR_LOG_LEVEL`,
  `OTR_LOG_FORMAT`.
- Traces to an OpenTelemetry collector, only when `OTR_OTLP_URL` names one.
- `docs/observability.md`; a Prometheus job, alerts and a Grafana dashboard in `deploy/observability`.

Out of scope: sending metrics by push; a metric per source, which would tell what a person follows; the page of
statistics for the reader, which is a change of its own. Stage: hardening before the public launch.

## Impact

- New `internal/observe`; `internal/server/observe.go`; the workers run through `Observer.Run`; `internal/ai` returns the
  tokens a provider counted; `internal/store/measure.go`; `cmd/otr/health.go`. No migration, no new dependency.
