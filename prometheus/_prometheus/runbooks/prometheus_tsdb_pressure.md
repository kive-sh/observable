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

1. Confirm memory/CPU reservation in `bucket.jobs.conf` (`[prometheus]`) is adequate and within manifest bounds
2. Reduce high-cardinality scrapes (drop unused labels / scrape intervals)
3. Raise `[prometheus] memory` / `cpu`, then `kive build && kive deploy --jobs prometheus`
4. Ensure host has free disk under `./data/prometheus`
