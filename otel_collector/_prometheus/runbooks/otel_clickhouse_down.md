# ClickHouse sidecar down

## Alert

- `otel_collector clickhouse down` — Prometheus cannot scrape the ClickHouse
  sidecar `/metrics` endpoint (`up{kive_job="otel_collector_clickhouse"} == 0`)
  for more than 5 minutes.

ClickHouse is the sole log/trace sink for this bucket. While it is down, the
collector's ClickHouse exporter will queue, retry, then fail — expect
`otel_export_failures` alerts next.

## Diagnosis

```bash
kive cat allocations --jobs otel_collector
kive health_check --jobs otel_collector --wait --verbose
```

On the host:

```bash
# Sidecar container: <bucket_id>-otel_collector-clickhouse
sudo docker ps --filter name=otel_collector
CID=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/otel_collector-clickhouse/ {print $1; exit}')
sudo docker logs "$CID" --tail 100
sudo docker inspect "$CID" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}}'
df -h ./data/clickhouse
```

HTTPS ping (password from secrets; use the worker IP so cert IP SANs match):

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_https | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')
curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/ping"
ls -la ./certs/server.crt ./certs/server.key ./certs/ca-trust.crt
```

Metrics port (plain HTTP scrape endpoint):

```bash
CH_METRICS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_metrics | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')
curl -sS "http://${IP}:${CH_METRICS}/metrics" | head
```

## Common causes

- ClickHouse container crashed or OOMKilled
- Data directory `./data/clickhouse` corrupt or disk full
- Missing / unreadable TLS files under `./certs` (server.crt, server.key, ca-trust.crt)
- Wrong / missing `clickhouse_password` secret after rebuild
- Port conflict on `*_port_clickhouse_metrics` or `*_port_clickhouse_https`
- Collector still up but sidecar failed independently

## Remediation

1. Check disk space under `./data/clickhouse` and free space if needed.
2. Confirm `./certs` exists and `make fix-certs-perms` (or redeploy) can read them.
3. Restart: `kive deploy --jobs otel_collector`
4. If OOMKilled, ClickHouse gets `clickhouse_memory_pct` (default 75%) of the
   job reservation. Raise `[otel_collector] memory`, or raise
   `clickhouse_memory_pct` to shift the split away from the collector, then
   redeploy.
5. Confirm HTTPS `/ping` and HTTP `/metrics` respond, then verify collector
   export failure rates return to zero.
6. Redeploy Prometheus after scrape template changes so
   `{{ scrapeConfigs }}` regenerates.
