# otel_collector

OpenTelemetry Collector with an always-on **in-bucket ClickHouse sidecar**.
Receives OTLP logs/traces from agents (e.g. `coroot_node_agent`) and writes
them into local ClickHouse tables. It does **not** ingest application metrics
(Prometheus scrapes collector self-metrics and ClickHouse `/metrics` separately).

**Version:** 2.5.0 (collector `0.157.0-golden1`, ClickHouse `26.5`)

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
coroot_node_agent  --OTLP-->  otel_collector  --logs---->  otel.otel_logs
                                              --traces-->  otel.otel_traces
```

Volume/scope filtering is on `coroot_node_agent` (container allowlist +
log rate limits). The collector accepts all OTLP it receives.

### Pipelines

| Signal | Processors | Destination |
|--------|------------|-------------|
| **logs** | enrich → client.address → batch | `otel.otel_logs` |
| **traces** | enrich → client.address → batch | `otel.otel_traces` |

`transform/enrich` copies coroot `container.id` / `host.*` onto resource
attributes (so `ServiceName` and maps fill in), derives `kive.bucket` /
`kive.job` from `/docker/<bucket>-<service>` container ids (stripping
`-server` / `-clickhouse` suffixes), and maps `[ERROR]` / `[FATAL]` /
`[CRITICAL]` body text plus JSON `"level":"error"` onto severity.
`attributes/client_address` copies the OTLP connection peer into
`LogAttributes['client.address']` (Observe Logs **IP** column). With host
networking that is the agent host that opened the OTLP connection, not an
in-app end-user IP.

## ClickHouse tables (`create_schema: true`)

| Table | Contents |
|-------|----------|
| `otel.otel_logs` | Timestamp, Severity*, ServiceName, Body, TraceId/SpanId, ResourceAttributes, Scope*, LogAttributes, EventName |
| `otel.otel_traces` | Spans + events/links helpers (`otel_traces`, `otel_traces_trace_id_ts`, …) |

Optional TTL via `clickhouse_ttl` in vars (e.g. `"168h"`). Empty = no TTL.

```sql
SELECT Timestamp, SeverityText, ServiceName, Body,
       LogAttributes['client.address'] AS source_ip,
       ResourceAttributes['kive.job'] AS job,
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

ClickHouse is always the in-bucket **single-instance** sidecar (HTTPS-only
query/API; no off / external / cluster modes).

```text
job otel_collector {
  memory("3072 mb")
  cpu("1200 mhz")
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
| `otel_collector_port_clickhouse_https` | Sidecar HTTPS (otel exporter + `/ping`) |
| `otel_collector_port_clickhouse_metrics` | Sidecar Prometheus `/metrics` (HTTP) |

ClickHouse is **HTTPS-only** for the query/API interface: HTTP, native TCP,
secure TCP, and interserver ports are disabled (single-instance sidecar). The
Prometheus metrics listener stays on its own HTTP port for scraping.

Prometheus scrapes both targets via `_prometheus/scrape.yaml.tpl`
(`otel_collector` + `otel_collector_clickhouse`). Redeploy Prometheus after
changing scrape config **or alert rules** so `{{ scrapeConfigs }}` /
`{{ ruleFiles }}` regenerate.

### Alerts and runbooks

Alert rules live in `_prometheus/alerts/alerts.yaml.bt` and are aggregated
into the Prometheus server via `{{ ruleFiles }}`. Runbooks are under
`_prometheus/runbooks/`.

| Group | Covers |
|-------|--------|
| Availability | Collector `up`, ClickHouse sidecar `up` |
| Pipeline | Exporter send/enqueue failures, queue fullness, receiver refused, memory_limiter drops |
| ClickHouse | Readonly, disk free %, too many parts, query errors |

```bash
kive build
kive deploy --jobs otel_collector
# Pick up new rules in the central server:
kive deploy --jobs prometheus
```

### Sidecar

- Password: `secrets/job/otel_collector/clickhouse_password`
- Data: `./data/clickhouse`
- TLS: kive-issued `./certs/server.crt`, `server.key`, `ca-trust.crt` (manifest
  `certs { server }`)
- Exporter: HTTPS to ClickHouse on the worker IP with `ca_file` verification
- Metrics: built-in Prometheus endpoint on `*_port_clickhouse_metrics` (HTTP)

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_https | awk '/^value:/{print $2}')
curl -s --cacert ./certs/ca-trust.crt \
  "https://default:${PASS}@192.168.1.195:${CH_HTTPS}/" \
  --data-binary "SHOW TABLES FROM otel"
```

## Hooks

| Hook | When | Description |
|------|------|-------------|
| `hook_ensure_secrets` | post_build | ClickHouse password |
| `hook_service` | cli | Marker |
