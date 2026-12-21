## 1. Observability

- [x] 1.1 `internal/observe`: metrics, jobs, spans (`TestTheTextPrometheusReads`, `TestQuantiles`, `TestJobs`,
  `TestSpansReachTheCollector`, `TestACollectorThatIsDownIsSaidOnce`)
- [x] 1.2 `/metrics` for the owner or its token, without anything private (`TestMetrics`)
- [x] 1.3 `/readyz`, `GET /api/v1/health`, MCP `server_health` (`TestReadyAndHealth`); CLI `otr health`; the skills;
  OpenAPI recorded
- [x] 1.4 The request log, its level and format (`TestTheRequestLog`, `TestSettingsForWatching`)
- [x] 1.5 `docs/observability.md`, the example files checked with `promtool`, README, threat model, changelog
