# Prometheus reload / rule failures

## Alerts

- `prometheus config reload failed`
- `prometheus rule evaluation failures`

## Diagnosis

```bash
docker logs "$(docker ps -q --filter name=prometheus-server)" --tail 120 | grep -Ei 'error|reload|rule'
PORT=$(kive cat kv get kive/bucket prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://prometheus:${PORT}/api/v1/status/config" | head
ls -la ./rules ./prometheus.yml ./web.config.yml ./certs
```

## Remediation

1. Fix invalid scrape/rule YAML under job `_prometheus/` trees or `prometheus.yml`
2. Redeploy: `kive build && kive deploy --jobs prometheus`
3. Confirm `prometheus_config_last_reload_successful == 1` after reload
4. If only rules fail, inspect the specific rule file under `./rules`
