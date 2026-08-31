# Per-job error logs

## Alerts

- `otel_collector job error log spike` — error-level log rate for a
  `(source_bucket, source_job)` pair is above 0.1/s (~6/min) for more than
  5 minutes (`kive_log_errors_total`).
- `otel_collector job error log increase` — last 3 minutes is at least 50%
  above the prior 12 minutes, with at least 10 errors in the current 3m,
  held for 1 minute.

This is a job-level **cumulative** counter from the collector count connector
(delta batches accumulated in-process). It is not the per-container
`container_log_messages_total` alert on `coroot_node_agent`.

The counter lives in collector memory and **resets to 0 on collector
restart**. That is not “errors went away”. Prometheus `rate`/`increase`
treat the drop as a counter reset. The surge rule is suppressed while the
collector has been up less than 15 minutes and while `resets(...)[15m] > 0`,
so a restart does not look like a 50% jump. The spike rule is not
suppressed: after a reset, `rate()` is the real post-restart error rate.

## Diagnosis

In Prometheus:

```text
sum by (source_bucket, source_job) (
  rate(kive_log_errors_total{kive_job="otel_collector_log_errors"}[5m])
)

sum by (source_bucket, source_job) (
  rate(kive_log_errors_total{kive_job="otel_collector_log_errors"}[3m])
)
/
sum by (source_bucket, source_job) (
  rate(kive_log_errors_total{kive_job="otel_collector_log_errors"}[12m] offset 3m)
)

resets(kive_log_errors_total{kive_job="otel_collector_log_errors"}[15m])
otelcol_process_uptime{kive_job="otel_collector"}
```

Confirm the scrape is up:

```text
up{kive_job="otel_collector_log_errors"}
```

Inspect recent error logs for that job in ClickHouse:

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_https | awk '/^value:/{print $2}')
curl -s --cacert ./certs/ca-trust.crt \
  "https://default:${PASS}@127.0.0.1:${CH_HTTPS}/" \
  --data-binary "SELECT Timestamp, SeverityText, Body,
    ResourceAttributes['kive.bucket'] AS source_bucket,
    ResourceAttributes['kive.job'] AS source_job
  FROM otel.otel_logs
  WHERE SeverityNumber >= 17
    AND Timestamp > now() - INTERVAL 15 MINUTE
  ORDER BY Timestamp DESC
  LIMIT 50"
```

Confirm the log-metrics port answers:

```bash
PORT=$(kive cat kv get kive/bucket otel_collector_port_log_metrics | awk '/^value:/{print $2}')
curl -sS "http://127.0.0.1:${PORT}/metrics" | grep kive_log_errors
```

## Common causes

- Application error loop or crash-retry in the named job
- Misclassified logs (`[ERROR]` / JSON `"level":"error"` in non-error lines)
- Missing `kive.job` / `kive.bucket` (series show `source_job="unknown"`)
- Collector just restarted (surge suppressed; `/metrics` showing a small
  counter is expected)

## Remediation

1. Open Observe Logs filtered by `kive.job` / `kive.bucket` and fix the
   application error.
2. If `source_job` is `unknown`, confirm coroot is exporting Docker labels
   (`kive.job`) or that container ids match `/docker/<bucket>-<job>`.
3. If the metric is absent, redeploy `otel_collector` (new port) and
   `prometheus` so scrape config regenerates.
4. If the surge fired right after a collector deploy, confirm uptime is
   above 15 minutes and `resets(...)[15m]` is 0 before treating it as a
   real application surge.
