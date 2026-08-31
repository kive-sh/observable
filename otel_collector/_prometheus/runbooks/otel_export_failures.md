# OTel export / ingest pipeline failures

## Alerts

- `otel_collector exporter send failed logs|spans` — ClickHouse exporter
  failed to send after retries
- `otel_collector exporter enqueue failed logs|spans` — sending queue full;
  data dropped before enqueue
- `otel_collector sending queue nearly full|full` — queue ≥ 80% / 95% of
  capacity (`queue_size` 1000)
- `otel_collector receiver refused logs|spans` — OTLP receiver backpressure
- `otel_collector memory limiter refused logs|spans` — `memory_limiter`
  dropping data (limit 80% of collector cgroup)

Sustained failures mean log/trace loss. Agents only buffer ~256MB in WAL.

## Diagnosis

```bash
kive cat allocations --jobs otel_collector
COLLECTOR=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/-otel_collector$/ {print $1; exit}')
CLICKHOUSE=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/otel_collector-clickhouse/ {print $1; exit}')
sudo docker logs "$COLLECTOR" --tail 200
sudo docker logs "$CLICKHOUSE" --tail 100
```

In Prometheus, inspect:

```text
rate(otelcol_exporter_send_failed_log_records{kive_job="otel_collector"}[5m])
rate(otelcol_exporter_send_failed_spans{kive_job="otel_collector"}[5m])
otelcol_exporter_queue_size / otelcol_exporter_queue_capacity
rate(otelcol_processor_refused_log_records{processor=~"memory_limiter.*"}[5m])
up{kive_job="otel_collector_clickhouse"}
```

Confirm ClickHouse accepts inserts over HTTPS:

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_https | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')
curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "SELECT 1"
curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" \
  --data-binary "SELECT count() FROM otel.otel_logs WHERE Timestamp > now() - INTERVAL 5 MINUTE"
```

## Common causes

- ClickHouse down, readonly, or disk full (see `otel_clickhouse_*` alerts)
- TLS / CA mismatch (`ca_file: /certs/ca-trust.crt`) or missing `./certs`
- Wrong ClickHouse password after secret rotation
- Collector memory too small → memory_limiter refusals
- Insert / merge storm filling the exporter queue
- Network / host overload on the otel_collector worker

## Remediation

1. Restore ClickHouse health first (`otel_clickhouse_down` /
   `otel_clickhouse_capacity` runbooks).
2. If memory_limiter is refusing, the collector is at 75% of **its own share**
   (`100 - clickhouse_memory_pct`, default 25% of the job). Raise
   `[otel_collector] memory` or lower `clickhouse_memory_pct`, then redeploy.
3. If the queue is full but ClickHouse is healthy, check merge backlog and
   parts; reduce ingest or wait for merges to catch up.
4. Restart collector only after the sink is healthy:
   `kive deploy --jobs otel_collector`
5. Confirm send/enqueue failure rates and queue ratio fall, and that fresh
   rows appear in `otel.otel_logs` / `otel.otel_traces`.
