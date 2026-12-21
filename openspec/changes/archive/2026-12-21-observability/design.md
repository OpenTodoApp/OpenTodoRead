## Decisions

- **By hand, not with `client_golang` and the OpenTelemetry SDK.** The two bring dozens of packages, and gRPC and protobuf
  with OTLP. What Read needs is counters, histograms with fixed buckets, a text format that has not changed in ten years,
  and spans as JSON over HTTP, which OTLP specifies: about 600 lines, tested, with no dependency to follow.
- **`/metrics` is closed by default.** It is on without a variable for the owner's token, so nothing has to be set to
  try it. A Prometheus should not hold a token that reads everything, so `OTR_METRICS_TOKEN` opens only this route.
- **Privacy is in the labels.** Routes are patterns; there is no label for a source, a search or a person. What names a
  failing source is the owner's own view.
- **`/readyz` is not the container's health check.** The fetcher being late is worth an alert, not a restart, which would
  only make it later.
- **A job is late after three times its pace plus ten minutes**, because a round can wait for slow sources.
- **Standard names.** The variables are `OTR_*` like the others rather than `OTEL_*`, so that a platform that sets those for
  every container cannot turn on an outbound request the owner did not ask for.
