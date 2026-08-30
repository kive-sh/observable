# Prometheus target down

## Alert

- `prometheus target down` — self-scrape (`up{kive_job=...}`) failing for 5 minutes

## Diagnosis

```bash
docker ps --filter name=prometheus
docker logs "$(docker ps -q --filter name=prometheus-server)" --tail 80
docker inspect "$(docker ps -q --filter name=prometheus-server)" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}}'
PORT=$(kive cat kv get kive/bucket prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/-/healthy"
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/-/ready"
openssl verify -CAfile ./certs/ca-trust.crt ./certs/server.crt
```

## Remediation

1. Restart the job: `make -C jobs/prometheus restart`
2. If `OOMKilled` is true, check `docker stats` and `prometheus_tsdb_head_series`.
   `GOMEMLIMIT` is 90% of `$M` so Go GC should run before the cgroup killer.
   Raise `[prometheus] memory` (floor 1024 mb, up to 2048 mb) if the head is
   consistently near the limit; do not raise `--query.max-samples` to hide
   cardinality.
3. Confirm `./data/prometheus` exists and is writable
4. Verify the HTTPS listener's legacy port key in `kive cat kv get kive/bucket prometheus_port_http`
5. Confirm `server.crt`, `server.key`, and `ca-trust.crt` exist under `./certs`
6. Check TLS paths and basic-auth secrets rendered into `web.config.yml`
