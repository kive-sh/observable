# ClickHouse down

## Alert

- `kive_clickhouse clickhouse down` — Prometheus cannot scrape ClickHouse
  `/metrics` (`up{kive_job="kive_clickhouse"} == 0`) for more than 5 minutes.

While ClickHouse is down, every `kive_node_agent` on workers cannot insert
into `kive.logs`. Agents buffer in their WAL until full, then block on the
write queue.

## Diagnosis

```bash
kive cat allocations --jobs kive_clickhouse
kive health_check --jobs kive_clickhouse --wait --verbose
```

On the host:

```bash
sudo systemctl status <bucket_id>-kive_clickhouse.service --no-pager
sudo journalctl -u <bucket_id>-kive_clickhouse.service -n 100 --no-pager
CID=$(sudo podman ps --format '{{.ID}} {{.Names}}' | awk '/kive_clickhouse/ {print $1; exit}')
sudo podman inspect "$CID" \
  --format 'state={{.State.Status}} oom={{.State.OOMKilled}} exit={{.State.ExitCode}}'
sudo podman logs "$CID" 2>&1 | tail -50
sudo podman logs --previous "$CID" 2>&1 | tail -50
ls -la ./data/clickhouse
make -s fix-data-perms
df -h ./data/clickhouse
```

HTTPS ping (password from secrets; use the worker IP so cert IP SANs match):

```bash
PASS=$(kive cat kv get --reveal secrets/job/kive_clickhouse clickhouse_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket kive_clickhouse_port_https | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')
curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/server.crt --key ./certs/server.key \
  "https://default:${PASS}@${IP}:${CH_HTTPS}/ping"
ls -la ./certs/server.crt ./certs/server.key ./certs/ca-trust.crt
```

Metrics port (plain HTTP scrape endpoint):

```bash
CH_METRICS=$(kive cat kv get kive/bucket kive_clickhouse_port_metrics | awk '/^value:/{print $2}')
IP=$(hostname -I | awk '{print $1}')
curl -sS "http://${IP}:${CH_METRICS}/metrics" | head
```

## Common causes

- ClickHouse container crashed or OOMKilled (empty `podman logs` — check
  `journalctl -u <bucket>-kive_clickhouse.service` and `podman logs --previous`)
- `./data/clickhouse` not uid 1000 (`CLICKHOUSE_DO_NOT_CHOWN=1`; run `make fix-data-perms`)
- Data directory `./data/clickhouse` corrupt or disk full
- Missing / unreadable TLS files under `./certs`
- Wrong / missing `clickhouse_password` or `clickhouse_agent_password` after rebuild
- Port conflict on `*_port_metrics` or `*_port_https`

## Remediation

1. Check disk space under `./data/clickhouse` and free space if needed.
2. Confirm `./certs` exists and `make fix-certs-perms` (or redeploy) can read them.
3. Restart: `kive deploy --jobs kive_clickhouse`
4. If OOMKilled, raise `[kive_clickhouse] memory` (up to 8192 mb) and redeploy.
5. Confirm HTTPS `/ping` and HTTP `/metrics` respond, then verify agent
   `kive_node_agent_clickhouse_up` gauges return to 1 on workers.
6. Redeploy Prometheus after scrape template changes so
   `{{ scrapeConfigs }}` regenerates.
