# Prometheus TSDB pressure

## Alerts

- `kive_prometheus tsdb reload failures`
- `kive_prometheus scrape duration high`
- `kive_prometheus head series high`

## Diagnosis

```bash
podman stats "$(podman ps -q --filter name=kive_prometheus)" --no-stream
df -h ./data/prometheus
PORT=$(kive cat kv get kive/bucket kive_prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/api/v1/query?query=prometheus_tsdb_head_series"
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/api/v1/query?query=scrape_duration_seconds"
journalctl -u <bucket_id>-kive_prometheus.service -n 100 --no-pager | grep -Ei 'tsdb|compaction|mmap|out of order|WAL'
```

## Remediation

1. Confirm the memory reservation in `bucket.jobs.conf` (`[kive_prometheus]`) is adequate and within manifest bounds. CPU is uncapped in the container.
2. Reduce high-cardinality scrapes (drop unused labels / scrape intervals). Global
   `sample_limit: 50000` / `body_size_limit: 20MB` fail the target rather than
   growing the head without bound.
3. If `OOMKilled` is true, `GOMEMLIMIT` is 90% of `$M`. `--query.max-samples`
   and `--query.timeout` abort expensive PromQL; `--query.max-concurrency`
   **queues** extra queries (it does not abort). Keep concurrency at least
   dashboard-sized (16) so Observe fan-out does not stall the engine. Raise
   `[kive_prometheus] memory` (floor 1024 mb, up to 2048 mb) only after cardinality
   is under control.
4. Raise `[kive_prometheus] memory`, then `kive build && kive deploy --jobs kive_prometheus`
5. Ensure host has free disk under `./data/prometheus`. Size retention is
   `max(2048, $M×4)` MB in addition to 15d.
