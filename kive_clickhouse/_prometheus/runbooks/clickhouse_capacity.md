# ClickHouse capacity and query health

## Alerts

- `kive_clickhouse clickhouse readonly` — `ClickHouseMetrics_ReadonlyReplica > 0`
  (inserts will fail)
- `kive_clickhouse clickhouse disk low|critical` — main data path below 15% / 5% free
- `kive_clickhouse clickhouse too many parts` —
  `MaxPartCountForPartition > 300` for 15m (merge backlog)
- `kive_clickhouse clickhouse query errors` — sustained `FailedQuery` rate
- `kive_clickhouse clickhouse memory high` — `MemoryTracking` above 85% of
  cgroup limit for 5m (OOM risk before internal caps)

This server holds all worker logs in `kive.logs` (`./data/clickhouse`). Disk
exhaustion cascades into readonly mode and agent write failures.

## Diagnosis

```bash
df -h ./data/clickhouse
sudo journalctl -u <bucket_id>-kive_clickhouse.service -n 150 --no-pager
```

```bash
PASS=$(kive cat kv get --reveal secrets/job/kive_clickhouse clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket kive_clickhouse_port_https | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')

curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT
    metric, value
  FROM system.asynchronous_metrics
  WHERE metric IN (
    'FilesystemMainPathAvailableBytes',
    'FilesystemMainPathTotalBytes',
    'MaxPartCountForPartition'
  )
"

curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT database, table, count() AS parts
  FROM system.parts
  WHERE active
  GROUP BY database, table
  ORDER BY parts DESC
  LIMIT 20
"

curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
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
curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT name, value
  FROM system.settings
  WHERE name LIKE 'max_%memory%'
  ORDER BY name
"

curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT metric, value FROM system.metrics
  WHERE metric IN ('MemoryTracking', 'Merge', 'MergesMutationsMemoryTracking')
  UNION ALL
  SELECT metric, value FROM system.asynchronous_metrics
  WHERE metric IN ('CGroupMemoryTotal', 'MemoryResident')
"

curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/" --data-binary "
  SELECT event_time, exception_code, exception, query
  FROM system.query_log
  WHERE exception_code = 241
    AND event_time > now() - INTERVAL 15 MINUTE
  ORDER BY event_time DESC
  LIMIT 20
"
```

```bash
CID=$(sudo podman ps --format '{{.ID}} {{.Names}}' | awk '/kive_clickhouse/ {print $1; exit}')
sudo podman inspect "$CID" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}}'
```

## Common causes

- Host disk filling under `./data/clickhouse` (no TTL or TTL too long)
- High insert rate from many kive_node_agent instances creating too many parts
- Merges falling behind (`MaxPartCountForPartition` climbing)
- Bad queries / auth failures showing up as `FailedQuery`
- ClickHouse entered readonly after disk pressure
- Heavy concurrent SELECTs or merge backlog pushing `MemoryTracking` toward cgroup limit
- `MEMORY_LIMIT_EXCEEDED` (exception code 241) from per-query caps

## Remediation

1. Free disk space on the ClickHouse data filesystem; confirm `df -h`.
2. Set or shorten `clickhouse_ttl` in job vars (e.g. `"168h"`), rebuild and
   redeploy so agents recreate tables with TTL on fresh installs; for existing
   tables alter TTL manually if needed.
3. For too many parts: wait for background merges, or raise `[kive_clickhouse]`
   memory and CPU, then redeploy.
4. If readonly: free disk first, then `kive deploy --jobs kive_clickhouse`.
5. Investigate `system.query_log` exceptions for query-error alerts.
6. For memory-high / OOMKilled: raise `[kive_clickhouse] memory` in
   `bucket.jobs.conf` and redeploy. Expect the ratio to sit near 0.80 under
   load: `max_server_memory_usage` is 80% of the cgroup and this alert fires
   at 85%.
7. Confirm agent `kive_node_agent_write_errors_total` rates clear after
   ClickHouse recovers.
