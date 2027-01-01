# Watching the server

How to know that Read is well, from the simplest question to the full picture. None of it is needed: a server with
nothing set logs what matters and answers all of this to whoever is signed in. Nothing is sent anywhere unless you name the place.

| You want | Use |
| --- | --- |
| Is it up? | `GET /healthz` |
| Can it do its work? | `GET /readyz` |
| What is going on, now | `otr health`, `GET /api/v1/health`, the MCP tool `server_health` |
| Graphs and alerts over time | `GET /metrics`, for Prometheus or anything that reads its format |
| Why this request was slow | Traces to your OpenTelemetry collector |
| What happened | The log |

No metric, span or request line in the log names an article, a search, an address a person opened or a person. `otr
health`, which needs you signed in, names the sources that fail, with why.

## Up, and ready

- `/healthz` answers 200 while the database answers. The image's health check uses it.
- `/readyz` answers 200 while the server can do its work and 503 otherwise, naming the part that cannot:
  `{"ok": false, "checks": {"database": "ok", "fetcher": "late"}}`. The fetcher is late when it has not handed out
  due sources for more than ten minutes. Point an uptime monitor (Uptime Kuma, Healthchecks) at this one.

Both are public and say nothing else. Do not restart the container on `/readyz`: a slow night of feeds is no reason to.

## Now: `otr health`

```
ready: version 0.2.0, up 26h3m0s, 96.4 MB of memory
requests: 4210, 0 failed; half within 6 ms, 95% within 71 ms
database: 412.0 MB (log 4.1 MB), 51230 articles, 256 kept; 21.4 GB free on the disk
sources: 183, 1 failing, 0 due
  k3n…  Old Blog: the server answered 404 (12 times)
search, articles: 51230 in 88412 vectors, 33.6 MB
jobs:
  fetch     2027-01-01 09:41:30 in 0.84 s
  …
```

`GET /api/v1/health` is the same as JSON ([api.md](api.md)), for your session or token.

## Prometheus

`/metrics` answers your session or one of your tokens, or a token that opens only this:

1. Set `OTR_METRICS_TOKEN` to a long random value (20 characters or more): `openssl rand -hex 24`.
2. Give it to Prometheus as the `authorization` credentials of the job. A complete job is in
   [`deploy/observability/prometheus.yml`](../deploy/observability/prometheus.yml).

Beside it, [`alerts.yml`](../deploy/observability/alerts.yml) has the alerts worth waking up for, and
[`grafana-dashboard.json`](../deploy/observability/grafana-dashboard.json) a dashboard to import in Grafana
(**Dashboards → New → Import**).

| Metric | What it says |
| --- | --- |
| `otr_http_request_duration_seconds{route,status}` | Requests answered and how long they took, by route |
| `otr_mcp_calls_total{tool,result}` | What agents call |
| `otr_fetch_duration_seconds{result}` | Sources asked: `ok`, `not_modified`, `error` |
| `otr_articles_added_total` | New articles kept |
| `otr_sources{state}` | Sources followed: `ok`, `failing` |
| `otr_sources_due`, `otr_fetch_lag_seconds` | The fetcher's queue, and how long its first source has waited |
| `otr_job_duration_seconds{job,result}` | Runs of each background job |
| `otr_job_last_run_seconds{job}`, `otr_job_failures{job}` | When each last ran, and how many times in a row it failed |
| `otr_ai_request_duration_seconds{task,result}` | Requests to the AI model you configured |
| `otr_ai_tokens_total{task,direction}` | The tokens it counted, `in` and `out` |
| `otr_database_bytes{part}` | The database, its write-ahead log (`wal`), and free space inside it (`free`) |
| `otr_database_waits_total{pool}`, `otr_database_wait_seconds_total{pool}` | Waiting for a database connection |
| `otr_articles`, `otr_kept` | Articles in the database, and kept in the memory |
| `otr_vectors{index}`, `otr_vector_index_bytes{index}` | The indexes that search by meaning, held in memory |
| `otr_disk_free_bytes` | Space left where the data folder is (Linux and macOS) |
| `otr_database_up`, `otr_info{version}` | 1 when the database answers; the version that runs |
| `process_resident_memory_bytes`, `process_start_time_seconds`, `go_goroutines`, `go_memstats_heap_alloc_bytes` | The process |

The jobs are `fetch` (sources), `vectors` and `memory` (search by meaning, ordering what is kept), `names` (the names in articles and
kept things), `tag` (who and what articles are about), `watchers`, `opentodo`, `mail`, `backup` (looks every hour, makes one a day), `originals`
(moves the files an older version kept in the database to their folder; fails when the disk has no room), `storage`
(sends the originals to your S3 storage every hour, when you have one) and `sweep` (removes
what expired). Durations are histograms: `histogram_quantile(0.95, sum by (le) (rate(…_bucket[5m])))`.

## Traces

Set `OTR_OTLP_URL` to an OpenTelemetry collector, Jaeger, Tempo or any service that takes OTLP over HTTP, such as
`http://collector:4318` (Read adds `/v1/traces`). A service that wants a key takes it in `OTR_OTLP_HEADERS`:
`Authorization=Basic …,X-Scope-OrgID=read`.

Every request, background job and source fetched is a span; a trace begun by your proxy (`traceparent`) goes on. Spans
wait in memory and are dropped when the collector does not answer: tracing never slows Read down. With traces on, each
request line in the log has its `trace`.

## The log

Lines go to the standard error, as `key=value` text.

| Variable | Default | |
| --- | --- | --- |
| `OTR_LOG_LEVEL` | `info` | `debug` adds a line per request; `warn` and `error` say less. |
| `OTR_LOG_FORMAT` | `text` | `json` for Loki, Elasticsearch and the like. |

A request that failed (5xx) or took more than two seconds is always there:

```
level=WARN msg=request route="GET /api/v1/items" status=200 ms=2310.4 bytes=18211
```
