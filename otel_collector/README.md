# otel_collector

OpenTelemetry Collector with a **ClickHouse sidecar**. Receives OTLP
logs/traces from agents (e.g. `coroot_node_agent`) and writes them into
ClickHouse tables. It does **not** ingest application metrics (Prometheus
scrape of the collector itself is separate).

**Version:** 2.3.0 (collector `0.157.0-golden1`, ClickHouse `26.5`)

Image: `<image_registry>/otel_collector:0.157.0-golden1`. `latest` is
published as a convenience alias but is not used for deployment. Images are
published by the zi3a7k image_factory bucket and also to GHCR on pushes to
`main` / `v*` tags. Set `image_registry` in `workspace/bucket.conf` (this
workspace uses `192.168.1.195:40000/kive`).

```bash
docker pull ghcr.io/kive-sh/otel_collector:0.157.0-golden1
```

## Role in the stack

```
coroot_node_agent  --OTLP-->  otel_collector  --error logs-->  otel.otel_logs
                                              --traces----->  otel.otel_traces
```

### Pipelines

| Signal | Processors | Destination |
|--------|------------|-------------|
| **logs** | enrich → errors-only filter → batch | `otel.otel_logs` |
| **traces** | enrich → batch | `otel.otel_traces` |

`transform/enrich` copies coroot `container.id` / `host.*` onto resource
attributes (so `ServiceName` and maps fill in) and maps `[ERROR]` /
`[FATAL]` / `[CRITICAL]` body text onto severity. `filter/errors_only`
then drops anything below ERROR.

## ClickHouse tables (`create_schema: true`)

| Table | Contents |
|-------|----------|
| `otel.otel_logs` | Timestamp, Severity*, ServiceName, Body, TraceId/SpanId, ResourceAttributes, Scope*, LogAttributes, EventName |
| `otel.otel_traces` | Spans + events/links helpers (`otel_traces`, `otel_traces_trace_id_ts`, …) |

Optional TTL via `clickhouse_ttl` in vars (e.g. `"168h"`). Empty = no TTL.

```sql
SELECT Timestamp, SeverityText, ServiceName, Body,
       ResourceAttributes, LogAttributes
FROM otel.otel_logs
ORDER BY Timestamp DESC
LIMIT 20;

SELECT Timestamp, TraceId, SpanName, ServiceName, Duration
FROM otel.otel_traces
ORDER BY Timestamp DESC
LIMIT 20;
```

## Worker placement

| Setting | Value |
|---------|-------|
| Selector | `otel_collector` |
| Memory (bucket) | `3072 mb` (collector + ClickHouse) |

```text
worker {
  host("192.168.1.195")
  labels("prometheus", "image_factory", "otel_collector")
  memory("8192 mb")
  cpu("8000 mhz")
}
```

## Configuration

```text
job otel_collector {
  memory("3072 mb")
  cpu("1200 mhz")
  clickhouse("sidecar")       # sidecar | off | external | internal
  clickhouse_database("otel")
  clickhouse_ttl("")          # e.g. "168h"
}
```

```bash
kive build
kive deploy --jobs otel_collector
```

### Ports

| Port key | Use |
|----------|-----|
| `otel_collector_port_grpc` | OTLP gRPC |
| `otel_collector_port_http` | OTLP HTTP (coroot) |
| `otel_collector_port_metrics` | Collector self-metrics |
| `otel_collector_port_health` | Health extension |
| `otel_collector_port_clickhouse_http` | Sidecar HTTP (otel exporter + `/ping`) |
| `otel_collector_port_clickhouse_native` | Sidecar native TCP (admin client) |

### Sidecar

- Password: `secrets/job/otel_collector/clickhouse_password`
- Data: `./data/clickhouse`
- Exporter: HTTP to local ClickHouse with `sending_queue.batch` inserts

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
curl -s "http://default:${PASS}@192.168.1.195:$(kive cat kv get kive/bucket otel_collector_port_clickhouse_http | awk '/^value:/{print $2}')/" \
  --data-binary "SHOW TABLES FROM otel"
```

## Hooks

| Hook | When | Description |
|------|------|-------------|
| `hook_ensure_secrets` | post_build | ClickHouse password |
| `hook_wait_clickhouse` | pre_deploy | Remote CH wait when `internal` |
| `hook_service` | cli | Marker |
