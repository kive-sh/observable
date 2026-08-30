# Prometheus TSDB pressure

## Alerts

- `prometheus tsdb reload failures`
- `prometheus scrape duration high`
- `prometheus head series high`

## Diagnosis

```bash
docker stats "$(docker ps -q --filter name=prometheus-server)" --no-stream
df -h ./data/prometheus
PORT=$(kive cat kv get kive/bucket prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/api/v1/query?query=prometheus_tsdb_head_series"
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/api/v1/query?query=scrape_duration_seconds"
docker logs "$(docker ps -q --filter name=prometheus-server)" --tail 100 | grep -Ei 'tsdb|compaction|mmap|out of order|WAL'
```

## Remediation

1. Confirm the memory reservation in `bucket.jobs.conf` (`[prometheus]`) is adequate and within manifest bounds. CPU is uncapped in the container.
2. Reduce high-cardinality scrapes (drop unused labels / scrape intervals). Global
   `sample_limit: 50000` / `body_size_limit: 20MB` fail the target rather than
   growing the head without bound.
3. If `OOMKilled` is true, `GOMEMLIMIT` is 90% of `$M`. `--query.max-samples`
   and `--query.timeout` abort expensive PromQL; `--query.max-concurrency`
   **queues** extra queries (it does not abort). Keep concurrency at least
   dashboard-sized (16) so Observe fan-out does not stall the engine. Raise
   `[prometheus] memory` (floor 1024 mb, up to 2048 mb) only after cardinality
   is under control.
4. Raise `[prometheus] memory`, then `kive build && kive deploy --jobs prometheus`
5. Ensure host has free disk under `./data/prometheus`. Size retention is
   `max(2048, $M×4)` MB in addition to 15d.
