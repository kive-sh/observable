# Prometheus target down

## Alert

- `prometheus target down` — self-scrape (`up{kive_job=...}`) failing for 5 minutes

## Diagnosis

```bash
docker ps --filter name=prometheus
docker logs "$(docker ps -q --filter name=prometheus-server)" --tail 80
PORT=$(kive cat kv get kive/bucket prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/-/healthy"
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/-/ready"
openssl verify -CAfile ./certs/ca-trust.crt ./certs/server.crt
```

## Remediation

1. Restart the job: `make -C jobs/prometheus restart`
2. Confirm `./data/prometheus` exists and is writable
3. Verify the HTTPS listener's legacy port key in `kive cat kv get kive/bucket prometheus_port_http`
4. Confirm `server.crt`, `server.key`, and `ca-trust.crt` exist under `./certs`
5. Check TLS paths and basic-auth secrets rendered into `web.config.yml`
