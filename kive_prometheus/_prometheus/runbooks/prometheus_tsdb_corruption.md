# Prometheus TSDB corruption / compaction failure

## Alerts

- `kive_prometheus tsdb wal corruptions` — `prometheus_tsdb_wal_corruptions_total`
  increased in the last 15 minutes
- `kive_prometheus tsdb compaction failures` —
  `prometheus_tsdb_compactions_failed_total` increased and stayed elevated

These indicate storage-layer damage or inability to compact blocks under
`./data/prometheus`. Left alone they risk data loss and query/rule failures.

## Diagnosis

```bash
df -h ./data/prometheus
journalctl -u <bucket_id>-kive_prometheus.service -n 200 --no-pager \
  | grep -Ei 'WAL|corrupt|compaction|mmap|checksum|repair'
PORT=$(kive cat kv get kive/bucket kive_prometheus_port_http | awk '/^value:/{print $2}')
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" \
  "https://kive_prometheus:${PORT}/api/v1/query?query=prometheus_tsdb_wal_corruptions_total"
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" \
  "https://kive_prometheus:${PORT}/api/v1/query?query=prometheus_tsdb_compactions_failed_total"
```

## Common causes

- Host disk full, failing, or read-only under `./data/prometheus`
- Abrupt power loss / kill -9 while WAL was being written
- Filesystem corruption or NFS/network storage glitches
- Insufficient disk IOPS / space during compaction

## Remediation

1. Free disk space and confirm the filesystem is healthy and writable.
2. Restart Prometheus: `kive deploy --jobs kive_prometheus` (or `make restart`).
3. If WAL corruptions persist, stop the job, back up `./data/prometheus`, and
   follow Prometheus WAL repair / wipe guidance — last resort is removing
   corrupted segments (loses recent samples) after backup.
4. If only compaction fails under load, raise `[kive_prometheus] memory` / disk
   IOPS, reduce cardinality (see `prometheus_tsdb_pressure`), then redeploy.
5. Confirm corruption/compaction counters stop increasing and
   `/-/ready` returns OK.
