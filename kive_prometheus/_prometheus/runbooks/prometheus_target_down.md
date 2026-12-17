# Prometheus target down

## Alert

- `kive_prometheus target down` — self-scrape (`up{kive_job=...}`) failing for 5 minutes

## Diagnosis

```bash
sudo systemctl status <bucket_id>-kive_prometheus.service --no-pager
sudo journalctl -u <bucket_id>-kive_prometheus.service -n 80 --no-pager
sudo podman inspect "$(sudo podman ps -q --filter name=kive_prometheus)" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}} memory={{.HostConfig.Memory}}'
PORT=$(kive cat kv get kive/bucket kive_prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/-/healthy"
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/-/ready"
openssl verify -CAfile ./certs/ca-trust.crt ./certs/server.crt
```

## Remediation

1. Restart the job: `make -C jobs/kive_prometheus restart`
2. If `OOMKilled` is true, check `podman stats` and `prometheus_tsdb_head_series`.
   `GOMEMLIMIT` is 90% of `$M` so Go GC should run before the cgroup killer.
   Raise `[kive_prometheus] memory` (floor 1024 mb, up to 2048 mb) if the head is
   consistently near the limit; do not raise `--query.max-samples` to hide
   cardinality.
3. Confirm `./data/prometheus` exists and is writable
4. Verify the HTTPS listener's legacy port key in `kive cat kv get kive/bucket kive_prometheus_port_http`
5. Confirm `server.crt`, `server.key`, and `ca-trust.crt` exist under `./certs`
6. Check TLS paths and basic-auth secrets rendered into `web.config.yml`
