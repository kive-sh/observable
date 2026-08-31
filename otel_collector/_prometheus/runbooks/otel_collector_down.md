# OpenTelemetry Collector down

## Alert

- `otel_collector collector down` — Prometheus cannot scrape the collector
  `/metrics` endpoint (`up{kive_job="otel_collector"} == 0`) for more than
  5 minutes.

While the collector is down, coroot agents buffer OTLP in their local WAL
(up to 256MB) then drop. Logs and traces stop flowing into ClickHouse.

## Diagnosis

```bash
kive cat allocations --jobs otel_collector
kive health_check --jobs otel_collector --wait --verbose
```

On the allocated host:

```bash
# Containers: <bucket_id>-otel_collector and <bucket_id>-otel_collector-clickhouse
sudo docker ps --filter name=otel_collector
CID=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/-otel_collector$/ {print $1; exit}')
sudo docker logs "$CID" --tail 100
sudo docker inspect "$CID" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}}'
```

Confirm the metrics port answers:

```bash
PORT=$(kive cat kv get kive/bucket otel_collector_port_metrics | awk '/^value:/{print $2}')
curl -sS "http://127.0.0.1:${PORT}/metrics" | head
```

## Common causes

- Collector container OOMKilled or exited
- Compose / job not running on the expected worker
- Port conflict on `otel_collector_port_metrics`
- Host disk full preventing container start
- Bad rendered `otel-collector-config.yml` after a vars/secrets change

## Remediation

1. Restart the job: `kive deploy --jobs otel_collector`
2. If OOMKilled, note the collector only gets its **own share** of the job
   reservation (`100 - clickhouse_memory_pct`, default 25%, clamped 256–1024 MB).
   Either raise `[otel_collector] memory` in `bucket.jobs.conf` or lower
   `clickhouse_memory_pct` to shift the split toward the collector, then
   rebuild and redeploy. A kill here usually means `memory_limiter` (75%) and
   `GOMEMLIMIT` (80%) were both outrun by a burst — check for refused
   records first.
3. Fix port conflicts or free the metrics listener.
4. Re-run health check and confirm `up{kive_job="otel_collector"} == 1` in
   Prometheus.
5. Redeploy Prometheus if scrape config changed so `{{ scrapeConfigs }}`
   regenerates.
