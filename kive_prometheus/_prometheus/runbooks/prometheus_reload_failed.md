# Prometheus reload / rule failures

## Alerts

- `kive_prometheus config reload failed`
- `kive_prometheus rule evaluation failures`

## Diagnosis

```bash
journalctl -u <bucket_id>-kive_prometheus.service -n 120 --no-pager | grep -Ei 'error|reload|rule'
PORT=$(kive cat kv get kive/bucket kive_prometheus_port_http)
curl -s --cacert ./certs/ca-trust.crt --resolve "kive_prometheus:${PORT}:127.0.0.1" \
  -u "$USER:$PASS" "https://kive_prometheus:${PORT}/api/v1/status/config" | head
ls -la ./rules ./prometheus.yml ./web.config.yml ./certs
```

## Remediation

1. Fix invalid scrape/rule YAML under job `_prometheus/` trees or `prometheus.yml`
2. Redeploy: `kive build && kive deploy --jobs kive_prometheus`
3. Confirm `prometheus_config_last_reload_successful == 1` after reload
4. If only rules fail, inspect the specific rule file under `./rules`
