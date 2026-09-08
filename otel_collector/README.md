# otel_collector

OpenTelemetry Collector with an always-on **in-bucket ClickHouse sidecar**.
Receives OTLP logs/traces from agents (e.g. `coroot_node_agent`) and writes
them into local ClickHouse tables. It does **not** ingest application metrics
(Prometheus scrapes collector self-metrics, per-job error counts, and
ClickHouse `/metrics` separately).

**Version:** 2.8.2 (collector `0.157.0-golden1`, ClickHouse `26.5`)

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
                                              --errors-->  kive_log_errors_total (Prometheus)
```

Volume/scope filtering is on `coroot_node_agent` (container allowlist +
log rate limits). The collector accepts all OTLP it receives.

### Pipelines

| Signal | Processors | Destination |
|--------|------------|-------------|
| **logs** | enrich → client.address → batch | `otel.otel_logs` and count connector |
| **traces** | enrich → client.address → batch | `otel.otel_traces` |
| **metrics/log_errors** | drop resource attrs → deltatocumulative | prometheusexporter on `_port_log_metrics` |

`transform/enrich` copies coroot `container.id` / `host.*` onto resource
attributes (so `ServiceName` and maps fill in), derives `kive.bucket` /
`kive.job` from `/docker/<bucket>-<service>` container ids (stripping
`-server` / `-clickhouse` suffixes), copies those onto log attributes
`source_bucket` / `source_job`, and maps `[ERROR]` / `[FATAL]` /
`[CRITICAL]` body text plus JSON `"level":"error"` onto severity.
`attributes/client_address` copies the OTLP connection peer into
`LogAttributes['client.address']` (Observe Logs **IP** column). With host
networking that is the agent host that opened the OTLP connection, not an
in-app end-user IP.

The count connector emits a **delta** (errors in that batch). `deltatocumulative`
turns it into a running `kive_log_errors_total` before scrape; without that,
the Prometheus exporter would show only the last batch (often `1`). Resource
attributes are dropped so `service.name` (container id) does not become a `job`
label. Cardinality is one series per `(source_bucket, source_job)`.

The count connector increments `kive_log_errors_total` for records with
`severity_number >= ERROR`, labeled by `source_bucket` and `source_job`
(missing values become `unknown`). Sidecar containers count as the parent
job after suffix strip. Prometheus scrapes this on a dedicated port because
collector self-telemetry already owns `_port_metrics`. The counter is
in-memory and returns to 0 when the collector restarts; the surge alert is
suppressed for 15 minutes after that so the reset is not treated as a jump.

```promql
sum by (source_bucket, source_job) (rate(kive_log_errors_total[5m]))
sum by (source_job) (rate(kive_log_errors_total{source_bucket="mybucket"}[5m]))
```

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
| Memory (bucket) | `3072 mb` available to collector + ClickHouse (not whole VM) |

```text
worker {
  host("192.168.1.195")
  labels("prometheus", "image_factory", "otel_collector")
  memory("8192 mb")            # physical box
  cpu("8000 mhz")
}
```

## Configuration

ClickHouse is always the in-bucket **single-instance** sidecar (HTTPS-only
query/API; no off / external / cluster modes).

```text
job otel_collector {
  memory("3072 mb")            # available to collector + ClickHouse, not whole VM
  cpu("1200 mhz")
  clickhouse_database("otel")
  clickhouse_ttl("")            # e.g. "168h"
  clickhouse_memory_pct("75")   # ClickHouse share; collector gets the rest
  clickhouse_cpu_pct("75")
}
```

```bash
kive build
kive deploy --jobs otel_collector
```

### Resource split (collector vs ClickHouse)

`[otel_collector] memory` (`$M`) is RAM **available to collector + ClickHouse**,
not whole VM RAM (OS/coroot are already excluded). One kive reservation feeds
**two** containers; there is no host slice. `clickhouse_memory_pct` and
`clickhouse_cpu_pct` (defaults `75`, set in `vars.conf`) are the **only**
source of that split: `docker-compose.yml.tpl.bt`,
`clickhouse-memory.xml.tpl.bt`, and `clickhouse-profiles.xml.tpl.bt` repeat
the same derivation, so the cgroup **memory** limits and ClickHouse's internal
caps cannot drift apart. Change the percentages in one place and rebuild.

The collector share of memory is computed and clamped first, then ClickHouse
takes the remainder, so the two always sum to `$M` exactly. CPU is **shares
only** (no CFS quota); `clickhouse_cpu_pct` splits the job MHz into relative
weights. `GOMAXPROCS` still follows the collector's MHz share.

```text
otelMem     = min(1024, max(256, M × (100 - clickhouse_memory_pct) / 100))
chMem       = max(512, M - otelMem)
chMhz       = mhz × clickhouse_cpu_pct / 100
otelMhz     = mhz - chMhz
cpu_shares  = clamp(2, 262144, mhz_share)
```

ClickHouse takes the larger share because merges and Observe queries dominate;
the collector is ingest-only. Containers may use idle host CPU; under
contention ClickHouse outranks the collector by `clickhouse_cpu_pct`.

| Container | Memory | CPU | Soft cap below the cgroup | `oom_score_adj` |
|-----------|--------|-----|---------------------------|-----------------|
| collector | `otelMem` (25%, clamped 256–1024) | `cpu_shares` from `otelMhz`; `GOMAXPROCS` from the same | `memory_limiter` 75% (spike 20) then `GOMEMLIMIT` 80% | 300 |
| clickhouse | `chMem` (remainder, min 512) | `cpu_shares` from `chMhz` | `max_server_memory_usage` 80% | 400 |

The collector's limiter trips at 75% so backpressure reaches the agents before
`GOMEMLIMIT` (80%) starts forcing GC.

| Reservation | Collector | ClickHouse |
|-------------|-----------|------------|
| `3072 mb` / `1200 mhz` (recommended) | 768m, `GOMEMLIMIT` 614MiB, shares 300 | 2304m, server cap 1843m, shares 900 |
| `1024 mb` / `600 mhz` (job min) | 256m, `GOMEMLIMIT` 204MiB, shares 150 | 768m, server cap 614m, shares 450 |
| `8192 mb` / `4800 mhz` (job max) | 1024m, `GOMEMLIMIT` 819MiB, shares 1200 | 7168m, server cap 5734m, shares 3600 |

Both containers also set `memswap_limit` equal to `mem_limit` so neither can
swap around its soft cap.

### Ports

| Port key | Use |
|----------|-----|
| `otel_collector_port_grpc` | OTLP gRPC |
| `otel_collector_port_http` | OTLP HTTP (coroot) |
| `otel_collector_port_metrics` | Collector self-metrics |
| `otel_collector_port_log_metrics` | Per-job error counters (`kive_log_errors_total`) |
| `otel_collector_port_health` | Health extension |
| `otel_collector_port_clickhouse_https` | Sidecar HTTPS (otel exporter + `/ping`) |
| `otel_collector_port_clickhouse_metrics` | Sidecar Prometheus `/metrics` (HTTP, worker IP) |

ClickHouse listeners use **composable protocols** (CH 26.5): HTTPS on
`0.0.0.0` for query/insert; Prometheus metrics on `0.0.0.0` (scraped via
`kive:port/*` from the co-located Prometheus container). Legacy
HTTP, native TCP, MySQL, PostgreSQL, gRPC, interserver, and keeper ports are
disabled.

Prometheus scrapes three targets via `_prometheus/scrape.yaml.tpl`
(`otel_collector`, `otel_collector_log_errors`, `otel_collector_clickhouse`;
all use `kive:port/*`).

### Alerts and runbooks

Alert rules live in `_prometheus/alerts/alerts.yaml.bt` and are aggregated
into the Prometheus server via `{{ ruleFiles }}`. Runbooks are under
`_prometheus/runbooks/`.

| Group | Covers |
|-------|--------|
| Availability | Collector `up`, ClickHouse sidecar `up` |
| Pipeline | Exporter send/enqueue failures, queue fullness, receiver refused, memory_limiter drops |
| Log errors | Per-bucket/job error spike (`rate > 0.1/s` for 5m) and surge (last 3m ≥ 50% above the prior 12m, min 10 errors; suppressed for 15m after collector restart) |
| ClickHouse | Readonly, disk free %, too many parts, query errors, memory high |

```bash
kive build
kive deploy --jobs otel_collector,prometheus
```

A new log-metrics port must be allocated and scrape/rules regenerated, so
redeploy **both** jobs after this change.

### Sidecar

- Password: `secrets/job/otel_collector/clickhouse_password`
- Data: `./data/clickhouse`
- TLS: kive-issued `./certs/server.crt`, `server.key`, `ca-trust.crt` (manifest
  `certs { server }`)
- Exporter: HTTPS to ClickHouse on the worker IP with `ca_file` verification
- Metrics: built-in Prometheus endpoint on `*_port_clickhouse_metrics` (worker IP)

#### Security

| Control | Policy |
|---------|--------|
| Protocols | HTTPS query/insert on `0.0.0.0`; metrics on `0.0.0.0` (RFC1918 scrape only) |
| Disabled ports | HTTP, TCP, MySQL, PostgreSQL, gRPC, interserver, keeper |
| TLS | TLS 1.2+ only; `RejectCertificateHandler` on invalid client certs |
| User ACL | `default` user limited to RFC1918 + loopback |
| Access management | `CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT=0` (no SQL user admin) |
| Server | Empty `remote_url_allow_hosts`; secrets hidden in query output |
| Concurrency | `max_concurrent_queries=20`, `max_concurrent_insert_queries=8` |
| Container | `no-new-privileges:true`; `init: true`; `stop_grace_period: 60s` (collector 20s); `make stop` uses `compose down -t 60` |

#### Memory / OOM policy

ClickHouse runs in its own container with a hard cgroup limit (`$chMem`, its
75% share of `$M`, the RAM available to the otel job). Internal caps sit **below** that limit so
queries and merges fail with `MEMORY_LIMIT_EXCEEDED` instead of `OOMKilled`:

| Layer | Policy |
|-------|--------|
| Container | `mem_limit` = `memswap_limit` = `$chMem`; `oom_score_adj=400` (deprioritized vs co-located services) |
| Server | `max_server_memory_usage` = 80% of `$chMem`; ratio `0.85` |
| Caches | `mark_cache` = 1/16 of server cap; `uncompressed_cache` disabled |
| Queries | Per-query cap 30%, user cap 50%, external sort/group-by spill at 1/8 server cap |
| Threads | `max_threads` = `max(1, min(4, ⌊chMhz/2400⌋))` — ClickHouse's own CPU share, not the whole job |
| Inserts | Server-side `async_insert` with bounded buffer (complements exporter async path) |

The server cap stays at **80%** deliberately. The `clickhouse memory high`
alert fires at 85% of the cgroup, so raising the cap to 85% would latch that
warning permanently while ClickHouse ran normally at its own ceiling. The
ladder is: 80% server cap, 85% alert, 100% cgroup.

Raise `[otel_collector] memory` in `bucket.jobs.conf` if memory-high alerts or
sustained `MEMORY_LIMIT_EXCEEDED` appear under normal ingest + Observe query
load.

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
