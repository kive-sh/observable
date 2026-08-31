# ClickHouse capacity and query health

## Alerts

- `otel_collector clickhouse readonly` — `ClickHouseMetrics_ReadonlyReplica > 0`
  (inserts will fail)
- `otel_collector clickhouse disk low|critical` — main data path
  (`FilesystemMainPath*`) below 15% / 5% free
- `otel_collector clickhouse too many parts` —
  `MaxPartCountForPartition > 300` for 15m (merge backlog)
- `otel_collector clickhouse query errors` — sustained `FailedQuery` rate
- `otel_collector clickhouse memory high` — `MemoryTracking` above 85% of
  cgroup limit for 5m (OOM risk before internal caps)

This sidecar holds all error logs and traces for the bucket
(`./data/clickhouse`). Disk exhaustion cascades into readonly mode and
collector export failures.

## Diagnosis

```bash
df -h ./data/clickhouse
CID=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/otel_collector-clickhouse/ {print $1; exit}')
sudo docker logs "$CID" --tail 150
```

```bash
PASS=$(kive cat kv get --reveal secrets/job/otel_collector clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket otel_collector_port_clickhouse_https | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')

curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT
    metric, value
  FROM system.asynchronous_metrics
  WHERE metric IN (
    'FilesystemMainPathAvailableBytes',
    'FilesystemMainPathTotalBytes',
    'MaxPartCountForPartition'
  )
"

curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT database, table, count() AS parts
  FROM system.parts
  WHERE active
  GROUP BY database, table
  ORDER BY parts DESC
  LIMIT 20
"

curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT event_time, name, type, query
  FROM system.query_log
  WHERE type = 'ExceptionWhileProcessing'
    AND event_time > now() - INTERVAL 15 MINUTE
  ORDER BY event_time DESC
  LIMIT 20
"
```

### Memory pressure

```bash
curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT name, value
  FROM system.settings
  WHERE name LIKE 'max_%memory%'
  ORDER BY name
"

curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT metric, value FROM system.metrics
  WHERE metric IN ('MemoryTracking', 'Merge', 'MergesMutationsMemoryTracking')
  UNION ALL
  SELECT metric, value FROM system.asynchronous_metrics
  WHERE metric IN ('CGroupMemoryTotal', 'MemoryResident')
"

curl -sS --cacert ./certs/ca-trust.crt "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT event_time, exception_code, exception, query
  FROM system.query_log
  WHERE exception_code = 241
    AND event_time > now() - INTERVAL 15 MINUTE
  ORDER BY event_time DESC
  LIMIT 20
"
```

```bash
CID=$(sudo docker ps --format '{{.ID}} {{.Names}}' | awk '/otel_collector-clickhouse/ {print $1; exit}')
sudo docker inspect "$CID" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}}'
```

## Common causes

- Host disk filling under `./data/clickhouse` (no TTL or TTL too long)
- High insert rate from many coroot agents creating too many parts
- Merges falling behind (`MaxPartCountForPartition` climbing)
- Bad queries / auth failures showing up as `FailedQuery`
- ClickHouse entered readonly after disk pressure
- Heavy concurrent SELECTs or merge backlog pushing `MemoryTracking` toward cgroup limit
- `MEMORY_LIMIT_EXCEEDED` (exception code 241) from per-query caps — expected under load; widen reservation if sustained

## Remediation

1. Free disk space on the ClickHouse data filesystem; confirm `df -h`.
2. Set or shorten `clickhouse_ttl` in job vars (e.g. `"168h"`), rebuild and
   redeploy so new TTL applies to created tables; for existing tables alter
   TTL manually if needed.
3. For too many parts: pause heavy ingest if possible, wait for background
   merges, or raise ClickHouse's CPU/memory share — either `[otel_collector]`
   resources or `clickhouse_cpu_pct` / `clickhouse_memory_pct` (defaults 75).
4. If readonly: free disk first, then restart
   `kive deploy --jobs otel_collector`.
5. Investigate `system.query_log` exceptions for query-error alerts.
6. For memory-high / OOMKilled: check `MemoryTracking` vs `CGroupMemoryTotal`,
   review concurrent queries and merge depth; shorten TTL, reduce heavy ad-hoc
   queries, or raise `[otel_collector] memory` in `bucket.jobs.conf` and redeploy.
   Do not disable logging ingest to recover. Expect the ratio to sit near
   0.80 under load: `max_server_memory_usage` is 80% of the cgroup and this
   alert fires at 85%, so a sustained breach means tracking has overshot the
   internal cap rather than merely reaching it.
7. Confirm collector export failure rates clear after ClickHouse recovers.
