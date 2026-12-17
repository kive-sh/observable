# ClickHouse unreachable from agent

## Alerts

- `kive_node_agent clickhouse unreachable` —
  `kive_node_agent_clickhouse_up == 0` for 5m
- `kive_node_agent write errors` — sustained
  `kive_node_agent_write_errors_total`
- `kive_node_agent write queue blocked` — reader blocked on full queue

While ClickHouse is unreachable, the agent spools to its on-disk WAL. When the
WAL fills (`wal_full` alert), tails block on Docker's log files.

## Diagnosis

On the worker:

```bash
sudo journalctl -u <bucket_id>-kive_node_agent.service -n 100 --no-pager
curl -s http://127.0.0.1:$(kive cat kv get kive/bucket kive_node_agent_port_metrics | awk '/^value:/{print $2}')/metrics \
  | grep -E 'kive_node_agent_clickhouse_up|write_errors|wal_full|write_queue'
```

From the agent host, test ClickHouse (replace with your ClickHouse worker IP):

```bash
CH_JOB=kive_clickhouse
PASS=$(kive cat kv get --reveal secrets/job/kive_node_agent clickhouse_agent_password | awk '/^value:/{print $2}')
CH_HTTPS=$(kive cat kv get kive/bucket ${CH_JOB}_port_https | awk '/^value:/{print $2}')
CH_IP=$(kive cat kv get kive/job/${CH_JOB} workers | awk -F, '{print $1}')
curl -sS --cacert ./certs/ca-trust.crt --cert ./certs/clickhouse_client.crt --key ./certs/clickhouse_client.key \
  "https://default:${PASS}@${CH_IP}:${CH_HTTPS}/ping"
```

Check the ClickHouse job:

```bash
kive health_check --jobs kive_clickhouse --wait --verbose
```

## Common causes

- `kive_clickhouse` down, OOMKilled, or disk full
- Wrong password (re-run `kive build` after ClickHouse secret rotation)
- TLS / CA mismatch (`ca-trust.crt` stale after CA rotation)
- Network partition between worker and ClickHouse host
- ClickHouse readonly after disk pressure

## Remediation

1. Fix `kive_clickhouse` first — see `clickhouse_down` and
   `clickhouse_capacity` runbooks on that job.
2. Redeploy the agent after ClickHouse recovers:
   `kive deploy --jobs kive_node_agent`
3. Confirm `kive_node_agent_clickhouse_up` returns to 1 and write error rate
   drops to zero.
4. If WAL was full, monitor `kive_node_agent_wal_records` until replay drains.
